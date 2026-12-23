package bundle

import (
	"context"
	"errors"
	"fmt"

	"github.com/massdriver-cloud/mass/internal/oci"
	"github.com/massdriver-cloud/mass/internal/prettylogs"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/gql"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/bundles"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"oras.land/oras-go/v2/content/file"
)

// RunPull pulls a bundle from the Massdriver registry into the specified directory.
func RunPull(ctx context.Context, mdClient *massdriver.Client, bundleName string, version string, directory string) error {
	cfg := mdClient.Config()
	fmt.Printf("Pulling bundle %s:%s from organization %s to directory %s\n",
		prettylogs.Underline(bundleName),
		prettylogs.Underline(version),
		prettylogs.Underline(cfg.OrganizationID),
		prettylogs.Underline(directory),
	)

	tag, tagErr := resolveTag(ctx, mdClient.Bundles, bundleName, version)
	if tagErr != nil {
		return tagErr
	}

	descriptor, pullErr := pullToDirectory(ctx, mdClient, bundleName, tag, directory)
	if pullErr != nil {
		return fmt.Errorf("failed to pull bundle: %w", pullErr)
	}

	fmt.Printf("Bundle %s:%s pulled successfully (Digest: %s)\n",
		prettylogs.Underline(bundleName),
		prettylogs.Underline(tag),
		prettylogs.Underline(descriptor.Digest.String()),
	)

	return nil
}

func pullToDirectory(ctx context.Context, mdClient *massdriver.Client, bundleName, tag, directory string) (ocispec.Descriptor, error) {
	repo, repoErr := mdClient.OciRepos.Target(bundleName)
	if repoErr != nil {
		return ocispec.Descriptor{}, repoErr
	}

	store, fileErr := file.New(directory)
	if fileErr != nil {
		return ocispec.Descriptor{}, fmt.Errorf("failed to create file store: %w", fileErr)
	}
	defer store.Close()

	puller := &oci.Puller{
		Target: store,
		Repo:   repo,
	}

	descriptor, pullErr := puller.Pull(ctx, tag)
	if pullErr != nil {
		return ocispec.Descriptor{}, accessHint(pullErr, bundleName)
	}
	return descriptor, nil
}

type bundleGetter interface {
	Get(ctx context.Context, id string) (*bundles.Bundle, error)
}

// resolveTag asks the server for `name@version`, which resolves an exact
// version or any release channel in one request.
func resolveTag(ctx context.Context, getter bundleGetter, bundleName string, version string) (string, error) {
	b, err := getter.Get(ctx, bundleName+"@"+version)
	if errors.Is(err, gql.ErrNotFound) {
		return "", fmt.Errorf("version or release channel '%s' not found in OCI repo '%s'", version, bundleName)
	}
	if err != nil {
		return "", fmt.Errorf("failed to resolve bundle %s@%s: %w", bundleName, version, err)
	}
	return b.Version, nil
}
