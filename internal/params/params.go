package params

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/massdriver-cloud/airlock/pkg/bicep"
	"github.com/massdriver-cloud/airlock/pkg/helm"
	"github.com/massdriver-cloud/airlock/pkg/opentofu"
	"github.com/massdriver-cloud/airlock/pkg/result"
	"sigs.k8s.io/yaml"
)

// ErrNoImporter means there is no params importer for a step's provisioner,
// such as a custom provisioner.
var ErrNoImporter = errors.New("no params importer for this provisioner")

// GetFromPath imports a params schema from the IaC at paramsPath, read with
// the importer for the given step provisioner. Provisioners are matched the
// way provisioners.NewProvisioner matches them, so a custom provisioner whose
// name contains opentofu, terraform, helm or bicep uses that importer; any
// other returns [ErrNoImporter].
func GetFromPath(provisioner, paramsPath string) (string, error) {
	if paramsPath == "" {
		return "", nil
	}

	var importSchema func() result.SchemaResult
	switch {
	case strings.Contains(provisioner, "opentofu") || strings.Contains(provisioner, "terraform"):
		importSchema = func() result.SchemaResult { return opentofu.TofuToSchema(paramsPath) }
	case strings.Contains(provisioner, "helm"):
		importSchema = func() result.SchemaResult { return helm.HelmToSchema(filepath.Join(paramsPath, "values.yaml")) }
	case strings.Contains(provisioner, "bicep"):
		importSchema = func() result.SchemaResult { return bicep.BicepToSchema(paramsPath) }
	default:
		return "", ErrNoImporter
	}

	fmt.Printf("Importing params from %s...\n", paramsPath)
	importResult := importSchema()

	fmt.Print(importResult.PrettyDiags())

	if importResult.Schema == nil {
		fmt.Println("Params schema unable to be imported.")
		return "", errors.New("failed to import params schema")
	}

	props := map[string]any{
		"params": importResult.Schema,
	}
	content, err := yaml.Marshal(props)
	if err != nil {
		return "", err
	}
	fmt.Println("Params schema imported successfully.")

	return string(content), nil
}
