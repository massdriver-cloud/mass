package app_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/massdriver-cloud/mass/internal/commands/app"
	"github.com/massdriver-cloud/mass/internal/commands/instance"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

func TestSetVersion(t *testing.T) {
	tests := []struct {
		name            string
		instance        *types.Instance
		failVersionSet  int
		wantErr         bool
		wantRestoreErr  string
		wantVersionSets []string
	}{
		{
			name:            "restore puts back the previous version",
			instance:        &types.Instance{ID: "billing-dev-api", Version: "~1.8"},
			wantVersionSets: []string{"billing-dev-api@1.9", "billing-dev-api@~1.8"},
		},
		{
			name:    "instance not found",
			wantErr: true,
		},
		{
			name:            "setting the version fails",
			instance:        &types.Instance{ID: "billing-dev-api", Version: "~1.8"},
			failVersionSet:  1,
			wantErr:         true,
			wantVersionSets: []string{"billing-dev-api@1.9"},
		},
		{
			name:            "no previous version to put back",
			instance:        &types.Instance{ID: "billing-dev-api"},
			wantRestoreErr:  "had no version before",
			wantVersionSets: []string{"billing-dev-api@1.9"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			api := &fakeAPI{instances: map[string]*types.Instance{}, failVersionSet: tc.failVersionSet}
			if tc.instance != nil {
				api.instances[tc.instance.ID] = tc.instance
			}
			restore, err := app.SetVersion(t.Context(), api, "billing-dev-api", "1.9")
			if (err != nil) != tc.wantErr {
				t.Fatalf("got error %v, wantErr %v", err, tc.wantErr)
			}
			if err == nil {
				restoreErr := restore(t.Context())
				if tc.wantRestoreErr == "" && restoreErr != nil {
					t.Fatalf("restore: %v", restoreErr)
				}
				if tc.wantRestoreErr != "" && (restoreErr == nil || !strings.Contains(restoreErr.Error(), tc.wantRestoreErr)) {
					t.Fatalf("restore err = %v, want it to contain %q", restoreErr, tc.wantRestoreErr)
				}
			}
			if !slices.Equal(api.versionSets, tc.wantVersionSets) {
				t.Errorf("got version sets %v, want %v", api.versionSets, tc.wantVersionSets)
			}
		})
	}
}

func TestRestoreVersion(t *testing.T) {
	deployErr := errors.New("deploy failed")
	tests := []struct {
		name         string
		err          error
		restoreErr   error
		wantRestored bool
		wantRestore  bool
		wantInErr    string
	}{
		{
			name:         "deployment never created",
			err:          deployErr,
			wantRestored: true,
			wantRestore:  true,
		},
		{
			name: "deployment created then failed",
			err:  &instance.DeploymentCreatedError{Err: deployErr},
		},
		{
			name:        "putting back fails",
			err:         deployErr,
			restoreErr:  errors.New("refused"),
			wantRestore: true,
			wantInErr:   "putting back the version of `billing-dev-api` failed",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			called := false
			restore := func(context.Context) error {
				called = true
				return tc.restoreErr
			}
			restored, err := app.RestoreVersion(t.Context(), tc.err, "billing-dev-api", restore)
			if !errors.Is(err, deployErr) {
				t.Errorf("err = %v, want it to wrap %v", err, deployErr)
			}
			if restored != tc.wantRestored {
				t.Errorf("restored = %v, want %v", restored, tc.wantRestored)
			}
			if called != tc.wantRestore {
				t.Errorf("restore called = %v, want %v", called, tc.wantRestore)
			}
			if tc.wantInErr != "" && !strings.Contains(err.Error(), tc.wantInErr) {
				t.Errorf("err = %q, want it to contain %q", err, tc.wantInErr)
			}
		})
	}
}
