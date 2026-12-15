package app_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/massdriver-cloud/mass/internal/commands/app"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

func link(from, fromField, to, toField string) types.Link {
	return types.Link{
		FromComponent: &types.Component{ID: from}, FromField: fromField,
		ToComponent: &types.Component{ID: to}, ToField: toField,
	}
}

func TestDependents(t *testing.T) {
	links := []types.Link{
		link("billing-database", "authentication", "billing-api", "database"),
		link("billing-api", "endpoint", "billing-worker", "api"),
		link("billing-api", "endpoint", "billing-frontend", "backend"),
		{ID: "dangling"},
	}
	got, err := app.Dependents(links, "billing-api", "dev")
	if err != nil {
		t.Fatal(err)
	}
	want := []app.Dependent{
		{Instance: "billing-dev-frontend", Field: "backend", FromField: "endpoint"},
		{Instance: "billing-dev-worker", Field: "api", FromField: "endpoint"},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestGetStatus(t *testing.T) {
	api := &fakeAPI{
		instances: map[string]*types.Instance{"billing-dev-api": {
			ID: "billing-dev-api",
			Dependencies: []types.InstanceDependency{{
				Field:  "database",
				Source: "CONNECTION",
				Resource: types.Resource{
					Name:     "billing-dev-database-authentication",
					Instance: &types.Instance{ID: "billing-dev-database"},
				},
			}},
		}},
		project: &types.Project{Links: []types.Link{link("billing-api", "endpoint", "billing-worker", "api")}},
	}

	s, err := app.GetStatus(t.Context(), api, "billing-api", "dev")
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	if err = app.WriteDependencies(&buf, s); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"billing-dev-database", "CONNECTION", "billing-dev-worker", "endpoint"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("output missing %q:\n%s", want, buf.String())
		}
	}
}
