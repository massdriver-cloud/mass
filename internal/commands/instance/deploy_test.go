package instance_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/massdriver-cloud/mass/internal/commands/instance"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/deployments"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

// fakeDeployAPI is a hand-rolled stub for instance.DeployAPI. Each test sets
// the fields it cares about; the captured Create input is what most assertions
// inspect.
type fakeDeployAPI struct {
	instance       *types.Instance
	getInstanceErr error

	deployment      *types.Deployment
	createErr       error
	gotCreateInput  deployments.CreateInput
	gotCreateInstID string

	proposeErr      error
	gotProposeInput deployments.ProposeInput
	proposeCalled   bool

	finalDeployment  *types.Deployment
	getDeploymentErr error
	// getFailures is how many of the next GetDeployment calls fail.
	getFailures int

	tailErr error

	// calls records the order of the create, propose, get and tail calls.
	calls []string
}

func (f *fakeDeployAPI) GetInstance(_ context.Context, id string) (*types.Instance, error) {
	if f.getInstanceErr != nil {
		return nil, f.getInstanceErr
	}
	// stamp the requested ID onto a copy so callers don't have to pre-set it.
	inst := *f.instance
	if inst.ID == "" {
		inst.ID = id
	}
	return &inst, nil
}

func (f *fakeDeployAPI) CreateDeployment(_ context.Context, instanceID string, in deployments.CreateInput) (*types.Deployment, error) {
	f.calls = append(f.calls, "create")
	f.gotCreateInstID = instanceID
	f.gotCreateInput = in
	if f.createErr != nil {
		return nil, f.createErr
	}
	return f.deployment, nil
}

func (f *fakeDeployAPI) ProposeDeployment(_ context.Context, instanceID string, in deployments.ProposeInput) (*types.Deployment, error) {
	f.calls = append(f.calls, "propose")
	f.proposeCalled = true
	f.gotCreateInstID = instanceID
	f.gotProposeInput = in
	if f.proposeErr != nil {
		return nil, f.proposeErr
	}
	return f.deployment, nil
}

func (f *fakeDeployAPI) GetDeployment(_ context.Context, _ string) (*types.Deployment, error) {
	f.calls = append(f.calls, "get")
	if f.getDeploymentErr != nil {
		return nil, f.getDeploymentErr
	}
	if f.getFailures > 0 {
		f.getFailures--
		return nil, errors.New("502 Bad Gateway")
	}
	return f.finalDeployment, nil
}

func (f *fakeDeployAPI) TailLogs(_ context.Context, _ string, _ io.Writer) error {
	f.calls = append(f.calls, "tail")
	return f.tailErr
}

// newDeployFake spins up a fake wired for the happy-path shape: one instance
// to fetch, one deployment to return on Create, and one final deployment status
// to return on the post-create Get poll.
func newDeployFake(instanceParams map[string]any, finalStatus string) *fakeDeployAPI {
	return &fakeDeployAPI{
		instance: &types.Instance{
			ID:     "inst-1",
			Name:   "cache",
			Status: "PROVISIONED",
			Params: instanceParams,
		},
		deployment:      &types.Deployment{ID: "dep-1", Status: "PENDING"},
		finalDeployment: &types.Deployment{ID: "dep-1", Status: finalStatus},
	}
}

func TestRunDeployReusesLastConfig(t *testing.T) {
	api := newDeployFake(map[string]any{"size": "small"}, "COMPLETED")
	instance.DeploymentStatusSleep = 0 //nolint:reassign // intentionally overriding sleep duration in tests

	dep, err := instance.RunDeploy(t.Context(), api, "ecomm-prod-cache", instance.DeployOptions{Message: "redeploy"})
	if err != nil {
		t.Fatal(err)
	}
	if dep.Status != "COMPLETED" {
		t.Errorf("got %s, wanted COMPLETED", dep.Status)
	}

	if api.gotCreateInput.Message != "redeploy" {
		t.Errorf("expected message 'redeploy', got %q", api.gotCreateInput.Message)
	}
	if api.gotCreateInput.Action != deployments.ActionProvision {
		t.Errorf("expected action PROVISION, got %q", api.gotCreateInput.Action)
	}

	wantParams := map[string]any{"size": "small"}
	if !reflect.DeepEqual(api.gotCreateInput.Params, wantParams) {
		t.Errorf("got params %v, wanted %v", api.gotCreateInput.Params, wantParams)
	}
}

