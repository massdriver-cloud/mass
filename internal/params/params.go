package params

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/massdriver-cloud/airlock/pkg/bicep"
	"github.com/massdriver-cloud/airlock/pkg/helm"
	"github.com/massdriver-cloud/airlock/pkg/opentofu"
	"github.com/massdriver-cloud/airlock/pkg/result"
	"sigs.k8s.io/yaml"
)

// GetFromPath imports a params schema from the IaC at paramsPath, read with
// the given step provisioner: opentofu, terraform, helm or bicep.
func GetFromPath(provisioner, paramsPath string) (string, error) {
	if paramsPath == "" {
		return "", nil
	}

	fmt.Printf("Importing params from %s...\n", paramsPath)
	var importResult result.SchemaResult
	switch provisioner {
	case "opentofu", "terraform":
		importResult = opentofu.TofuToSchema(paramsPath)
	case "helm":
		importResult = helm.HelmToSchema(filepath.Join(paramsPath, "values.yaml"))
	case "bicep":
		importResult = bicep.BicepToSchema(paramsPath)
	default:
		return "", fmt.Errorf("cannot import params for provisioner %q; only opentofu, terraform, helm and bicep are supported", provisioner)
	}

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
