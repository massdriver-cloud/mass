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
	provisioner, err := templates.Provisioner(data.TemplateName)
	if err != nil {
		return fmt.Errorf("failed to read template %s: %w", data.TemplateName, err)
	}
	data.ParamsSchema, err = params.GetFromPath(provisioner, data.ExistingParamsPath)
	if errors.Is(err, params.ErrNoImporter) {
		fmt.Println(prettylogs.Orange(fmt.Sprintf("Warning: mass can't read params from code for provisioner %q, so the import was skipped and the template's params are kept. Edit params in massdriver.yaml to match your code.", provisioner)))
		return nil
	}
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
	// ui:order falls back to "*" because the template's order names its own
	// example fields.
	var imported struct {
		Params yaml3.Node `yaml:"params"`
	}
	if err := yaml3.Unmarshal([]byte(paramsYAML), &imported); err != nil {
		return err
	}
	raw, err := os.ReadFile(mdYAMLPath)
	if err != nil {
		return err
	}
	var doc yaml3.Node
	if err := yaml3.Unmarshal(raw, &doc); err != nil {
		return err
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml3.MappingNode {
		return errors.New("massdriver.yaml is not a mapping")
	}
	root := doc.Content[0]
	setKey(root, "params", &imported.Params)
	if ui := mappingValue(root, "ui"); ui != nil && ui.Kind == yaml3.MappingNode {
		setKey(ui, "ui:order", &yaml3.Node{Kind: yaml3.SequenceNode, Content: []*yaml3.Node{
			{Kind: yaml3.ScalarNode, Value: "*", Style: yaml3.DoubleQuotedStyle},
		}})
	}
	var buf strings.Builder
	enc := yaml3.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return err
	}
	return os.WriteFile(mdYAMLPath, []byte(buf.String()), 0600)
}

func mappingValue(m *yaml3.Node, key string) *yaml3.Node {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

func setKey(m *yaml3.Node, key string, value *yaml3.Node) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			m.Content[i+1] = value
			return
		}
	}
	m.Content = append(m.Content, &yaml3.Node{Kind: yaml3.ScalarNode, Value: key}, value)
}
