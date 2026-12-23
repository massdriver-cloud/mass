package bundle //nolint:testpackage // needs access to unexported resolveTag

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/gql"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/bundles"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/ocirepos"
)

type fakeBundleGetter struct {
	gotID   string
	version string
	err     error
}

func (f *fakeBundleGetter) Get(_ context.Context, id string) (*bundles.Bundle, error) {
	f.gotID = id
	if f.err != nil {
		return nil, f.err
	}
	return &bundles.Bundle{Version: f.version}, nil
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
		getter  *fakeBundleGetter
		repoErr error
		wantID  string
		want    string
		wantErr string
	}{
		{
			name:    "exact version outside the first page of tags",
			version: "0.1.3",
			getter:  &fakeBundleGetter{version: "0.1.3"},
			wantID:  "aws-rds@0.1.3",
			want:    "0.1.3",
		},
		{
			name:    "release channel resolves to its version",
			version: "~0.1+dev",
			getter:  &fakeBundleGetter{version: "0.1.4-dev.20261221T143744Z"},
			wantID:  "aws-rds@~0.1+dev",
			want:    "0.1.4-dev.20261221T143744Z",
		},
		{
			name:    "unknown version",
			version: "9.9.9",
			getter:  &fakeBundleGetter{err: gql.ErrNotFound},
			wantID:  "aws-rds@9.9.9",
			wantErr: "version or release channel '9.9.9' not found in OCI repo 'aws-rds'",
		},
		{
			name:    "repository missing",
			version: "0.1.3",
			getter:  &fakeBundleGetter{err: gql.ErrNotFound},
			repoErr: gql.ErrNotFound,
			wantID:  "aws-rds@0.1.3",
			wantErr: "Create it with: mass bundle create aws-rds",
		},
		{
			name:    "other errors are wrapped",
			version: "0.1.3",
			getter:  &fakeBundleGetter{err: errors.New("boom")},
			wantID:  "aws-rds@0.1.3",
			wantErr: "failed to resolve bundle aws-rds@0.1.3: boom",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveTag(t.Context(), tt.getter, fakeRepos{err: tt.repoErr}, "aws-rds", tt.version)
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
