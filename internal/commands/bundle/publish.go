package bundle

import (
	"context"
	"fmt"
	"time"

	"github.com/massdriver-cloud/mass/internal/bundle"
	"github.com/massdriver-cloud/mass/internal/commands/repository"
	"github.com/massdriver-cloud/mass/internal/oci"
	"github.com/massdriver-cloud/mass/internal/prettylogs"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/ocirepos"

	"oras.land/oras-go/v2/content/memory"
)

// RunPublish packages and publishes a bundle to the Massdriver registry.
func RunPublish(ctx context.Context, b *bundle.Bundle, mdClient *massdriver.Client, buildFromDir string, developmentRelease bool) error {
	version, err := getVersion(ctx, mdClient, b, developmentRelease)
	if err != nil {
		return err
	}

	cfg := mdClient.Config()
	var printBundleName = prettylogs.Underline(b.Name)
	var printOrganizationID = prettylogs.Underline(cfg.OrganizationID)
	fmt.Printf("Publishing %s:%s to organization %s...\n", printBundleName, version, printOrganizationID)

	repo, repoErr := mdClient.OciRepos.Target(b.Name)
	if repoErr != nil {
		return fmt.Errorf("getting repository: %w", repoErr)
	}
	store := memory.New()
	publisher := &oci.Publisher{
		Store: store,
		Repo:  repo,
	}

	fmt.Printf("Packaging bundle %s...\n", printBundleName)

	keep, keepErr := bundle.PackageKeep(buildFromDir)
	if keepErr != nil {
		return fmt.Errorf("packaging bundle: %w", keepErr)
	}

	manifestDescriptor, packageErr := publisher.Package(ctx, buildFromDir, version, bundle.ArtifactType, keep)
	if packageErr != nil {
		return fmt.Errorf("packaging bundle: %w", packageErr)
	}

	fmt.Printf("Package %s created with digest: %s\n", printBundleName, manifestDescriptor.Digest)
	fmt.Printf("Pushing %s to package manager...\n", printBundleName)

	publishErr := publisher.Publish(ctx, version)
	if publishErr != nil {
		return fmt.Errorf("publishing bundle: %w", publishErr)
	}

	fmt.Printf("Bundle %s:%s successfully published to organization %s!\n", printBundleName, version, printOrganizationID)

	// Output repo instances URL
	instancesURL := mdClient.URLs.Helper(ctx).RepoInstancesURL(b.Name, version)
	fmt.Printf("🔗 %s\n", instancesURL)

	return nil
}

func getVersion(ctx context.Context, mdClient *massdriver.Client, b *bundle.Bundle, developmentRelease bool) (string, error) {
	getBundle := func(ctx context.Context, id string) error {
		_, err := mdClient.Bundles.Get(ctx, id)
		return err
	}
	if b.Version == "0.0.0" {
		// The unversioned tag is republishable; only the repository must exist.
		_, err := mdClient.OciRepos.Get(ctx, b.Name, ocirepos.GetInput{TagsPageSize: 1, ChannelsPageSize: 1})
		if err != nil {
			return "", repository.NotFoundHint(err, "bundle", b.Name)
		}
		return resolveVersion(b, false, developmentRelease)
	}
	exists, err := repository.VersionExists(ctx, mdClient.OciRepos, getBundle, "bundle", b.Name, b.Version)
	if err != nil {
		return "", err
	}
	return resolveVersion(b, exists, developmentRelease)
}

// resolveVersion returns the tag to publish under, refusing to overwrite an
// existing non-development tag.
func resolveVersion(b *bundle.Bundle, exists, developmentRelease bool) (string, error) {
	if b.Version != "0.0.0" && exists {
		if !developmentRelease {
			return "", fmt.Errorf("version %s already exists for bundle %s", b.Version, b.Name)
		}
		return "", fmt.Errorf("version %s already exists for bundle %s - cannot publish a development release for an existing version", b.Version, b.Name)
	}

	version := b.Version
	if developmentRelease {
		timestamp := time.Now().UTC().Format("20060102T150405Z")
		version = fmt.Sprintf("%s-dev.%s", b.Version, timestamp)
	}
	return version, nil
}
