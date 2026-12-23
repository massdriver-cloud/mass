package instance

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/massdriver-cloud/mass/internal/cli"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

// StateAPI is the slice of the SDK the state commands use.
type StateAPI interface {
	Get(ctx context.Context, id string) (*types.Instance, error)
	ForceUnlockState(ctx context.Context, id, step string) (*types.Instance, error)
}

// NewStateAPI returns the production [StateAPI] backed by the SDK client.
func NewStateAPI(c *massdriver.Client) StateAPI { return c.Instances }

// RunStateList writes each step of the instance and the URL of its state.
func RunStateList(ctx context.Context, api StateAPI, id string, out io.Writer) error {
	inst, err := api.Get(ctx, id)
	if err != nil {
		return err
	}
	if len(inst.StatePaths) == 0 {
		fmt.Fprintf(out, "Instance %s has no state.\n", inst.ID)
		return nil
	}
	tbl := cli.NewTable("Step", "State URL").WithWriter(out)
	for _, p := range inst.StatePaths {
		tbl.AddRow(p.StepName, p.StateURL)
	}
	tbl.Print()
	return nil
}

// RunStateBackend writes the environment variables that point the OpenTofu or
// Terraform http backend at one step's state. It never writes the access
// token: the password line is left for the user to fill in.
func RunStateBackend(ctx context.Context, api StateAPI, id, step, organizationID string, out io.Writer) error {
	inst, err := api.Get(ctx, id)
	if err != nil {
		return err
	}
	path, err := statePath(inst, step)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "export TF_HTTP_ADDRESS=%s\n", shellQuote(path.StateURL))
	fmt.Fprintf(out, "export TF_HTTP_LOCK_ADDRESS=%s\n", shellQuote(path.StateURL))
	fmt.Fprintf(out, "export TF_HTTP_UNLOCK_ADDRESS=%s\n", shellQuote(path.StateURL))
	fmt.Fprintf(out, "export TF_HTTP_USERNAME=%s\n", shellQuote(organizationID))
	fmt.Fprintln(out, "# Set TF_HTTP_PASSWORD to a personal access token or service account secret.")
	return nil
}

// RunStateUnlock force-unlocks one step's state after the user types the step
// name, unless force is set.
func RunStateUnlock(ctx context.Context, api StateAPI, id, step string, force bool, in io.Reader, out io.Writer) error {
	inst, err := api.Get(ctx, id)
	if err != nil {
		return err
	}
	path, err := statePath(inst, step)
	if err != nil {
		return err
	}
	if !force {
		fmt.Fprintf(out, "Unlock only when no deployment is running: two runs writing the same state can corrupt it.\nType `%s` to force-unlock the state of step `%s` on instance `%s`: ", path.StepName, path.StepName, inst.ID)
		answer, readErr := bufio.NewReader(in).ReadString('\n')
		if readErr != nil && answer == "" {
			return errors.New("no confirmation given; set --force to unlock without one")
		}
		if strings.TrimSpace(answer) != path.StepName {
			fmt.Fprintln(out, "Unlock cancelled.")
			return nil
		}
	}
	if _, err := api.ForceUnlockState(ctx, inst.ID, path.StepName); err != nil {
		return err
	}
	fmt.Fprintf(out, "Unlocked the state of step `%s` on instance `%s`\n", path.StepName, inst.ID)
	return nil
}

func statePath(inst *types.Instance, step string) (types.InstanceStatePath, error) {
	if len(inst.StatePaths) == 0 {
		return types.InstanceStatePath{}, fmt.Errorf("instance %s has no state", inst.ID)
	}
	if step == "" && len(inst.StatePaths) == 1 {
		return inst.StatePaths[0], nil
	}
	steps := make([]string, 0, len(inst.StatePaths))
	for _, p := range inst.StatePaths {
		if p.StepName == step {
			return p, nil
		}
		steps = append(steps, p.StepName)
	}
	if step == "" {
		return types.InstanceStatePath{}, fmt.Errorf("instance %s has several steps; choose one with --step: %s", inst.ID, strings.Join(steps, ", "))
	}
	return types.InstanceStatePath{}, fmt.Errorf("instance %s has no step %q; its steps are: %s", inst.ID, step, strings.Join(steps, ", "))
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
