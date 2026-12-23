package repository_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/massdriver-cloud/mass/internal/commands/repository"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/gql"
)

func TestVersionExists(t *testing.T) {
	tests := []struct {
		name       string
		repoErr    error
		versionErr error
		want       bool
		wantErr    string
	}{
		{name: "published", want: true},
		{name: "not published", versionErr: gql.ErrNotFound, want: false},
		{name: "repository missing", repoErr: gql.ErrNotFound, wantErr: "Create it with: mass bundle create aws-rds"},
		{name: "lookup fails", versionErr: errors.New("boom"), wantErr: "boom"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotID string
			getVersion := func(_ context.Context, id string) error {
				gotID = id
				return tt.versionErr
			}
			got, err := repository.VersionExists(t.Context(), &fakeRepos{err: tt.repoErr}, getVersion, "bundle", "aws-rds", "1.2.3")
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("VersionExists: %v", err)
			}
			if got != tt.want {
				t.Errorf("exists = %v, want %v", got, tt.want)
			}
			if gotID != "aws-rds@1.2.3" {
				t.Errorf("looked up %q, want aws-rds@1.2.3", gotID)
			}
		})
	}
}
