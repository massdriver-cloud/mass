package instance_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/massdriver-cloud/mass/internal/commands/instance"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

type fakeStateAPI struct {
	inst       *types.Instance
	getErr     error
	unlockErr  error
	unlockedID string
	unlocked   string
}

func (f *fakeStateAPI) Get(_ context.Context, _ string) (*types.Instance, error) {
	return f.inst, f.getErr
}

func (f *fakeStateAPI) ForceUnlockState(_ context.Context, id, step string) (*types.Instance, error) {
	f.unlockedID, f.unlocked = id, step
	return f.inst, f.unlockErr
}

func stateInstance(steps ...string) *types.Instance {
	inst := &types.Instance{ID: "ecomm-prod-db"}
	for _, s := range steps {
		inst.StatePaths = append(inst.StatePaths, types.InstanceStatePath{
			StepName: s,
			StateURL: "https://api.massdriver.cloud/state/ecomm-prod-db/" + s,
		})
	}
	return inst
}

func TestRunStateList(t *testing.T) {
	tests := []struct {
		name    string
		api     *fakeStateAPI
		want    []string
		wantErr bool
	}{
		{
			name: "two steps",
			api:  &fakeStateAPI{inst: stateInstance("src", "k8s")},
			want: []string{"src", "https://api.massdriver.cloud/state/ecomm-prod-db/src", "k8s", "https://api.massdriver.cloud/state/ecomm-prod-db/k8s"},
		},
		{
			name: "no state",
			api:  &fakeStateAPI{inst: stateInstance()},
			want: []string{"Instance ecomm-prod-db has no state."},
		},
		{
			name:    "get fails",
			api:     &fakeStateAPI{getErr: errors.New("not found")},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := instance.RunStateList(t.Context(), tt.api, "ecomm-prod-db", &out)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %t", err, tt.wantErr)
			}
			for _, w := range tt.want {
				if !strings.Contains(out.String(), w) {
					t.Errorf("output missing %q:\n%s", w, out.String())
				}
			}
		})
	}
}

func TestRunStateBackend(t *testing.T) {
	tests := []struct {
		name    string
		inst    *types.Instance
		step    string
		want    string
		wantErr string
	}{
		{
			name: "only step is the default",
			inst: stateInstance("src"),
			want: `export TF_HTTP_ADDRESS='https://api.massdriver.cloud/state/ecomm-prod-db/src'
export TF_HTTP_LOCK_ADDRESS='https://api.massdriver.cloud/state/ecomm-prod-db/src'
export TF_HTTP_UNLOCK_ADDRESS='https://api.massdriver.cloud/state/ecomm-prod-db/src'
export TF_HTTP_USERNAME='my-org'
# Set TF_HTTP_PASSWORD to a personal access token or service account secret.
`,
		},
		{
			name: "named step",
			inst: stateInstance("src", "k8s"),
			step: "k8s",
			want: `export TF_HTTP_ADDRESS='https://api.massdriver.cloud/state/ecomm-prod-db/k8s'
export TF_HTTP_LOCK_ADDRESS='https://api.massdriver.cloud/state/ecomm-prod-db/k8s'
export TF_HTTP_UNLOCK_ADDRESS='https://api.massdriver.cloud/state/ecomm-prod-db/k8s'
export TF_HTTP_USERNAME='my-org'
# Set TF_HTTP_PASSWORD to a personal access token or service account secret.
`,
		},
		{
			name:    "several steps need --step",
			inst:    stateInstance("src", "k8s"),
			wantErr: "instance ecomm-prod-db has several steps; choose one with --step: src, k8s",
		},
		{
			name: "values are single-quoted for eval",
			inst: &types.Instance{ID: "ecomm-prod-db", StatePaths: []types.InstanceStatePath{{StepName: "src", StateURL: "https://x/$HOME/it's"}}},
			want: `export TF_HTTP_ADDRESS='https://x/$HOME/it'\''s'
export TF_HTTP_LOCK_ADDRESS='https://x/$HOME/it'\''s'
export TF_HTTP_UNLOCK_ADDRESS='https://x/$HOME/it'\''s'
export TF_HTTP_USERNAME='my-org'
# Set TF_HTTP_PASSWORD to a personal access token or service account secret.
`,
		},
		{
			name:    "unknown step",
			inst:    stateInstance("src", "k8s"),
			step:    "db",
			wantErr: `instance ecomm-prod-db has no step "db"; its steps are: src, k8s`,
		},
		{
			name:    "no state",
			inst:    stateInstance(),
			wantErr: "instance ecomm-prod-db has no state",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			err := instance.RunStateBackend(t.Context(), &fakeStateAPI{inst: tt.inst}, "ecomm-prod-db", tt.step, "my-org", &out)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("got error %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if out.String() != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", out.String(), tt.want)
			}
		})
	}
}

func TestRunStateUnlock(t *testing.T) {
	tests := []struct {
		name         string
		inst         *types.Instance
		step         string
		force        bool
		input        string
		unlockErr    error
		wantUnlocked string
		wantOut      string
		wantErr      string
	}{
		{name: "confirmed", input: "src\n", wantUnlocked: "src", wantOut: "Unlocked the state of step `src` on instance `ecomm-prod-db`"},
		{name: "confirmed without a newline", input: "src", wantUnlocked: "src", wantOut: "Unlocked the state"},
		{name: "forced", force: true, wantUnlocked: "src", wantOut: "Unlocked the state"},
		{name: "named step", inst: stateInstance("src", "k8s"), step: "k8s", force: true, wantUnlocked: "k8s", wantOut: "step `k8s`"},
		{name: "wrong answer", input: "yes\n", wantOut: "Unlock cancelled."},
		{name: "no input", wantErr: "no confirmation given; set --force to unlock without one"},
		{name: "unknown step", step: "db", force: true, wantErr: `instance ecomm-prod-db has no step "db"; its steps are: src`},
		{name: "several steps need --step", inst: stateInstance("src", "k8s"), force: true, wantErr: "instance ecomm-prod-db has several steps; choose one with --step: src, k8s"},
		{name: "unlock fails", force: true, unlockErr: errors.New("forbidden"), wantUnlocked: "src", wantErr: "forbidden"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inst := tt.inst
			if inst == nil {
				inst = stateInstance("src")
			}
			api := &fakeStateAPI{inst: inst, unlockErr: tt.unlockErr}
			var out bytes.Buffer
			err := instance.RunStateUnlock(t.Context(), api, "ecomm-prod-db", tt.step, tt.force, strings.NewReader(tt.input), &out)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("got error %v, want %q", err, tt.wantErr)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if api.unlocked != tt.wantUnlocked {
				t.Errorf("unlocked step %q, want %q", api.unlocked, tt.wantUnlocked)
			}
			if tt.wantUnlocked != "" && api.unlockedID != "ecomm-prod-db" {
				t.Errorf("unlocked instance %q, want ecomm-prod-db", api.unlockedID)
			}
			if !strings.Contains(out.String(), tt.wantOut) {
				t.Errorf("output %q does not contain %q", out.String(), tt.wantOut)
			}
		})
	}
}