func TestRunDeployWithParamsReplacesConfig(t *testing.T) {
	instance.DeploymentStatusSleep = 0 //nolint:reassign // intentionally overriding sleep duration in tests
	t.Setenv("MEMORY_AMT", "6")
	t.Setenv("MASS_TEST_QUOTED", `say "hi" \ bye`)
	t.Setenv("MASS_TEST_KEY", "tier")

	tests := []struct {
		name        string
		params      map[string]any
		want        map[string]any
		wantWarning string
	}{
		{
			name:   "braced var set",
			params: map[string]any{"size": "${MEMORY_AMT}GB"},
			want:   map[string]any{"size": "6GB"},
		},
		{
			name:   "bare var set",
			params: map[string]any{"size": "$MEMORY_AMT"},
			want:   map[string]any{"size": "6"},
		},
		{
			name:        "unset var kept literally",
			params:      map[string]any{"password": "hunter$UNSET_MASS_VAR"},
			want:        map[string]any{"password": "hunter$UNSET_MASS_VAR"},
			wantWarning: "$UNSET_MASS_VAR",
		},
		{
			name:   "value with quotes and backslash stays one string",
			params: map[string]any{"greeting": "${MASS_TEST_QUOTED}", "other": "kept"},
			want:   map[string]any{"greeting": `say "hi" \ bye`, "other": "kept"},
		},
		{
			name:   "map key expands",
			params: map[string]any{"${MASS_TEST_KEY}": "gold"},
			want:   map[string]any{"tier": "gold"},
		},
		{
			name:   "double dollar escapes",
			params: map[string]any{"price": "$$MEMORY_AMT"},
			want:   map[string]any{"price": "$MEMORY_AMT"},
		},
		{
			name: "jq expressions in nested params kept",
			params: map[string]any{
				"automation": map[string]any{
					"filters": []any{"select(.status == $status) | {action: $action}"},
					"memory":  "${MEMORY_AMT}",
					"retries": 3,
				},
			},
			want: map[string]any{
				"automation": map[string]any{
					"filters": []any{"select(.status == $status) | {action: $action}"},
					"memory":  "6",
					"retries": float64(3),
				},
			},
			wantWarning: "$action, $status",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newDeployFake(map[string]any{"size": "small"}, "COMPLETED")
			var warnings bytes.Buffer
			opts := instance.DeployOptions{Params: tt.params, Warnings: &warnings}

			if _, err := instance.RunDeploy(t.Context(), api, "ecomm-prod-cache", opts); err != nil {
				t.Fatal(err)
			}

			if !reflect.DeepEqual(api.gotCreateInput.Params, tt.want) {
				t.Errorf("got params %v, wanted %v", api.gotCreateInput.Params, tt.want)
			}
			if tt.wantWarning == "" && warnings.Len() != 0 {
				t.Errorf("unexpected warning %q", warnings.String())
			}
			if tt.wantWarning != "" && !strings.Contains(warnings.String(), tt.wantWarning) {
				t.Errorf("warning %q does not mention %q", warnings.String(), tt.wantWarning)
			}
		})
	}
}

func TestRunDeployWithPatchQueriesUpdatesLastConfig(t *testing.T) {
	api := newDeployFake(map[string]any{"cidr": "10.0.0.0/16", "name": "keep"}, "COMPLETED")
	instance.DeploymentStatusSleep = 0 //nolint:reassign // intentionally overriding sleep duration in tests

	opts := instance.DeployOptions{
		PatchQueries: []string{`.cidr = "10.0.0.0/20"`},
	}

	if _, err := instance.RunDeploy(t.Context(), api, "ecomm-prod-cache", opts); err != nil {
		t.Fatal(err)
	}

	wantParams := map[string]any{"cidr": "10.0.0.0/20", "name": "keep"}
	if !reflect.DeepEqual(api.gotCreateInput.Params, wantParams) {
		t.Errorf("got params %v, wanted %v", api.gotCreateInput.Params, wantParams)
	}
}

