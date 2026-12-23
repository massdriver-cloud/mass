package organization_test

import (
	"bytes"
	"context"
	"errors"
	"iter"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/massdriver-cloud/mass/internal/commands/organization"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/organizations"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

type fakeAPI struct {
	attrs     []types.CustomAttribute
	listErr   error
	createErr error

	gotCreate   *organizations.CreateCustomAttributeInput
	gotUpdateID string
	gotUpdate   *organizations.UpdateCustomAttributeInput
	gotDeleteID string
}

func (f *fakeAPI) IterCustomAttributes(_ context.Context, _ organizations.ListCustomAttributesInput) iter.Seq2[types.CustomAttribute, error] {
	return func(yield func(types.CustomAttribute, error) bool) {
		if f.listErr != nil {
			yield(types.CustomAttribute{}, f.listErr)
			return
		}
		for _, a := range f.attrs {
			if !yield(a, nil) {
				return
			}
		}
	}
}

func (f *fakeAPI) CreateCustomAttribute(_ context.Context, in organizations.CreateCustomAttributeInput) (*types.CustomAttribute, error) {
	f.gotCreate = &in
	if f.createErr != nil {
		return nil, f.createErr
	}
	return &types.CustomAttribute{ID: "new", Key: in.Key, Scope: string(in.Scope), Values: in.Values}, nil
}

func (f *fakeAPI) UpdateCustomAttribute(_ context.Context, id string, in organizations.UpdateCustomAttributeInput) (*types.CustomAttribute, error) {
	f.gotUpdateID, f.gotUpdate = id, &in
	attr := &types.CustomAttribute{ID: id, Key: "team", Values: in.Values}
	if in.Required != nil {
		attr.Required = *in.Required
	}
	return attr, nil
}

func (f *fakeAPI) DeleteCustomAttribute(_ context.Context, id string) (*types.CustomAttribute, error) {
	f.gotDeleteID = id
	return &types.CustomAttribute{ID: id}, nil
}

var existing = []types.CustomAttribute{
	{ID: "id-team", Key: "team", Scope: "PROJECT", Required: true, Values: []string{"ops", "web"}},
	{ID: "id-owner", Key: "owner", Scope: "ENVIRONMENT", Values: []string{"alice"}},
}

func TestRunAttributeList(t *testing.T) {
	tests := []struct {
		name    string
		api     *fakeAPI
		output  string
		want    []string
		wantErr string
	}{
		{name: "table", api: &fakeAPI{attrs: existing}, output: "table", want: []string{"Key", "team", "project", "true", "ops, web", "owner", "environment"}},
		{name: "json", api: &fakeAPI{attrs: existing}, output: "json", want: []string{`"key": "team"`, `"scope": "ENVIRONMENT"`}},
		{name: "empty json is an array", api: &fakeAPI{}, output: "json", want: []string{"[]"}},
		{name: "bad output", api: &fakeAPI{attrs: existing}, output: "yaml", wantErr: "unsupported output format: yaml"},
		{name: "list fails", api: &fakeAPI{listErr: errors.New("forbidden")}, output: "json", wantErr: "forbidden"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := os.CreateTemp(t.TempDir(), "out")
			if err != nil {
				t.Fatal(err)
			}
			err = organization.RunAttributeList(t.Context(), tt.api, tt.output, f)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("got error %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			got, _ := os.ReadFile(f.Name())
			for _, w := range tt.want {
				if !strings.Contains(string(got), w) {
					t.Errorf("output missing %q:\n%s", w, got)
				}
			}
		})
	}
}

func TestRunAttributeCreate(t *testing.T) {
	tests := []struct {
		name      string
		scope     string
		required  bool
		createErr error
		want      *organizations.CreateCustomAttributeInput
		wantErr   string
	}{
		{name: "project scope", scope: "project", required: true, want: &organizations.CreateCustomAttributeInput{Key: "team", Scope: organizations.AttributeScopeProject, Values: []string{"ops", "web"}}},
		{name: "scope is case-insensitive", scope: "Repo", want: &organizations.CreateCustomAttributeInput{Key: "team", Scope: organizations.AttributeScopeRepo, Values: []string{"ops", "web"}}},
		{name: "unknown scope", scope: "org", wantErr: `scope "org" must be one of project, environment, component, repo`},
		{name: "server refuses", scope: "project", createErr: errors.New("key already exists"), wantErr: "key already exists"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &fakeAPI{createErr: tt.createErr}
			var out bytes.Buffer
			err := organization.RunAttributeCreate(t.Context(), api, "team", tt.scope, []string{"ops", "web"}, tt.required, &out)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("got error %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			got := *api.gotCreate
			if got.Required == nil || *got.Required != tt.required {
				t.Errorf("required = %v, want %t", got.Required, tt.required)
			}
			got.Required = nil
			if !reflect.DeepEqual(&got, tt.want) {
				t.Errorf("create input = %+v, want %+v", got, *tt.want)
			}
		})
	}
}

func TestRunAttributeUpdate(t *testing.T) {
	yes := true
	tests := []struct {
		name     string
		key      string
		required *bool
		wantID   string
		wantOut  string
		wantErr  string
	}{
		{name: "by key", key: "team", wantID: "id-team", wantOut: "✅ Custom attribute `team` now allows: ops\n"},
		{name: "key is case-insensitive", key: "TEAM", required: &yes, wantID: "id-team", wantOut: "✅ Custom attribute `team` now allows: ops (required: true)\n"},
		{name: "unknown key", key: "cost", wantErr: `no custom attribute with key "cost"; see mass organization attribute list`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &fakeAPI{attrs: existing}
			var out bytes.Buffer
			err := organization.RunAttributeUpdate(t.Context(), api, tt.key, []string{"ops"}, tt.required, &out)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("got error %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if api.gotUpdateID != tt.wantID {
				t.Errorf("updated %q, want %q", api.gotUpdateID, tt.wantID)
			}
			if api.gotUpdate.Required != tt.required || !reflect.DeepEqual(api.gotUpdate.Values, []string{"ops"}) {
				t.Errorf("update input = %+v", *api.gotUpdate)
			}
			if out.String() != tt.wantOut {
				t.Errorf("output = %q, want %q", out.String(), tt.wantOut)
			}
		})
	}
}

func TestRunAttributeDelete(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		force   bool
		input   string
		wantID  string
		wantOut string
		wantErr string
	}{
		{name: "confirmed", key: "owner", input: "owner\n", wantID: "id-owner", wantOut: "Custom attribute `owner` deleted"},
		{name: "forced", key: "owner", force: true, wantID: "id-owner", wantOut: "deleted"},
		{name: "wrong answer", key: "owner", input: "yes\n", wantOut: "Deletion cancelled."},
		{name: "no input", key: "owner", wantErr: "no confirmation given; set --force to delete without one"},
		{name: "unknown key", key: "cost", force: true, wantErr: `no custom attribute with key "cost"; see mass organization attribute list`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &fakeAPI{attrs: existing}
			var out bytes.Buffer
			err := organization.RunAttributeDelete(t.Context(), api, tt.key, tt.force, strings.NewReader(tt.input), &out)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("got error %v, want %q", err, tt.wantErr)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if api.gotDeleteID != tt.wantID {
				t.Errorf("deleted %q, want %q", api.gotDeleteID, tt.wantID)
			}
			if !strings.Contains(out.String(), tt.wantOut) {
				t.Errorf("output %q does not contain %q", out.String(), tt.wantOut)
			}
		})
	}
}
