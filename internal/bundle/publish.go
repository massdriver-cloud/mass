package bundle

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	ignore "github.com/sabhiram/go-gitignore"
)

// ArtifactType is the OCI artifact-type media type for bundles.
const ArtifactType = "application/vnd.massdriver.bundle.v1+json"

// The only top-level files published when the bundle has no .mdignore.
var topLevelAllowlist = []string{
	"/*",
	"!/massdriver.yaml",
	"!/icon.svg",
	"!/operator.md",
	"!/operator.mdx",
	"!/readme.md",
	"!/README.md",
	"!/CHANGELOG.md",
	"!/*/",
}

// Hidden files, state and tfvars often hold credentials, and a published
// version can be pulled by anyone with access to the repository.
var privateFiles = []string{
	"**/.*",
	"**/*.tfstate*",
	"**/*.tfvars*",
	"!**/*.terraform.lock.hcl",
	"!**/.checkov.yml",
	"!**/.checkov.yaml",
}

// PackageKeep reports which files to publish. An optional .mdignore replaces
// the top-level allowlist. Private files stay out unless a "!" pattern in
// .mdignore names them.
func PackageKeep(bundleDir string) (func(relPath string) bool, error) {
	patterns, err := ignorePatterns(filepath.Join(bundleDir, ".mdignore"))
	if err != nil {
		return nil, err
	}
	matcher := ignore.CompileIgnoreLines(patterns...)
	return func(relPath string) bool {
		return !matcher.MatchesPath(relPath)
	}, nil
}

func ignorePatterns(ignorePath string) ([]string, error) {
	content, err := os.ReadFile(ignorePath)
	if errors.Is(err, os.ErrNotExist) {
		return slices.Concat(topLevelAllowlist, privateFiles), nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading ignore file: %w", err)
	}
	// The last matching pattern wins, so the author's come after ours.
	return slices.Concat(privateFiles, strings.Split(string(content), "\n")), nil
}
