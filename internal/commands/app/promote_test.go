package app_test

import (
	"io"
	"slices"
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
			name:       "sets the version then copies",
			instances:  map[string]*types.Instance{"billing-dev-api": {ID: "billing-dev-api", DeployedVersion: "1.9.0"}},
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
			got, err := app.RunPromote(t.Context(), api, "billing-api", tc.from, tc.to, instances.CopyInput{}, io.Discard)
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
