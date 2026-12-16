// Package instance provides command implementations for managing Massdriver instances.
package instance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/itchyny/gojq"
	"github.com/massdriver-cloud/mass/internal/envsubst"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/deployments"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

// DeploymentStatusSleep is the interval between deployment status polling requests.
var DeploymentStatusSleep = time.Duration(10) * time.Second

// DeploymentTimeout is the maximum duration to wait for a deployment to complete.
var DeploymentTimeout = time.Duration(5) * time.Minute

// DeployAPI is the narrow SDK surface RunDeploy needs. Tests supply a fake
// directly; production callers use [NewDeployAPI] to bind a *massdriver.Client.
type DeployAPI interface {
	GetInstance(ctx context.Context, id string) (*types.Instance, error)
	CreateDeployment(ctx context.Context, instanceID string, in deployments.CreateInput) (*types.Deployment, error)
	ProposeDeployment(ctx context.Context, instanceID string, in deployments.ProposeInput) (*types.Deployment, error)
	GetDeployment(ctx context.Context, id string) (*types.Deployment, error)
	TailLogs(ctx context.Context, deploymentID string, w io.Writer) error
}

// NewDeployAPI returns the production [DeployAPI] backed by the SDK client.
func NewDeployAPI(c *massdriver.Client) DeployAPI { return sdkDeployAPI{c: c} }

type sdkDeployAPI struct{ c *massdriver.Client }

func (s sdkDeployAPI) GetInstance(ctx context.Context, id string) (*types.Instance, error) {
	return s.c.Instances.Get(ctx, id)
}

func (s sdkDeployAPI) CreateDeployment(ctx context.Context, instanceID string, in deployments.CreateInput) (*types.Deployment, error) {
	return s.c.Deployments.Create(ctx, instanceID, in)
}

func (s sdkDeployAPI) ProposeDeployment(ctx context.Context, instanceID string, in deployments.ProposeInput) (*types.Deployment, error) {
	return s.c.Deployments.Propose(ctx, instanceID, in)
}

func (s sdkDeployAPI) GetDeployment(ctx context.Context, id string) (*types.Deployment, error) {
	return s.c.Deployments.Get(ctx, id)
}

func (s sdkDeployAPI) TailLogs(ctx context.Context, deploymentID string, w io.Writer) error {
	return s.c.Deployments.TailLogs(ctx, deploymentID, w)
}

// DeployOptions configures how RunDeploy builds the new deployment.
type DeployOptions struct {
	// Action is the deployment action to perform. Defaults to PROVISION when empty.
	Action deployments.Action
	// Message is an optional message describing the deployment.
	Message string
	// Params, when non-nil, fully replaces the instance's current configuration.
	Params map[string]any
	// PatchQueries are jq expressions applied to the resolved params prior to deploy.
	PatchQueries []string
	// Propose, when true, creates the deployment in PROPOSED status (awaiting
	// approval) instead of running it immediately. RunDeploy returns as soon as
	// the proposal is created and does not poll or stream logs. Not valid with
	// ActionPlan (plans are non-destructive and need no approval gate).
	Propose bool
	// LogWriter, when non-nil, switches deployment-status output for live log
	// streaming via the GraphQL subscriptions API. The status-polling chatter
	// is suppressed; only log lines and the final outcome are written.
	LogWriter io.Writer
	// Warnings receives a notice naming any `$VAR` or `${VAR}` in Params with no matching
	// environment variable. Nil discards it.
	Warnings io.Writer
}

// RunDeploy creates a new deployment for the named instance and polls until it
// completes or times out. When opts.LogWriter is non-nil, log batches are
// streamed to it as they arrive (and the periodic status messages are
// suppressed); otherwise the legacy status-polling output is printed to stdout.
func RunDeploy(ctx context.Context, api DeployAPI, name string, opts DeployOptions) (*types.Deployment, error) {
	inst, err := api.GetInstance(ctx, name)
	if err != nil {
		return nil, err
	}

	params, err := resolveDeployParams(inst, opts.Params, opts.PatchQueries, opts.Warnings)
	if err != nil {
		return nil, err
	}

	action := opts.Action
	if action == "" {
		action = deployments.ActionProvision
	}

	// A proposed deployment sits in PROPOSED until it is approved, so there's
	// nothing to poll or stream — return the created proposal directly.
	if opts.Propose {
		return api.ProposeDeployment(ctx, inst.ID, deployments.ProposeInput{
			Action:  action,
			Message: opts.Message,
			Params:  params,
		})
	}

	deployment, err := api.CreateDeployment(ctx, inst.ID, deployments.CreateInput{
		Action:  action,
		Message: opts.Message,
		Params:  params,
	})
	if err != nil {
		return deployment, err
	}

	var waitErr error
	if opts.LogWriter != nil {
		deployment, waitErr = waitForDeploymentWithLogs(ctx, api, deployment.ID, opts.LogWriter)
	} else {
		deployment, waitErr = waitForDeployment(ctx, api, deployment.ID, DeploymentTimeout)
	}
	if waitErr != nil {
		return deployment, &DeploymentCreatedError{Err: waitErr}
	}
	return deployment, nil
}

// DeploymentCreatedError is a failure after the deployment was created: it
// failed, timed out, or its logs broke off. It may have changed the cloud, so
// callers must not undo what the deployment was created for.
type DeploymentCreatedError struct {
	Err error
}

func (e *DeploymentCreatedError) Error() string { return e.Err.Error() }

