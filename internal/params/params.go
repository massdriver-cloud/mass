package params

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/massdriver-cloud/airlock/pkg/bicep"
	"github.com/massdriver-cloud/airlock/pkg/helm"
	"github.com/massdriver-cloud/airlock/pkg/opentofu"
	"github.com/massdriver-cloud/airlock/pkg/result"
	"github.com/massdriver-cloud/mass/internal/provisioners"
	"sigs.k8s.io/yaml"
)

// ErrNoImporter means there is no params importer for a step's provisioner,
// such as a custom provisioner.
var ErrNoImporter = errors.New("no params importer for this provisioner")

// FirstImportable returns the first of the step provisioners that
// [GetFromPath] can import params for, or "" when there is none.
func FirstImportable(stepProvisioners []string) string {
	for _, p := range stepProvisioners {
		if _, noop := provisioners.NewProvisioner(p).(*provisioners.NoopProvisioner); !noop {
			return p
		}
	}
	return ""
}

// GetFromPath imports a params schema from the IaC at paramsPath, using the
// importer for whichever provisioner [provisioners.NewProvisioner] picks for
// the step's provisioner name. It returns [ErrNoImporter] when that is none,
// such as for a custom provisioner.
func GetFromPath(provisioner, paramsPath string) (string, error) {
	if paramsPath == "" {
		return "", nil
	}

	var importSchema func() result.SchemaResult
	switch provisioners.NewProvisioner(provisioner).(type) {
	case *provisioners.OpentofuProvisioner:
		importSchema = func() result.SchemaResult { return opentofu.TofuToSchema(paramsPath) }
	case *provisioners.HelmProvisioner:
		importSchema = func() result.SchemaResult { return helm.HelmToSchema(filepath.Join(paramsPath, "values.yaml")) }
	case *provisioners.BicepProvisioner:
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
