package provisioners

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/massdriver-cloud/airlock/pkg/helm"
)

// HelmProvisioner implements Provisioner for Helm charts.
type HelmProvisioner struct{}

// ExportMassdriverInputs is a no-op for Helm since variables need not be declared before use.
func (p *HelmProvisioner) ExportMassdriverInputs(_ string, _ map[string]any) error {
	// Nothing to do here. Helm doesn't require variables to be declared before use, nor does it require types to be specified
	return nil
}

// ReadProvisionerInputs reads the Helm values.yaml and returns its schema as a map.
func (p *HelmProvisioner) ReadProvisionerInputs(stepPath string) (map[string]any, error) {
	helmParamsImport := helm.HelmToSchema(filepath.Join(stepPath, "values.yaml"))

	schemaBytes, marshallErr := json.Marshal(helmParamsImport.Schema)
	if marshallErr != nil {
		return nil, marshallErr
	}

	variables := map[string]any{}
	unmarshalErr := json.Unmarshal(schemaBytes, &variables)
	if unmarshalErr != nil {
		return nil, unmarshalErr
	}

	return variables, nil
}

// InitializeStep copies the Helm chart directory into the step directory,
// overwriting a template's placeholder files such as values.yaml.
func (p *HelmProvisioner) InitializeStep(stepPath string, sourcePath string) error {
	pathInfo, statErr := os.Stat(sourcePath)
	if statErr != nil {
		return statErr
	}
	if !pathInfo.IsDir() {
		return errors.New("path is not a directory containing a helm chart")
	}

	if _, chartErr := os.Stat(filepath.Join(sourcePath, "Chart.yaml")); errors.Is(chartErr, os.ErrNotExist) {
		return errors.New("path does not contain 'Chart.yaml' file, and therefore isn't a valid Helm chart")
	}
	if _, valuesErr := os.Stat(filepath.Join(sourcePath, "values.yaml")); errors.Is(valuesErr, os.ErrNotExist) {
		return errors.New("path does not contain 'values.yaml' file, and therefore isn't a valid Helm chart")
	}

	return copyDir(sourcePath, stepPath, nil)
}
