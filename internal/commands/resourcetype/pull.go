package resourcetype

import (
	"context"
	"errors"
	"fmt"

	"github.com/massdriver-cloud/mass/internal/oci"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/gql"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/resourcetypes"
	"oras.land/oras-go/v2/content/file"
)

// RunPull returns the resolved tag and the pulled manifest digest.
func RunPull(ctx context.Context, mdClient *massdriver.Client, name, version, directory string) (string, string, error) {
	repo, repoErr := mdClient.OciRepos.Target(name)
	if repoErr != nil {
		return "", "", repoErr
	}

	tag, tagErr := resolveTag(ctx, mdClient.ResourceTypes, name, version)
	if tagErr != nil {
		return "", "", tagErr
	}

	store, fileErr := file.New(directory)
	if fileErr != nil {
		return "", "", fmt.Errorf("failed to create file store: %w", fileErr)
	}
	defer store.Close()

	puller := &oci.Puller{
		Target: store,
		Repo:   repo,
	}

	descriptor, pullErr := puller.Pull(ctx, tag)
	if pullErr != nil {
		return "", "", fmt.Errorf("failed to pull resource type (legacy raw-schema resource types can't be pulled): %w", pullErr)
	}

	return tag, descriptor.Digest.String(), nil
}

type resourceTypeGetter interface {
	Get(ctx context.Context, id string) (*resourcetypes.ResourceType, error)
}

// resolveTag asks the server for `name@version`, which resolves an exact
// version or any release channel in one request. No version (or "latest")
// asks for the bare name, which resolves to the newest stable release, or the
// newest dev build when nothing stable is published.
func resolveTag(ctx context.Context, getter resourceTypeGetter, name, version string) (string, error) {
	id := name
	if version != "" && version != "latest" {
		id = name + "@" + version
	}
	rt, err := getter.Get(ctx, id)
	if errors.Is(err, gql.ErrNotFound) {
		if id == name {
			return "", fmt.Errorf("no published versions found for resource type '%s'", name)
		}
		return "", fmt.Errorf("version or release channel '%s' not found for resource type '%s'", version, name)
	}
	if err != nil {
		return "", fmt.Errorf("failed to resolve resource type %s: %w", id, err)
	}
	return rt.Version, nil
}