func TestRunDeployWithDecommissionAction(t *testing.T) {
	api := newDeployFake(map[string]any{"size": "small"}, "COMPLETED")
	instance.DeploymentStatusSleep = 0 //nolint:reassign // intentionally overriding sleep duration in tests

	_, err := instance.RunDeploy(t.Context(), api, "ecomm-prod-cache", instance.DeployOptions{
		Action: deployments.ActionDecommission,
	})
	if err != nil {
		t.Fatal(err)
	}

	if api.gotCreateInput.Action != deployments.ActionDecommission {
		t.Errorf("expected action DECOMMISSION, got %q", api.gotCreateInput.Action)
	}

	wantParams := map[string]any{"size": "small"}
	if !reflect.DeepEqual(api.gotCreateInput.Params, wantParams) {
		t.Errorf("got params %v, wanted %v", api.gotCreateInput.Params, wantParams)
	}
}

func TestRunDeployWithPlanAction(t *testing.T) {
	api := newDeployFake(map[string]any{"size": "small"}, "COMPLETED")
	instance.DeploymentStatusSleep = 0 //nolint:reassign // intentionally overriding sleep duration in tests

	_, err := instance.RunDeploy(t.Context(), api, "ecomm-prod-cache", instance.DeployOptions{
		Action: deployments.ActionPlan,
	})
	if err != nil {
		t.Fatal(err)
	}

	if api.gotCreateInput.Action != deployments.ActionPlan {
		t.Errorf("expected action PLAN, got %q", api.gotCreateInput.Action)
	}

	wantParams := map[string]any{"size": "small"}
	if !reflect.DeepEqual(api.gotCreateInput.Params, wantParams) {
		t.Errorf("got params %v, wanted %v", api.gotCreateInput.Params, wantParams)
	}
}

func TestRunDeployPlanWithVersion(t *testing.T) {
	api := newDeployFake(map[string]any{"size": "small"}, "COMPLETED")
	instance.DeploymentStatusSleep = 0 //nolint:reassign // intentionally overriding sleep duration in tests

	_, err := instance.RunDeploy(t.Context(), api, "ecomm-prod-cache", instance.DeployOptions{
		Action:  deployments.ActionPlan,
		Version: "~1.9",
	})
	if err != nil {
		t.Fatal(err)
	}

	if api.gotCreateInput.Version != "~1.9" {
		t.Errorf("got version %q, wanted ~1.9", api.gotCreateInput.Version)
	}
}