func (e *DeploymentCreatedError) Unwrap() error { return e.Err }

func resolveDeployParams(inst *types.Instance, params map[string]any, patchQueries []string, warnings io.Writer) (map[string]any, error) {
	var result map[string]any
	if params != nil {
		interpolated, err := interpolateParams(params, warnings)
		if err != nil {
			return nil, err
		}
		result = interpolated
	} else {
		result = inst.Params
		if result == nil {
			result = map[string]any{}
		}
	}

	for _, queryStr := range patchQueries {
		query, parseErr := gojq.Parse(queryStr)
		if parseErr != nil {
			return nil, parseErr
		}

		iter := query.Run(result)
		for {
			v, ok := iter.Next()
			if !ok {
				break
			}
			if err, isErr := v.(error); isErr {
				return nil, err
			}
			patched, ok := v.(map[string]any)
			if !ok {
				return nil, errors.New("failed to cast params")
			}
			result = patched
		}
	}

	return result, nil
}

func interpolateParams(params map[string]any, warnings io.Writer) (map[string]any, error) {
	// Round-trip through JSON so params from TOML or tfvars arrive as the
	// map[string]any / []any shapes the expander walks.
	data, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	var normalized map[string]any
	if err = json.Unmarshal(data, &normalized); err != nil {
		return nil, err
	}

	expanded, missing := envsubst.ExpandEnvValue(normalized)
	envsubst.WarnMissing(warnings, "params", missing)

	result, ok := expanded.(map[string]any)
	if !ok {
		return nil, errors.New("failed to cast params")
	}
	return result, nil
}

// waitForDeployment polls the deployment until it reaches a terminal state,
// printing each status check to stdout. Returns the final Deployment on success
// or an error on FAILED/ABORTED/REJECTED, or when a non-zero timeout passes
// first. A timeout of zero waits until the deployment finishes or ctx ends.
func waitForDeployment(ctx context.Context, api DeployAPI, id string, timeout time.Duration) (*types.Deployment, error) {
	deadline := time.Now().Add(timeout)
	failures := 0
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		deployment, err := api.GetDeployment(ctx, id)
		if err != nil {
			// The API may be restarting, which is often why polling began.
			failures++
			if failures >= maxPollFailures {
				return nil, err
			}
			if sleepErr := sleepCtx(ctx, DeploymentStatusSleep); sleepErr != nil {
				return nil, sleepErr
			}
			continue
		}
		failures = 0

		fmt.Printf("Checking deployment status for %s: %s\n", id, deployment.Status)

		if final, done, terminalErr := terminalOutcome(deployment); done {
			return final, terminalErr
		}

		if timeout > 0 && time.Now().After(deadline) {
			return nil, fmt.Errorf("stopped waiting after %s: deployment %s is still %s and keeps running; follow it with `mass deployment logs %s`",
				timeout, id, deployment.Status, id)
		}

		if sleepErr := sleepCtx(ctx, DeploymentStatusSleep); sleepErr != nil {
			return nil, sleepErr
		}
	}
}

// maxPollFailures is how many status reads in a row may fail before
// waitForDeployment gives up: a minute at the default interval.
const maxPollFailures = 6

func sleepCtx(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// waitForDeploymentWithLogs tails the deployment's logs to w in real time,
// returning when the deployment reaches a terminal state. If the configured
// credentials can't open the streaming websocket (basic-auth /
// service-account), the call falls back to status polling — the deploy was
// created successfully, so the user shouldn't see a non-zero exit just
// because their auth doesn't support live tailing. A tail that fails
// partway also falls back to polling, so the exit code still reports how
// the deployment ended.
func waitForDeploymentWithLogs(ctx context.Context, api DeployAPI, id string, w io.Writer) (*types.Deployment, error) {
	err := api.TailLogs(ctx, id, w)
	if errors.Is(err, deployments.ErrStreamingRequiresPAT) {
		fmt.Fprintln(os.Stderr, "warning: log streaming requires a personal access token (mds_*/md_*); falling back to status polling")
		return waitForDeployment(ctx, api, id, DeploymentTimeout)
	}
	if errors.Is(err, context.Canceled) || ctx.Err() != nil {
		return nil, err
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: stopped streaming logs for deployment %s: %v; polling its status until it finishes\n", id, err)
		return waitForDeployment(ctx, api, id, 0)
	}

	// TailLogs returned cleanly, meaning the deployment is terminal. Fetch the
	// final record so we can report status + elapsed time consistently with
	// the polling path.
	final, getErr := api.GetDeployment(ctx, id)
	if getErr != nil {
		return waitForDeployment(ctx, api, id, 0)
	}
	fmt.Fprintf(w, "\n%s after %ds\n", final.Status, final.ElapsedTime)
	if _, done, terminalErr := terminalOutcome(final); done {
		return final, terminalErr
	}
	return final, nil
}

// terminalOutcome reports whether a deployment is in a terminal lifecycle
// state and, if so, the *Deployment to return and any error. A "terminal"
// status that isn't COMPLETED is reported as an error.
func terminalOutcome(d *types.Deployment) (*types.Deployment, bool, error) {
	if !deployments.IsTerminal(d.Status) {
		return nil, false, nil
	}
	if d.Status == string(deployments.StatusCompleted) {
		return d, true, nil
	}
	return d, true, fmt.Errorf("deployment %s in status %s", d.ID, d.Status)
}
