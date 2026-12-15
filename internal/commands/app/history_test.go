package app_test

import (
	"testing"

	"github.com/massdriver-cloud/mass/internal/commands/app"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/deployments"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

func deps(statuses ...string) []types.Deployment {
	out := make([]types.Deployment, len(statuses))
	for i, s := range statuses {
		out[i] = types.Deployment{ID: "d" + string(rune('0'+i)), Status: s}
	}
	return out
}

func TestRollbackTarget(t *testing.T) {
	tests := []struct {
		name    string
		deps    []types.Deployment
		want    string
		wantErr bool
	}{
		{name: "newest completed: the completed one before it", deps: deps("COMPLETED", "COMPLETED"), want: "d1"},
		{name: "skips failures between", deps: deps("COMPLETED", "FAILED", "COMPLETED"), want: "d2"},
		{name: "newest failed: the newest completed", deps: deps("FAILED", "COMPLETED", "COMPLETED"), want: "d1"},
		{name: "newest aborted: the newest completed", deps: deps("ABORTED", "COMPLETED"), want: "d1"},
		{name: "proposals never ran", deps: deps("PROPOSED", "REJECTED", "COMPLETED", "COMPLETED"), want: "d3"},
		{name: "in progress", deps: deps("RUNNING", "COMPLETED"), wantErr: true},
		{name: "only one completed", deps: deps("COMPLETED"), wantErr: true},
		{name: "none", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := app.RollbackTarget(tc.deps)
			if (err != nil) != tc.wantErr {
				t.Fatalf("got error %v, wantErr %v", err, tc.wantErr)
			}
			if !tc.wantErr && got.ID != tc.want {
				t.Errorf("got %q, want %q", got.ID, tc.want)
			}
		})
	}
}

func TestFindRollbackTarget(t *testing.T) {
	api := &fakeAPI{deployments: deps("COMPLETED", "COMPLETED")}
	got, err := app.FindRollbackTarget(t.Context(), api, "billing-prod-api")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "d1" {
		t.Errorf("got %q, want d1", got.ID)
	}
	in := api.listInputs[0]
	if in.InstanceID != "billing-prod-api" || in.Action != deployments.ActionProvision || in.SortOrder != deployments.SortDesc {
		t.Errorf("got list input %+v", in)
	}
}

func TestLatestDeployment(t *testing.T) {
	tests := []struct {
		name    string
		deps    []types.Deployment
		want    string
		wantErr bool
	}{
		{name: "newest first", deps: deps("RUNNING", "COMPLETED"), want: "d0"},
		{name: "none", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			api := &fakeAPI{deployments: tc.deps}
			got, err := app.LatestDeployment(t.Context(), api, "billing-dev-api")
			if (err != nil) != tc.wantErr {
				t.Fatalf("got error %v, wantErr %v", err, tc.wantErr)
			}
			if !tc.wantErr && got.ID != tc.want {
				t.Errorf("got %q, want %q", got.ID, tc.want)
			}
		})
	}
}