func TestRunDeployProposeDoesNotPoll(t *testing.T) {
	api := newDeployFake(map[string]any{"size": "small"}, "COMPLETED")
	api.deployment = &types.Deployment{ID: "dep-1", Status: "PROPOSED"}
	// A poll would panic here: finalDeployment is set, but GetDeployment must
	// never be reached on the propose path.
	api.finalDeployment = nil

	dep, err := instance.RunDeploy(t.Context(), api, "ecomm-prod-cache", instance.DeployOptions{
		Action:  deployments.ActionProvision,
		Message: "please review",
		Propose: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	if !api.proposeCalled {
		t.Error("expected ProposeDeployment to be called")
	}
	if api.gotCreateInput.Action != "" {
		t.Errorf("expected CreateDeployment not to be called, got action %q", api.gotCreateInput.Action)
	}
	if api.gotProposeInput.Action != deployments.ActionProvision {
		t.Errorf("expected proposed action PROVISION, got %q", api.gotProposeInput.Action)
	}
	if api.gotProposeInput.Message != "please review" {
		t.Errorf("got message %q, wanted %q", api.gotProposeInput.Message, "please review")
	}
	if dep.Status != "PROPOSED" {
		t.Errorf("got status %s, wanted PROPOSED", dep.Status)
	}
}

func TestRunDeployFailsWhenDeploymentFails(t *testing.T) {
	api := newDeployFake(map[string]any{}, "FAILED")
	instance.DeploymentStatusSleep = 0 //nolint:reassign // intentionally overriding sleep duration in tests

	if _, err := instance.RunDeploy(t.Context(), api, "ecomm-prod-cache", instance.DeployOptions{}); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRunDeployTimeoutIsAnError(t *testing.T) {
	api := newDeployFake(map[string]any{}, "RUNNING")
	instance.DeploymentStatusSleep = 0 //nolint:reassign // intentionally overriding sleep duration in tests
	defaultTimeout := instance.DeploymentTimeout
	instance.DeploymentTimeout = time.Nanosecond                      //nolint:reassign // intentionally overriding timeout in tests
	t.Cleanup(func() { instance.DeploymentTimeout = defaultTimeout }) //nolint:reassign // restore for later tests

	dep, err := instance.RunDeploy(t.Context(), api, "ecomm-prod-cache", instance.DeployOptions{})
	if err == nil {
		t.Fatalf("got deployment %v and nil error, want a timeout error", dep)
	}
	for _, want := range []string{"dep-1 is still RUNNING", "mass deployment logs dep-1"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("err = %q, want it to contain %q", err, want)
		}
	}
}

func TestRunDeployPollsWhenTheLogTailFails(t *testing.T) {
	instance.DeploymentStatusSleep = 0 //nolint:reassign // intentionally overriding sleep duration in tests

	for _, tc := range []struct {
		status      string
		getFailures int
		wantErr     string
	}{
		{status: "COMPLETED"},
		{status: "FAILED", wantErr: "deployment dep-1 in status FAILED"},
		{status: "COMPLETED", getFailures: 2},
	} {
		status, wantErr := tc.status, tc.wantErr
		t.Run(fmt.Sprintf("%s after %d failed reads", status, tc.getFailures), func(t *testing.T) {
			api := newDeployFake(map[string]any{"size": "small"}, status)
			api.tailErr = errors.New("absinthe socket closed")
			api.getFailures = tc.getFailures

			dep, err := instance.RunDeploy(t.Context(), api, "ecomm-prod-cache", instance.DeployOptions{LogWriter: io.Discard})
			if wantErr == "" && err != nil {
				t.Fatalf("RunDeploy: %v", err)
			}
			if wantErr != "" && (err == nil || err.Error() != wantErr) {
				t.Fatalf("err = %v, want %q", err, wantErr)
			}
			if dep.Status != status {
				t.Errorf("status = %s, want %s", dep.Status, status)
			}
		})
	}
}

func TestRunDeployStarted(t *testing.T) {
	instance.DeploymentStatusSleep = 0 //nolint:reassign // intentionally overriding sleep duration in tests

	tests := []struct {
		name      string
		opts      instance.DeployOptions
		status    string
		createErr error
		wantErr   bool
		want      []string
	}{
		{
			name:   "before streaming logs",
			opts:   instance.DeployOptions{Action: deployments.ActionPlan, LogWriter: io.Discard},
			status: "COMPLETED",
			want:   []string{"create", "started dep-1", "tail", "get"},
		},
		{
			name:   "before polling",
			opts:   instance.DeployOptions{Action: deployments.ActionDecommission},
			status: "COMPLETED",
			want:   []string{"create", "started dep-1", "get"},
		},
		{
			name:    "when the run fails",
			opts:    instance.DeployOptions{Action: deployments.ActionPlan},
			status:  "FAILED",
			wantErr: true,
			want:    []string{"create", "started dep-1", "get"},
		},
		{
			name:      "not when create fails",
			opts:      instance.DeployOptions{Action: deployments.ActionPlan},
			createErr: errors.New("forbidden"),
			wantErr:   true,
			want:      []string{"create"},
		},
		{
			name: "not for a proposal",
			opts: instance.DeployOptions{Action: deployments.ActionDecommission, Propose: true},
			want: []string{"propose"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := newDeployFake(map[string]any{"size": "small"}, tt.status)
			api.createErr = tt.createErr
			tt.opts.Started = func(d *types.Deployment) { api.calls = append(api.calls, "started "+d.ID) }

			_, err := instance.RunDeploy(t.Context(), api, "ecomm-prod-cache", tt.opts)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %t", err, tt.wantErr)
			}
			if !reflect.DeepEqual(api.calls, tt.want) {
				t.Errorf("got calls %v, wanted %v", api.calls, tt.want)
			}
		})
	}
}
