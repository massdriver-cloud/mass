package bundle

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/massdriver-cloud/mass/internal/bundle"
	"github.com/massdriver-cloud/mass/internal/params"
	"github.com/massdriver-cloud/mass/internal/prettylogs"
	"github.com/massdriver-cloud/mass/internal/provisioners"
	"github.com/massdriver-cloud/mass/internal/templates"
	yaml3 "gopkg.in/yaml.v3"
)

// RunNew creates a new bundle from the given template data.
func RunNew(data *templates.TemplateData) error {
	if data.Runtime != "" && data.TemplateName != "" {
		return errors.New("an application on a runtime cannot also use a template")
	}
	if data.TemplateName == "" {
		return generateBasicBundle(data)
	}

	if data.ExistingParamsPath != "" {
		if err := importParams(data); err != nil {
			return err
		}
	}
	if err := templates.Render(data); err != nil {
		return fmt.Errorf("failed to render template: %w", err)
	}
	if data.ExistingParamsPath == "" {
		return nil
	}
	return initializeSteps(data)
}

func importParams(data *templates.TemplateData) error {
	stepProvisioners, err := templates.StepProvisioners(data)
	if err != nil {
		return fmt.Errorf("failed to read template %s: %w", data.TemplateName, err)
	}
	provisioner := params.FirstImportable(stepProvisioners)
	if provisioner == "" {
		fmt.Println(prettylogs.Orange(fmt.Sprintf("Warning: mass can't read params from code for the template's provisioners (%s), so the import was skipped and the template's params are kept. Edit params in massdriver.yaml to match your code.", strings.Join(stepProvisioners, ", "))))
		return nil
	}
	data.ParamsSchema, err = params.GetFromPath(provisioner, data.ExistingParamsPath)
	return err
}

func initializeSteps(data *templates.TemplateData) error {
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
	if data.ParamsSchema == "" {
		return nil
	}
	if err := replaceParams(filepath.Join(data.OutputDir, "massdriver.yaml"), data.ParamsSchema); err != nil {
		return fmt.Errorf("failed to write imported params: %w", err)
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
# https://docs.massdriver.cloud/bundle-development/bundle-yaml-spec

name: %q
description: %q
source_url: ""

# steps:
#   - path: src
#     provisioner: opentofu
# See provisioners: https://docs.massdriver.cloud/bundle-development/provisioners/overview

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

func replaceParams(mdYAMLPath, paramsYAML string) error {
	// Templates may ship example params instead of a {{ paramsSchema }} slot,
	// so the imported schema replaces whatever the template rendered, and
	// ui:order drops the example fields it names that the import doesn't have.
	var imported struct {
		Params yaml3.Node `yaml:"params"`
	}
	if err := yaml3.Unmarshal([]byte(paramsYAML), &imported); err != nil {
		return err
	}
	md, err := readMassdriverYAML(mdYAMLPath)
	if err != nil {
		return err
	}
	if key, params := mappingPair(md.root, "params"); key != nil {
		err = md.set(key, params, &imported.Params)
	} else {
		err = md.add("params", &imported.Params)
	}
	if err != nil {
		return err
	}
	if _, ui := mappingPair(md.root, "ui"); ui != nil && ui.Kind == yaml3.MappingNode {
		if key, order := mappingPair(ui, "ui:order"); key != nil && order.Kind == yaml3.SequenceNode {
			_, props := mappingPair(&imported.Params, "properties")
			kept := keepOrdered(order, props)
			if err := md.set(key, order, kept); err != nil {
				return err
			}
		}
	}
	// #nosec G703 -- mdYAMLPath is the massdriver.yaml this command just rendered into the user-chosen output directory
	return md.write(0600)
}

func keepOrdered(order, props *yaml3.Node) *yaml3.Node {
	kept := &yaml3.Node{Kind: yaml3.SequenceNode, Style: order.Style}
	hasStar := false
	for _, n := range order.Content {
		if n.Value == "*" {
			hasStar = true
		}
		if n.Value == "*" {
			kept.Content = append(kept.Content, n)
			continue
		}
		if props != nil {
			if k, _ := mappingPair(props, n.Value); k != nil {
				kept.Content = append(kept.Content, n)
			}
		}
	}
	if !hasStar {
		kept.Content = append(kept.Content, &yaml3.Node{Kind: yaml3.ScalarNode, Value: "*", Style: yaml3.DoubleQuotedStyle})
	}
	return kept
}
