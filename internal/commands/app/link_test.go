package app_test

import (
	"io"
	"testing"

	"github.com/massdriver-cloud/mass/internal/commands/app"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/components"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

func linkFixture() *fakeAPI {
	postgres := &types.ResourceType{ID: "postgresql"}
	return &fakeAPI{
		components: map[string]*types.Component{
			"billing-api":      {ID: "billing-api", OciRepo: &types.OciRepo{Name: "billing-api"}},
			"billing-database": {ID: "billing-database", OciRepo: &types.OciRepo{Name: "aws-rds-postgres"}},
			"billing-replicas": {ID: "billing-replicas", OciRepo: &types.OciRepo{Name: "aws-rds-replicas"}},
		},
		bundles: map[string]*types.Bundle{
			"billing-api": {Dependencies: []types.BundleDependency{
				{Name: "database", ResourceType: postgres},
				{Name: "queue", ResourceType: &types.ResourceType{ID: "sqs"}},
			}},
			"aws-rds-postgres": {Resources: []types.BundleResource{
				{Name: "network", ResourceType: &types.ResourceType{ID: "vpc"}},
				{Name: "authentication", ResourceType: postgres},
			}},
			"aws-rds-replicas": {Resources: []types.BundleResource{
				{Name: "primary", ResourceType: postgres},
				{Name: "reader", ResourceType: postgres},
			}},
		},
	}
}

func TestRunLink(t *testing.T) {
	tests := []struct {
		name      string
		field     string
		opts      app.LinkOptions
		wantAdded []components.AddInput
		wantLink  components.AddLinkInput
		wantErr   bool
	}{
		{
			name:  "existing component, output matched by type",
			field: "database",
			opts:  app.LinkOptions{Source: "billing-database"},
			wantLink: components.AddLinkInput{
				FromComponentID: "billing-database", FromField: "authentication", FromVersion: "latest",
				ToComponentID: "billing-api", ToField: "database", ToVersion: "latest",
			},
		},
		{
			name:      "new component from a bundle",
			field:     "database",
			opts:      app.LinkOptions{Bundle: "aws-rds-postgres"},
			wantAdded: []components.AddInput{{OciRepoName: "aws-rds-postgres", ID: "database", Name: "database"}},
			wantLink: components.AddLinkInput{
				FromComponentID: "billing-database", FromField: "authentication", FromVersion: "latest",
				ToComponentID: "billing-api", ToField: "database", ToVersion: "latest",
			},
		},
		{
			name:      "new component with its own ID",
			field:     "database",
			opts:      app.LinkOptions{Bundle: "aws-rds-postgres", ID: "db"},
			wantAdded: []components.AddInput{{OciRepoName: "aws-rds-postgres", ID: "db", Name: "db"}},
			wantLink: components.AddLinkInput{
				FromComponentID: "billing-db", FromField: "authentication", FromVersion: "latest",
				ToComponentID: "billing-api", ToField: "database", ToVersion: "latest",
			},
		},
		{
			name:    "several outputs of the type",
			field:   "database",
			opts:    app.LinkOptions{Source: "billing-replicas"},
			wantErr: true,
		},
		{
			name:  "several outputs, one chosen",
			field: "database",
			opts:  app.LinkOptions{Source: "billing-replicas", FromField: "reader"},
			wantLink: components.AddLinkInput{
				FromComponentID: "billing-replicas", FromField: "reader", FromVersion: "latest",
				ToComponentID: "billing-api", ToField: "database", ToVersion: "latest",
			},
		},
		{name: "no output of the type", field: "queue", opts: app.LinkOptions{Source: "billing-database"}, wantErr: true},
		{name: "unknown dependency", field: "cache", opts: app.LinkOptions{Source: "billing-database"}, wantErr: true},
		{name: "unknown output", field: "database", opts: app.LinkOptions{Source: "billing-database", FromField: "nope"}, wantErr: true},
		{name: "source and bundle", field: "database", opts: app.LinkOptions{Source: "billing-database", Bundle: "aws-rds-postgres"}, wantErr: true},
		{name: "neither source nor bundle", field: "database", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			api := linkFixture()
			_, err := app.RunLink(t.Context(), api, "billing-api", tc.field, tc.opts, io.Discard)
			if (err != nil) != tc.wantErr {
				t.Fatalf("got error %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr {
				if len(api.links) != 0 {
					t.Errorf("expected no link, got %v", api.links)
				}
				return
			}
			if len(api.added) != len(tc.wantAdded) || (len(tc.wantAdded) > 0 && api.added[0].ID != tc.wantAdded[0].ID) {
				t.Errorf("got added %v, want %v", api.added, tc.wantAdded)
			}
			if len(api.links) != 1 || api.links[0] != tc.wantLink {
				t.Errorf("got links %v, want %v", api.links, tc.wantLink)
			}
		})
	}
}
