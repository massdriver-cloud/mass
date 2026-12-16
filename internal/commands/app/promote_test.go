package app_test

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/massdriver-cloud/mass/internal/commands/app"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/instances"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

func TestRunPromote(t *testing.T) {
	tests := []struct {
		name       string
		instances  map[string]*types.Instance
		from, to   string
		wantTarget string
		wantCalls  []string
		wantErr    bool
	}{
		{
			name: "sets the version then copies",
			instances: map[string]*types.Instance{
				"billing-dev-api":  {ID: "billing-dev-api", DeployedVersion: "1.9.0"},
				"billing-prod-api": {ID: "billing-prod-api", Version: "~1.8"},
			},
			from:       "dev",
			to:         "prod",
			wantTarget: "billing-prod-api",
			wantCalls:  []string{"version", "copy"},
		},
		{
			name:      "source never deployed",
			instances: map[string]*types.Instance{"billing-dev-api": {ID: "billing-dev-api"}},
			from:      "dev",
			to:        "prod",
			wantErr:   true,
		},
		{
			name:    "target in another project",
			from:    "dev",
			to:      "orders-prod",
			wantErr: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			api := &fakeAPI{instances: tc.instances}
			got, _, err := app.RunPromote(t.Context(), api, "billing-api", tc.from, tc.to, instances.CopyInput{}, io.Discard)
			if (err != nil) != tc.wantErr {
				t.Fatalf("got error %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.wantTarget {
				t.Errorf("got target %q, want %q", got, tc.wantTarget)
			}
			if !slices.Equal(api.calls, tc.wantCalls) {
				t.Errorf("got calls %v, want %v", api.calls, tc.wantCalls)
			}
			if !tc.wantErr {
				if api.versionSets[0] != "billing-prod-api@1.9.0" {
					t.Errorf("got version set %q", api.versionSets[0])
				}
				if api.copies[0] != "billing-dev-api->billing-prod-api" {
					t.Errorf("got copy %q", api.copies[0])
				}
			}
		})
	}
}

func TestRunPromotePutsBackTheVersion(t *testing.T) {
	newAPI := func() *fakeAPI {
		return &fakeAPI{instances: map[string]*types.Instance{
			"billing-dev-api":  {ID: "billing-dev-api", DeployedVersion: "1.9.0"},
			"billing-prod-api": {ID: "billing-prod-api", Version: "~1.8"},
		}}
	}

	t.Run("when the copy fails", func(t *testing.T) {
		api := newAPI()
		api.copyErr = errors.New("copy failed")
		if _, _, err := app.RunPromote(t.Context(), api, "billing-api", "dev", "prod", instances.CopyInput{}, io.Discard); err == nil {
			t.Fatal("want an error")
		}
		want := []string{"billing-prod-api@1.9.0", "billing-prod-api@~1.8"}
		if !slices.Equal(api.versionSets, want) {
			t.Errorf("got version sets %v, want %v", api.versionSets, want)
		}
	})

	t.Run("when the caller restores after a failed deploy", func(t *testing.T) {
		api := newAPI()
		_, restore, err := app.RunPromote(t.Context(), api, "billing-api", "dev", "prod", instances.CopyInput{}, io.Discard)
		if err != nil {
			t.Fatal(err)
		}
		if err = restore(t.Context()); err != nil {
			t.Fatal(err)
		}
		want := []string{"billing-prod-api@1.9.0", "billing-prod-api@~1.8"}
		if !slices.Equal(api.versionSets, want) {
			t.Errorf("got version sets %v, want %v", api.versionSets, want)
		}
	})

	t.Run("when putting back fails too", func(t *testing.T) {
		api := newAPI()
		api.copyErr = errors.New("copy failed")
		api.failVersionSet = 2
		_, _, err := app.RunPromote(t.Context(), api, "billing-api", "dev", "prod", instances.CopyInput{}, io.Discard)
		if err == nil || !strings.Contains(err.Error(), "putting back the version of `billing-prod-api` failed") {
			t.Fatalf("err = %v, want it to say putting back failed", err)
		}
	})
}
