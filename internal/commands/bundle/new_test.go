package bundle_test

import (
	"fmt"
	"os"
	"path"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/massdriver-cloud/mass/internal/bundle"
	cmdbundle "github.com/massdriver-cloud/mass/internal/commands/bundle"
	"github.com/massdriver-cloud/mass/internal/mockfilesystem"
	"github.com/massdriver-cloud/mass/internal/templates"
	"sigs.k8s.io/yaml"
)

func TestCopyFilesFromTemplateToCurrentDirectory(t *testing.T) {
	testDir := t.TempDir()
	rootTemplateDir := path.Join(testDir, "/home/md-cloud")

	err := mockfilesystem.SetupBundleTemplate(rootTemplateDir)
	checkErr(err, t)

	t.Setenv("MASSDRIVER_TEMPLATES_PATH", rootTemplateDir)
	data := mockTemplateData(testDir)

	err = cmdbundle.RunNew(data)
	checkErr(err, t)

	wantTopLevel := []string{"home", "massdriver.yaml", "src"}
	if errorString, assertion := mockfilesystem.AssertDirectoryContents(testDir, wantTopLevel); !assertion {
		t.Errorf("%s", errorString)
	}

	wantSecondLevel := []string{"main.tf"}
	if errorString, assertion := mockfilesystem.AssertDirectoryContents(path.Join(testDir, "src"), wantSecondLevel); !assertion {
		t.Errorf("%s", errorString)
	}
}

func TestCopyFilesFromTemplateToNonExistentDirectory(t *testing.T) {
	testDir := t.TempDir()
	rootTemplateDir := path.Join(testDir, "/home/md-cloud")
	writePath := path.Join(testDir, "./bundles/aws-sqs-queue")

	err := mockfilesystem.SetupBundleTemplate(rootTemplateDir)
	checkErr(err, t)

	t.Setenv("MASSDRIVER_TEMPLATES_PATH", rootTemplateDir)
	data := mockTemplateData(writePath)

	err = cmdbundle.RunNew(data)
	checkErr(err, t)

	wantTopLevel := []string{"massdriver.yaml", "src"}
	if errorString, assertion := mockfilesystem.AssertDirectoryContents(writePath, wantTopLevel); !assertion {
		t.Errorf("%s", errorString)
	}

	wantSecondLevel := []string{"main.tf"}
	if errorString, assertion := mockfilesystem.AssertDirectoryContents(path.Join(writePath, "src"), wantSecondLevel); !assertion {
		t.Errorf("%s", errorString)
	}
}

func TestTemplateRender(t *testing.T) {
	testDir := t.TempDir()
	rootTemplateDir := path.Join(testDir, "/home/md-cloud")

	err := mockfilesystem.SetupBundleTemplate(rootTemplateDir)
	checkErr(err, t)

	t.Setenv("MASSDRIVER_TEMPLATES_PATH", rootTemplateDir)
	data := mockTemplateData(testDir)

	err = templates.Render(data)
	checkErr(err, t)

	renderedTemplate, err := os.ReadFile(path.Join(testDir, "massdriver.yaml"))
	fmt.Println(string(renderedTemplate))
	checkErr(err, t)

	got := &bundle.Bundle{}
	err = yaml.Unmarshal(renderedTemplate, got)
	checkErr(err, t)

	wantConnections := map[string]any{
		"properties": map[string]any{
			"aws_authentication": map[string]any{"$ref": "massdriver/aws-iam-role"},
			"dynamo":             map[string]any{"$ref": "massdriver/aws-dynamodb-table"},
		},
		"required": []any{"aws_authentication", "dynamo"},
	}

	if got.Name != data.Name {
		t.Errorf("Expected rendered template's name field to be %s but got %s", data.Name, got.Name)
	}

	if !reflect.DeepEqual(got.Connections, wantConnections) {
		t.Errorf("Expected rendered template's connections field to be %v but got %v", wantConnections, got.Connections)
	}
}

