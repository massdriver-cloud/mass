package bundle_test

import (
	"os"
	"path"
	"testing"

	"github.com/massdriver-cloud/mass/internal/commands/bundle"
)

func TestImportParams(t *testing.T) {
	type test struct {
		name       string
		mdyamlPath string
		tfContent  string
		want       string
	}
	tests := []test{
		{
			name:       "empty-params",
			mdyamlPath: "testdata/empty-massdriver.yaml",
			tfContent:  `variable "new" {type = string}`,
			want: `schema: draft-07
name: "test-bundle"
description: "Bundles to test things"
source_url: github.com/YOUR_NAME_HERE/test-bundle
access: private
type: infrastructure
steps:
    - path: src
      provisioner: opentofu
params:
    properties:
        new:
            title: new
            type: string
    required:
        - new
connections: {}
artifacts: {}
ui: {}
`,
		},
		{
			name:       "same-params",
			mdyamlPath: "testdata/foo-massdriver.yaml",
			tfContent:  `variable "foo" {type = string}`,
			want: `schema: draft-07
name: "test-bundle"
description: "Bundles to test things"
source_url: github.com/YOUR_NAME_HERE/test-bundle
access: private
type: infrastructure
steps:
  - path: src
    provisioner: opentofu
params:
  properties:
    foo:
      type: string
  required:
    - foo
connections: {}
artifacts: {}
ui: {}
`,
		},
		{
			name:       "simple-add",
			mdyamlPath: "testdata/foo-massdriver.yaml",
			tfContent:  `variable "new" {type = string}`,
			want: `schema: draft-07
name: "test-bundle"
description: "Bundles to test things"
source_url: github.com/YOUR_NAME_HERE/test-bundle
access: private
type: infrastructure
steps:
    - path: src
      provisioner: opentofu
params:
    properties:
        foo:
            type: string
        new:
            title: new
            type: string
    required:
        - foo
        - new
connections: {}
artifacts: {}
ui: {}
`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Setup temporary directory for testing
			testDir := t.TempDir()

			// Copy the massdriver.yaml file to the temporary directory
			mdYamlContent, err := os.ReadFile(tc.mdyamlPath)
			if err != nil {
				t.Fatalf("Failed to read massdriver.yaml file: %v", err)
			}
			err = os.WriteFile(path.Join(testDir, "massdriver.yaml"), mdYamlContent, 0644)
			if err != nil {
				t.Fatalf("Failed to write massdriver.yaml file: %v", err)
			}

			err = os.MkdirAll(path.Join(testDir, "src"), 0755)
			if err != nil {
				t.Fatalf("Failed to create src directory: %v", err)
			}
			err = os.WriteFile(path.Join(testDir, "src", "main.tf"), []byte(tc.tfContent), 0644)
			if err != nil {
				t.Fatalf("Failed to write main.tf file: %v", err)
			}

			// Run the ImportParams function
			err = bundle.RunImport(testDir, true)
			if err != nil {
				t.Fatalf("ImportParams returned an error: %v", err)
			}

			// Read the updated massdriver.yaml file
			got, err := os.ReadFile(path.Join(testDir, "massdriver.yaml"))
			if err != nil {
				t.Fatalf("Failed to read updated massdriver.yaml: %v", err)
			}

			// Verify the updated content
			if string(got) != tc.want {
				t.Errorf("Updated massdriver.yaml content does not match expected content.\nWant:\n%s\nGot:\n%s", tc.want, string(got))
			}
		})
	}
}

func TestImportParamsFromEveryStep(t *testing.T) {
	const header = `name: test-bundle
version: 1.0.0
steps:
    - path: network
      provisioner: opentofu
    - path: database
      provisioner: opentofu
`
	const imported = `params:
    properties:
        cidr:
            title: cidr
            type: string
        region:
            title: region
            type: string
        size:
            title: size
            type: string
    required:
        - cidr
        - region
        - size
`
	tests := []struct {
		name   string
		params string
		want   string
	}{
		{name: "empty properties", params: "params:\n    properties: {}\n", want: imported},
		{name: "empty params", params: "params: {}\n", want: imported},
		{name: "null params", params: "params:\n", want: imported},
		{name: "null properties and required", params: "params:\n    properties:\n    required:\n", want: imported},
		{name: "no params", params: "", want: imported},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			files := map[string]string{
				"massdriver.yaml":  header + tt.params,
				"network/main.tf":  "variable \"cidr\" {type = string}\nvariable \"region\" {type = string}",
				"database/main.tf": "variable \"size\" {type = string}\nvariable \"region\" {type = string}",
			}
			for name, content := range files {
				file := path.Join(dir, name)
				if err := os.MkdirAll(path.Dir(file), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
			}

			if err := bundle.RunImport(dir, true); err != nil {
				t.Fatalf("RunImport: %v", err)
			}

			got, err := os.ReadFile(path.Join(dir, "massdriver.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if want := header + tt.want; string(got) != want {
				t.Errorf("massdriver.yaml =\n%s\nwant:\n%s", got, want)
			}
		})
	}
}
