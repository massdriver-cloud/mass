package bundle

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/massdriver-cloud/mass/internal/bundle"
	"github.com/massdriver-cloud/mass/internal/provisioners"
	"github.com/massdriver-cloud/mass/internal/templates"
)

// RunNew creates a new bundle from the given template data.
func RunNew(data *templates.TemplateData) error {
	if data.Runtime != "" && data.TemplateName != "" {
		return errors.New("an application on a runtime cannot also use a template")
	}
	if data.TemplateName == "" {
		return generateBasicBundle(data)
	}

	if err := templates.Render(data); err != nil {
		return fmt.Errorf("failed to render template: %w", err)
	}

	// if we imported params from existing IaC, pass that to the provisioner in case more initialization should be done
	if data.ExistingParamsPath != "" {
		b, err := bundle.Unmarshal(data.OutputDir)
		if err != nil {
			return fmt.Errorf("failed to unmarshal bundle: %w", err)
		}

		for _, step := range b.Steps {
			prov := provisioners.NewProvisioner(step.Provisioner)
			if err := prov.InitializeStep(filepath.Join(data.OutputDir, step.Path), data.ExistingParamsPath); err != nil {
				return fmt.Errorf("failed to initialize step %q: %w", step.Path, err)
			}
		}
	}

	return nil
}

func generateBasicBundle(data *templates.TemplateData) error {
	if err := os.MkdirAll(data.OutputDir, 0750); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	content := generateMassdriverYAML(data)
	if data.Runtime != "" {
		content = generateApplicationYAML(data)
	}

	outputPath := filepath.Join(data.OutputDir, "massdriver.yaml")
	if err := os.WriteFile(outputPath, []byte(content), 0600); err != nil {
		return fmt.Errorf("failed to write massdriver.yaml: %w", err)
	}

	return nil
}

func generateApplicationYAML(data *templates.TemplateData) string {
	return fmt.Sprintf(`# Massdriver Application Specification
# https://docs.massdriver.cloud/bundle-development/runtimes-and-applications

schema: draft-07
name: %q
description: %q
version: "0.1.0"

app:
  runtime: %q

`, data.Name, data.Description, data.Runtime) + dependenciesYAML(data.Connections)
}

func dependenciesYAML(connections []templates.Connection) string {
	if len(connections) == 0 {
		return "dependencies: {}\n"
	}
	var sb strings.Builder
	sb.WriteString("dependencies:\n")
	for _, dep := range connections {
		fmt.Fprintf(&sb, "  %s:\n    resource_type: %s\n    required: true\n", dep.Name, dep.ResourceType)
	}
	return sb.String()
}

func generateMassdriverYAML(data *templates.TemplateData) string {
	yaml := fmt.Sprintf(`# Massdriver Bundle Specification
# https://docs.massdriver.cloud/guides/bundle-yaml-spec

schema: draft-07
name: %q
description: %q
source_url: ""

# steps:
#   - path: src
#     provisioner: opentofu
# See provisioners: https://docs.massdriver.cloud/provisioners/overview

params:
  required: []
  properties: {}

`, data.Name, data.Description)

	yaml += dependenciesYAML(data.Connections)

	yaml += `
resources: {}

ui:
  ui:order:
    - "*"
`

	return yaml
}