func TestGenerateBasicBundleWithoutTemplate(t *testing.T) {
	testDir := t.TempDir()
	writePath := path.Join(testDir, "my-bundle")

	data := &templates.TemplateData{
		OutputDir:    writePath,
		Name:         "my-test-bundle",
		Description:  "A test bundle without a template",
		TemplateName: "", // No template
		Connections: []templates.Connection{
			{Name: "vpc", ResourceType: "massdriver/aws-vpc"},
			{Name: "database", ResourceType: "massdriver/aws-rds-postgres"},
		},
	}

	err := cmdbundle.RunNew(data)
	checkErr(err, t)

	// Verify massdriver.yaml was created
	content, err := os.ReadFile(path.Join(writePath, "massdriver.yaml"))
	checkErr(err, t)

	got := &bundle.Bundle{}
	err = yaml.Unmarshal(content, got)
	checkErr(err, t)

	if got.Name != "my-test-bundle" {
		t.Errorf("Expected name to be 'my-test-bundle' but got %q", got.Name)
	}

	if got.Description != "A test bundle without a template" {
		t.Errorf("Expected description to be 'A test bundle without a template' but got %q", got.Description)
	}

	required := true
	wantDependencies := map[string]bundle.Dependency{
		"vpc":      {ResourceType: "massdriver/aws-vpc", Required: &required},
		"database": {ResourceType: "massdriver/aws-rds-postgres", Required: &required},
	}

	if !reflect.DeepEqual(got.Dependencies, wantDependencies) {
		t.Errorf("Expected dependencies to be %v but got %v", wantDependencies, got.Dependencies)
	}
	if got.Connections != nil || got.Artifacts != nil {
		t.Errorf("Expected no legacy connections or artifacts but got %v and %v", got.Connections, got.Artifacts)
	}
}

func TestGenerateBasicBundleNoConnections(t *testing.T) {
	testDir := t.TempDir()
	writePath := path.Join(testDir, "simple-bundle")

	data := &templates.TemplateData{
		OutputDir:    writePath,
		Name:         "simple-bundle",
		Description:  "A simple bundle",
		TemplateName: "", // No template
		Connections:  []templates.Connection{},
	}

	err := cmdbundle.RunNew(data)
	checkErr(err, t)

	content, err := os.ReadFile(path.Join(writePath, "massdriver.yaml"))
	checkErr(err, t)

	got := &bundle.Bundle{}
	err = yaml.Unmarshal(content, got)
	checkErr(err, t)

	if got.Name != "simple-bundle" {
		t.Errorf("Expected name to be 'simple-bundle' but got %q", got.Name)
	}

	if !reflect.DeepEqual(got.Dependencies, map[string]bundle.Dependency{}) {
		t.Errorf("Expected empty dependencies but got %v", got.Dependencies)
	}
	if !reflect.DeepEqual(got.Resources, map[string]bundle.Resource{}) {
		t.Errorf("Expected empty resources but got %v", got.Resources)
	}
	if got.Connections != nil || got.Artifacts != nil {
		t.Errorf("Expected no legacy connections or artifacts but got %v and %v", got.Connections, got.Artifacts)
	}
}

func TestGenerateApplicationOnRuntime(t *testing.T) {
	writePath := path.Join(t.TempDir(), "billing-api")

	data := &templates.TemplateData{
		OutputDir:   writePath,
		Name:        "billing-api",
		Description: "Billing API",
		Runtime:     "lambda@~1.2",
		Connections: []templates.Connection{{Name: "database", ResourceType: "postgresql"}},
	}
	checkErr(cmdbundle.RunNew(data), t)

	application, err := bundle.ReadSpec(writePath)
	checkErr(err, t)

	name, constraint, found, err := bundle.ParseAppRuntime(application)
	checkErr(err, t)
	if !found || name != "lambda" || constraint != "~1.2" {
		t.Errorf("got runtime %q@%q (found %v), wanted lambda@~1.2", name, constraint, found)
	}

	runtime := map[string]any{"name": "lambda", "provides": []any{"runtime"}}
	ref := bundle.RuntimeRef{Name: "lambda", Constraint: "~1.2", Version: "1.2.0"}
	merged, _, err := bundle.MergeApplication(runtime, application, ref)
	checkErr(err, t)

	deps, _ := merged["dependencies"].(map[string]any)
	if _, ok := deps["database"]; !ok {
		t.Errorf("expected the database dependency in the merged bundle, got %v", deps)
	}
}

func TestNewRejectsRuntimeWithTemplate(t *testing.T) {
	data := &templates.TemplateData{
		OutputDir:    t.TempDir(),
		Name:         "billing-api",
		TemplateName: "opentofu",
		Runtime:      "lambda@~1.2",
	}
	if err := cmdbundle.RunNew(data); err == nil {
		t.Error("expected an error when both a template and a runtime are set")
	}
}

func mockTemplateData(writePath string) *templates.TemplateData {
	return &templates.TemplateData{
		OutputDir:         writePath,
		Type:              "infrastructure",
		TemplateName:      "opentofu",
		Name:              "aws-dynamodb",
		Description:       "whatever",
		Connections:       []templates.Connection{{ResourceType: "massdriver/aws-dynamodb-table", Name: "dynamo"}},
		CloudAbbreviation: "aws",
		RepoName:          "massdriver-cloud/bundle-templates",
		RepoNameEncoded:   "massdriver-cloud/bundle-templates",
	}
}

