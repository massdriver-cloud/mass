package bundle_test

import (
	"os"
	"path"
	"testing"

	"github.com/massdriver-cloud/mass/internal/commands/bundle"
)

const importHeader = `name: "test-bundle"
description: "Bundles to test things"
steps:
  - path: src
    provisioner: opentofu
`

func TestImportParams(t *testing.T) {
	type test struct {
		name   string
		mdyaml string
		files  map[string]string
		want   string
	}
	tests := []test{
		{
			name:   "empty-params",
			mdyaml: importHeader + "params: {}\nui: {}\n",
			files:  map[string]string{"src/main.tf": `variable "new" {type = string}`},
			want: importHeader + `params:
  properties:
    new:
      title: new
      type: string
  required:
    - new
ui: {}
`,
		},
		{
			name:   "no params key",
			mdyaml: importHeader,
			files:  map[string]string{"src/main.tf": `variable "new" {type = string}`},
			want: importHeader + `params:
  properties:
    new:
      title: new
      type: string
  required:
    - new
`,
		},
		{
			name:   "empty params key",
			mdyaml: importHeader + "params:\nui: {}\n",
			files:  map[string]string{"src/main.tf": `variable "new" {type = string}`},
			want: importHeader + `params:
  properties:
    new:
      title: new
      type: string
  required:
    - new
ui: {}
`,
		},
		{
			name:   "null params",
			mdyaml: importHeader + "params: null\n",
			files:  map[string]string{"src/main.tf": `variable "new" {type = string}`},
			want: importHeader + `params:
  properties:
    new:
      title: new
      type: string
  required:
    - new
`,
		},
		{
			name:   "tilde params",
			mdyaml: importHeader + "params: ~\n",
			files:  map[string]string{"src/main.tf": `variable "new" {type = string}`},
			want: importHeader + `params:
  properties:
    new:
      title: new
      type: string
  required:
    - new
`,
		},
		{
			name:   "empty properties and required keys",
			mdyaml: importHeader + "params:\n  properties:\n  required:\nui: {}\n",
			files:  map[string]string{"src/main.tf": `variable "new" {type = string}`},
			want: importHeader + `params:
  properties:
    new:
      title: new
      type: string
  required:
    - new
ui: {}
`,
		},
		{
			name:   "same-params",
			mdyaml: importHeader + "params:\n  properties:\n    foo:\n      type: string\n  required:\n    - foo\nui: {}\n",
			files:  map[string]string{"src/main.tf": `variable "foo" {type = string}`},
			want:   importHeader + "params:\n  properties:\n    foo:\n      type: string\n  required:\n    - foo\nui: {}\n",
		},
		{
			name: "keeps comments and blank lines",
			mdyaml: `# My bundle
name: "test-bundle"
steps:
  - path: src
    provisioner: opentofu

# Inputs
params:
  properties:
    # the foo
    foo:
      type: string
  required:
    - foo

# Form layout
ui:
  ui:order:
    - foo
`,
			files: map[string]string{"src/main.tf": `variable "new" {type = string}`},
			want: `# My bundle
name: "test-bundle"
steps:
  - path: src
    provisioner: opentofu

# Inputs
params:
  properties:
    # the foo
    foo:
      type: string
    new:
      title: new
      type: string
  required:
    - foo
    - new

# Form layout
ui:
  ui:order:
    - foo
    - new
`,
		},
		{
			name: "merges steps and skips custom provisioners",
			mdyaml: `name: "test-bundle"
steps:
  - path: infra
    provisioner: opentofu
  - path: custom
    provisioner: ghcr.io/acme/pulumi
  - path: app
    provisioner: opentofu
params: {}
ui:
  ui:order:
    - "*"
`,
			files: map[string]string{
				"infra/main.tf":  `variable "a" {type = string}`,
				"custom/main.ts": `export {}`,
				"app/main.tf":    `variable "b" {type = number}`,
			},
			want: `name: "test-bundle"
steps:
  - path: infra
    provisioner: opentofu
  - path: custom
    provisioner: ghcr.io/acme/pulumi
  - path: app
    provisioner: opentofu
params:
  properties:
    a:
      title: a
      type: string
    b:
      title: b
      type: number
  required:
    - a
    - b
ui:
  ui:order:
    - "*"
`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			testDir := t.TempDir()
			if err := os.WriteFile(path.Join(testDir, "massdriver.yaml"), []byte(tc.mdyaml), 0600); err != nil {
				t.Fatal(err)
			}
			for name, content := range tc.files {
				if err := os.MkdirAll(path.Join(testDir, path.Dir(name)), 0750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path.Join(testDir, name), []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
			}

			if err := bundle.RunImport(testDir, true); err != nil {
				t.Fatalf("RunImport returned an error: %v", err)
			}

			got, err := os.ReadFile(path.Join(testDir, "massdriver.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.want {
				t.Errorf("massdriver.yaml mismatch.\nWant:\n%s\nGot:\n%s", tc.want, got)
			}
		})
	}
}
