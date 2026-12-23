package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/gql"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/ocirepos"
)

// RepoGetter reads one repository, with a page of its tags and channels.
type RepoGetter interface {
	Get(ctx context.Context, id string, input ocirepos.GetInput) (*ocirepos.OciRepo, error)
}

// VersionExists reports whether name@version is published. It first checks
// the repository exists, so a missing one gets [NotFoundHint]'s create hint,
// then asks for the exact version: getVersion is a bundles or resourcetypes
// Get, which the server answers in one request however many tags exist.
func VersionExists(ctx context.Context, repos RepoGetter, getVersion func(ctx context.Context, id string) error, artifactType, name, version string) (bool, error) {
	if _, err := repos.Get(ctx, name, ocirepos.GetInput{TagsPageSize: 1, ChannelsPageSize: 1}); err != nil {
		return false, NotFoundHint(err, artifactType, name)
	}
	err := getVersion(ctx, name+"@"+version)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, gql.ErrNotFound):
		return false, nil
	default:
		return false, fmt.Errorf("checking whether %s %s@%s is published: %w", artifactType, name, version, err)
	}
}