func checkErr(err error, t *testing.T) {
	if err != nil {
		t.Fatal(err)
	}
}

func TestNewImportsParamsByStepProvisioner(t *testing.T) {
	writeFile := func(p, content string) {
		t.Helper()
		if err := os.MkdirAll(path.Dir(p), 0750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}

	step := func(provisioner string) string { return "  - path: src\n    provisioner: " + provisioner + "\n" }
	exampleOrder := "    - instance_name\n    - \"*\"\n"
	tests := []struct {
		name      string
		steps     string
		order     string
		wantProps []string
		wantOrder []any
	}{
		{name: "opentofu", steps: step("opentofu"), order: exampleOrder, wantProps: []string{"replicas"}, wantOrder: []any{"*"}},
		{name: "custom provisioner named after opentofu", steps: step("ghcr.io/acme/opentofu-fips"), order: exampleOrder, wantProps: []string{"replicas"}, wantOrder: []any{"*"}},
		{name: "custom provisioner keeps the template's params", steps: step("ghcr.io/acme/pulumi"), order: exampleOrder, wantProps: []string{"instance_name"}, wantOrder: []any{"instance_name", "*"}},
		{name: "first importable step decides", steps: "  - path: custom\n    provisioner: ghcr.io/acme/pulumi\n" + step("opentofu"), order: exampleOrder, wantProps: []string{"replicas"}, wantOrder: []any{"*"}},
		{name: "ui:order keeps imported fields and gains *", steps: step("opentofu"), order: "    - replicas\n    - instance_name\n", wantProps: []string{"replicas"}, wantOrder: []any{"replicas", "*"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			templatesDir := t.TempDir()
			writeFile(path.Join(templatesDir, "iac", "massdriver.yaml"), `# A catalog-style template: example params, no paramsSchema slot.
name: "{{ name }}"
description: "{{ description }}"
steps:
`+tt.steps+`
# Inputs
params:
  required:
    - instance_name
  properties:
    instance_name:
      type: string
      description: A plain scalar
        that spans two lines

# Form layout
ui:
  ui:order:
`+tt.order+`  instance_name:
    ui:help: keep me
`)
			writeFile(path.Join(templatesDir, "iac", "src", "main.tf"), "# example\n")
			t.Setenv("MASSDRIVER_TEMPLATES_PATH", templatesDir)

			moduleDir := t.TempDir()
			writeFile(path.Join(moduleDir, "variables.tf"), "variable \"replicas\" {\n  type = number\n}\n")
			writeFile(path.Join(moduleDir, "modules", "net", "main.tf"), "# nested module\n")

			outDir := path.Join(t.TempDir(), "out")
			err := cmdbundle.RunNew(&templates.TemplateData{
				Name:               "foo",
				TemplateName:       "iac",
				OutputDir:          outDir,
				ExistingParamsPath: moduleDir,
			})
			checkErr(err, t)

			rendered, err := os.ReadFile(path.Join(outDir, "massdriver.yaml"))
			checkErr(err, t)
			var got struct {
				Name   string         `json:"name"`
				Params map[string]any `json:"params"`
				UI     map[string]any `json:"ui"`
			}
			checkErr(yaml.Unmarshal(rendered, &got), t)

			props, _ := got.Params["properties"].(map[string]any)
			gotProps := make([]string, 0, len(props))
			for k := range props {
				gotProps = append(gotProps, k)
			}
			if !reflect.DeepEqual(gotProps, tt.wantProps) {
				t.Errorf("params properties = %v, want %v", gotProps, tt.wantProps)
			}
			if !reflect.DeepEqual(got.UI["ui:order"], tt.wantOrder) {
				t.Errorf("ui:order = %v, want %v", got.UI["ui:order"], tt.wantOrder)
			}
			if got.Name != "foo" {
				t.Errorf("name = %q, want foo", got.Name)
			}
			if replaced := !slices.Contains(tt.wantProps, "instance_name"); replaced && strings.Contains(string(rendered), "spans two lines") {
				t.Errorf("example params left behind:\n%s", rendered)
			}
			for _, keep := range []string{"\n\n# Inputs\nparams:\n", "\n\n# Form layout\nui:\n", "    ui:help: keep me\n"} {
				if !strings.Contains(string(rendered), keep) {
					t.Errorf("massdriver.yaml lost %q:\n%s", keep, rendered)
				}
			}
		})
	}
}
