package resourcetype //nolint:testpackage // needs access to unexported resolveTag

import (
	"context"
	"strings"
	"testing"

	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/gql"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/ocirepos"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/resourcetypes"
)

type fakeResourceTypeGetter struct {
	gotID   string
	version string
	err     error
}

func (f *fakeResourceTypeGetter) Get(_ context.Context, id string) (*resourcetypes.ResourceType, error) {
	f.gotID = id
	if f.err != nil {
		return nil, f.err
	}
	return &resourcetypes.ResourceType{Version: f.version}, nil
}

type fakeRepos struct{ err error }

func (f fakeRepos) Get(_ context.Context, id string, _ ocirepos.GetInput) (*ocirepos.OciRepo, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &ocirepos.OciRepo{ID: id}, nil
}

func TestResolveTag(t *testing.T) {
	tests := []struct {
		name    string
		version string
		getter  *fakeResourceTypeGetter
		repoErr error
		wantID  string
		want    string
		wantErr string
	}{
		{"no version asks for the bare name", "", &fakeResourceTypeGetter{version: "1.2.0"}, nil, "aws-iam-role", "1.2.0", ""},
		{"latest asks for the bare name", "latest", &fakeResourceTypeGetter{version: "1.2.0"}, nil, "aws-iam-role", "1.2.0", ""},
		{"exact version", "1.0.0", &fakeResourceTypeGetter{version: "1.0.0"}, nil, "aws-iam-role@1.0.0", "1.0.0", ""},
		{"channel", "~1.1", &fakeResourceTypeGetter{version: "1.1.7"}, nil, "aws-iam-role@~1.1", "1.1.7", ""},
		{"nothing published", "", &fakeResourceTypeGetter{err: gql.ErrNotFound}, nil, "aws-iam-role", "", "no published versions found for resource type 'aws-iam-role'"},
		{"repository missing", "1.0.0", &fakeResourceTypeGetter{err: gql.ErrNotFound}, gql.ErrNotFound, "aws-iam-role@1.0.0", "", "Create it with: mass resource-type create aws-iam-role"},
		{"unknown version", "9.9.9", &fakeResourceTypeGetter{err: gql.ErrNotFound}, nil, "aws-iam-role@9.9.9", "", "version or release channel '9.9.9' not found for resource type 'aws-iam-role'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveTag(t.Context(), tt.getter, fakeRepos{err: tt.repoErr}, "aws-iam-role", tt.version)
			if tt.getter.gotID != tt.wantID {
				t.Errorf("Get id = %q, want %q", tt.getter.gotID, tt.wantID)
			}
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("resolveTag: %v", err)
			}
			if got != tt.want {
				t.Errorf("tag = %q, want %q", got, tt.want)
			}
		})
	}
}
