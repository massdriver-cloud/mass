package app_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/massdriver-cloud/mass/internal/commands/app"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/components"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/deployments"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/instances"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

type fakeAPI struct {
	components  map[string]*types.Component
	bundles     map[string]*types.Bundle
	project     *types.Project
	instances   map[string]*types.Instance
	deployments []types.Deployment

	added       []components.AddInput
	links       []components.AddLinkInput
	versionSets []string
	copies      []string
	listInputs  []deployments.ListInput
	calls       []string
	copyErr     error
	// failVersionSet makes the Nth SetInstanceVersion call fail, counting from 1.
	failVersionSet int
}

func (f *fakeAPI) GetComponent(_ context.Context, id string) (*types.Component, error) {
	if c, ok := f.components[id]; ok {
		return c, nil
	}
	return nil, fmt.Errorf("component %s not found", id)
}

func (f *fakeAPI) AddComponent(_ context.Context, projectID string, in components.AddInput) (*types.Component, error) {
	f.added = append(f.added, in)
	c := &types.Component{ID: projectID + "-" + in.ID, OciRepo: &types.OciRepo{Name: in.OciRepoName}}
	if f.components == nil {
		f.components = map[string]*types.Component{}
	}
	f.components[c.ID] = c
	return c, nil
}

func (f *fakeAPI) AddLink(_ context.Context, in components.AddLinkInput) (*types.Link, error) {
	f.links = append(f.links, in)
	return &types.Link{ID: "link-1", FromField: in.FromField, ToField: in.ToField}, nil
}

func (f *fakeAPI) GetBundle(_ context.Context, ref string) (*types.Bundle, error) {
	if b, ok := f.bundles[ref]; ok {
		return b, nil
	}
	return nil, fmt.Errorf("bundle %s not found", ref)
}

func (f *fakeAPI) GetProject(_ context.Context, _ string) (*types.Project, error) {
	return f.project, nil
}

func (f *fakeAPI) GetInstance(_ context.Context, id string) (*types.Instance, error) {
	if i, ok := f.instances[id]; ok {
		return i, nil
	}
	return nil, fmt.Errorf("instance %s not found", id)
}

func (f *fakeAPI) SetInstanceVersion(_ context.Context, id, version string) (*types.Instance, error) {
	f.versionSets = append(f.versionSets, id+"@"+version)
	f.calls = append(f.calls, "version")
	if len(f.versionSets) == f.failVersionSet {
		return nil, errors.New("version update refused")
	}
	return &types.Instance{ID: id}, nil
}

func (f *fakeAPI) CopyInstance(_ context.Context, sourceID, destinationID string, _ instances.CopyInput) (*types.Instance, error) {
	f.copies = append(f.copies, sourceID+"->"+destinationID)
	f.calls = append(f.calls, "copy")
	if f.copyErr != nil {
		return nil, f.copyErr
	}
	return &types.Instance{ID: destinationID}, nil
}

func (f *fakeAPI) ListDeployments(_ context.Context, in deployments.ListInput, limit int) ([]types.Deployment, error) {
	f.listInputs = append(f.listInputs, in)
	if len(f.deployments) > limit {
		return f.deployments[:limit], nil
	}
	return f.deployments, nil
}

func TestInstanceID(t *testing.T) {
	tests := []struct {
		name    string
		appID   string
		env     string
		want    string
		wantErr bool
	}{
		{name: "short env", appID: "billing-api", env: "dev", want: "billing-dev-api"},
		{name: "full env", appID: "billing-api", env: "billing-prod", want: "billing-prod-api"},
		{name: "env in another project", appID: "billing-api", env: "orders-dev", wantErr: true},
		{name: "empty env", appID: "billing-api", env: "", wantErr: true},
		{name: "not a component ID", appID: "billing", env: "dev", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := app.InstanceID(tc.appID, tc.env)
			if (err != nil) != tc.wantErr {
				t.Fatalf("got error %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestParseRef(t *testing.T) {
	tests := []struct {
		ref         string
		wantApp     string
		wantVersion string
		wantErr     bool
	}{
		{ref: "billing-api", wantApp: "billing-api"},
		{ref: "billing-api@1.9.0", wantApp: "billing-api", wantVersion: "1.9.0"},
		{ref: "billing-api@~1.9", wantApp: "billing-api", wantVersion: "~1.9"},
		{ref: "billing-api@", wantErr: true},
		{ref: "@1.9.0", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.ref, func(t *testing.T) {
			gotApp, gotVersion, err := app.ParseRef(tc.ref)
			if (err != nil) != tc.wantErr {
				t.Fatalf("got error %v, wantErr %v", err, tc.wantErr)
			}
			if gotApp != tc.wantApp || gotVersion != tc.wantVersion {
				t.Errorf("got %q@%q, want %q@%q", gotApp, gotVersion, tc.wantApp, tc.wantVersion)
			}
		})
	}
}

func TestDefaultComponentID(t *testing.T) {
	tests := []struct {
		name    string
		project string
		bundle  string
		want    string
		wantErr bool
	}{
		{name: "project prefix", project: "billing", bundle: "billing-api", want: "api"},
		{name: "no prefix", project: "billing", bundle: "ledger", want: "ledger"},
		{name: "hyphen left after prefix", project: "billing", bundle: "payments-worker", wantErr: true},
		{name: "too long", project: "billing", bundle: "billing-averyveryverylongname", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := app.DefaultComponentID(tc.project, tc.bundle)
			if (err != nil) != tc.wantErr {
				t.Fatalf("got error %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
