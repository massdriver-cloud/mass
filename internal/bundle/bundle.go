package bundle

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"

	"github.com/massdriver-cloud/mass/internal/files"
	"github.com/massdriver-cloud/mass/internal/prettylogs"
)

//go:embed schemas/metadata-schema.json
var embedFS embed.FS

var validSemverRegex = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

// MetadataSchema holds the parsed JSON schema for bundle metadata.
var MetadataSchema = parseMetadataSchema()

// ParamsFile and ConnsFile are the filenames used for auto-generated tfvars JSON files.
const (
	ParamsFile = "_params.auto.tfvars.json"
	ConnsFile  = "_connections.auto.tfvars.json"
)

// Step represents a single provisioner step within a bundle.
type Step struct {
	Path         string         `json:"path,omitempty" yaml:"path,omitempty" mapstructure:"path"`
	Provisioner  string         `json:"provisioner,omitempty" yaml:"provisioner,omitempty" mapstructure:"provisioner"`
	SkipOnDelete bool           `json:"skip_on_delete,omitempty" yaml:"skip_on_delete,omitempty" mapstructure:"skip_on_delete"`
	Config       map[string]any `json:"config,omitempty" yaml:"config,omitempty" mapstructure:"config"`
}

// AppSpec defines the application-specific configuration for environment variables, policies, and secrets.
type AppSpec struct {
	Envs              map[string]string `json:"envs" yaml:"envs" mapstructure:"envs"`
	Policies          []string          `json:"policies" yaml:"policies" mapstructure:"policies"`
	Secrets           map[string]Secret `json:"secrets" yaml:"secrets" mapstructure:"secrets"`
	Runtime           string            `json:"runtime,omitempty" yaml:"runtime,omitempty" mapstructure:"runtime"`
	RuntimeConstraint string            `json:"runtime_constraint,omitempty" yaml:"runtime_constraint,omitempty" mapstructure:"runtime_constraint"`
}

// Secret describes a secret that the bundle expects to be injected at runtime.
type Secret struct {
	Required    bool   `json:"required,omitempty" yaml:"required,omitempty" mapstructure:"required"`
	JSON        bool   `json:"json,omitempty" yaml:"json,omitempty" mapstructure:"json"`
	Title       string `json:"title,omitempty" yaml:"title,omitempty" mapstructure:"title"`
	Description string `json:"description,omitempty" yaml:"description,omitempty" mapstructure:"description"`
}

// Resource is one entry in a bundle's `resources` block.
type Resource struct {
	ResourceType string `json:"resource_type,omitempty" yaml:"resource_type,omitempty" mapstructure:"resource_type"`
	Required     *bool  `json:"required,omitempty" yaml:"required,omitempty" mapstructure:"required"`
}

// Cardinality values for a dependency. An empty value means CardinalityOne.
const (
	CardinalityOne  = "one"
	CardinalityMany = "many"
)

// Dependency is one entry in a bundle's `dependencies` block.
type Dependency struct {
	ResourceType string `json:"resource_type,omitempty" yaml:"resource_type,omitempty" mapstructure:"resource_type"`
	Required     *bool  `json:"required,omitempty" yaml:"required,omitempty" mapstructure:"required"`
	Cardinality  string `json:"cardinality,omitempty" yaml:"cardinality,omitempty" mapstructure:"cardinality"`
}

// IsMany reports whether the dependency takes a set of resources keyed by resource ID.
func (d Dependency) IsMany() bool {
	return d.Cardinality == CardinalityMany
}

// Bundle represents a Massdriver bundle definition parsed from massdriver.yaml.
type Bundle struct {
	Name        string         `json:"name,omitempty" yaml:"name,omitempty" mapstructure:"name"`
	Description string         `json:"description,omitempty" yaml:"description,omitempty" mapstructure:"description"`
	SourceURL   string         `json:"source_url,omitempty" yaml:"source_url,omitempty" mapstructure:"source_url"`
	Type        string         `json:"type,omitempty" yaml:"type,omitempty" mapstructure:"type"`
	Access      string         `json:"access,omitempty" yaml:"access,omitempty" mapstructure:"access"`
	Version     string         `json:"version,omitempty" yaml:"version,omitempty" mapstructure:"version"`
	Steps       []Step         `json:"steps,omitempty" yaml:"steps,omitempty" mapstructure:"steps"`
	Artifacts   map[string]any `json:"artifacts,omitempty" yaml:"artifacts,omitempty" mapstructure:"artifacts"`
	Params      map[string]any `json:"params,omitempty" yaml:"params,omitempty" mapstructure:"params"`
	Connections map[string]any `json:"connections,omitempty" yaml:"connections,omitempty" mapstructure:"connections"`
	UI          map[string]any `json:"ui,omitempty" yaml:"ui,omitempty" mapstructure:"ui"`
	AppSpec     *AppSpec       `json:"app,omitempty" yaml:"app,omitempty" mapstructure:"app"`
	Provides    []string       `json:"provides,omitempty" yaml:"provides,omitempty" mapstructure:"provides"`

	// Resources and Dependencies are the current input terms. Artifacts and
	// Connections are their deprecated predecessors.
	Resources    map[string]Resource   `json:"resources,omitempty" yaml:"resources,omitempty" mapstructure:"resources"`
	Dependencies map[string]Dependency `json:"dependencies,omitempty" yaml:"dependencies,omitempty" mapstructure:"dependencies"`

	// Canonical JSON-schema form of the dependencies, hydrated on demand.
	dependencySchema map[string]any
}

// Unmarshal reads and parses the massdriver.yaml file from the given directory into a Bundle.
func Unmarshal(readDirectory string) (*Bundle, error) {
	unmarshalledBundle := &Bundle{}
	if err := files.Read(filepath.Join(readDirectory, "massdriver.yaml"), unmarshalledBundle); err != nil {
		return nil, err
	}

	if unmarshalledBundle.Access != "" {
		fmt.Println(prettylogs.Orange("Warning: the 'access' field in massdriver.yaml is deprecated and should be removed."))
	}
	if unmarshalledBundle.Type != "" {
		fmt.Println(prettylogs.Orange("Warning: the 'type' field in massdriver.yaml is deprecated and should be removed."))
	}
	if unmarshalledBundle.Version == "" {
		fmt.Println(prettylogs.Orange("Warning: the 'version' field in massdriver.yaml is empty. This disables all versioning capabilities."))
		unmarshalledBundle.Version = "0.0.0"
	} else if !validSemverRegex.MatchString(unmarshalledBundle.Version) {
		return nil, fmt.Errorf("invalid version in massdriver.yaml: %s. Version must follow semantic versioning (MAJOR.MINOR.PATCH), e.g., 1.2.3", unmarshalledBundle.Version)
	}

	applyAppBlockDefaults(unmarshalledBundle)
	applyStepDefaults(unmarshalledBundle)

	if err := unmarshalledBundle.normalizeInputs(); err != nil {
		return nil, err
	}

	if transformationErr := ApplyTransformations(unmarshalledBundle.Params, paramsTransformations); transformationErr != nil {
		return nil, fmt.Errorf("failed to apply transformations to params: %w", transformationErr)
	}

	return unmarshalledBundle, nil
}

func applyAppBlockDefaults(b *Bundle) {
	if b.AppSpec != nil {
		if b.AppSpec.Envs == nil {
			b.AppSpec.Envs = map[string]string{}
		}
		if b.AppSpec.Policies == nil {
			b.AppSpec.Policies = []string{}
		}
		if b.AppSpec.Secrets == nil {
			b.AppSpec.Secrets = map[string]Secret{}
		}
	}
}

func applyStepDefaults(b *Bundle) {
	if len(b.Steps) == 0 {
		msg := fmt.Sprintf(`%s: No steps defined in massdriver.yaml, defaulting to Terraform provisioner. This will be deprecated in a future release. To avoid this warning, please add the following to massdriver.yaml:
steps:
  - path: src
    provisioner: terraform`, prettylogs.Orange("Warning"))
		fmt.Println(msg + "\n")
		b.Steps = append(b.Steps, Step{Path: "src", Provisioner: "terraform"})
	}
}

func parseMetadataSchema() map[string]any {
	metadataBytes, err := embedFS.ReadFile("schemas/metadata-schema.json")
	if err != nil {
		return nil
	}

	var metadata map[string]any
	err = json.Unmarshal(metadataBytes, &metadata)
	if err != nil {
		return nil
	}

	return metadata
}

// The two forms of a slot are mutually exclusive; the legacy one warns. Legacy
// fields are not written to — the dependency schema is hydrated separately.
func (b *Bundle) normalizeInputs() error {
	hasArtifacts := b.Artifacts != nil
	hasConnections := b.Connections != nil
	hasResources := b.Resources != nil
	hasDependencies := b.Dependencies != nil

	if hasConnections && hasDependencies {
		return errors.New("cannot set both 'connections' and 'dependencies'; use 'dependencies'")
	}
	if hasArtifacts && hasResources {
		return errors.New("cannot set both 'artifacts' and 'resources'; use 'resources'")
	}
	if hasConnections {
		fmt.Println(prettylogs.Orange("Warning: the 'connections' field is deprecated; migrate to 'dependencies'. The legacy term does not support versioned resource types"))
	}
	if hasArtifacts {
		fmt.Println(prettylogs.Orange("Warning: the 'artifacts' field is deprecated; migrate to 'resources'. The legacy term does not support versioned resource types"))
	}
	for name, dep := range b.Dependencies {
		switch dep.Cardinality {
		case "", CardinalityOne, CardinalityMany:
		default:
			return fmt.Errorf("dependency %q has invalid cardinality %q; use %q or %q", name, dep.Cardinality, CardinalityOne, CardinalityMany)
		}
	}

	b.hydrateDependencySchema()
	return nil
}

// Builds the canonical dependency schema every downstream reader uses, from
// `dependencies` or the legacy `connections` block.
func (b *Bundle) hydrateDependencySchema() {
	switch {
	case len(b.Dependencies) > 0:
		b.dependencySchema = dependenciesToSchema(b.Dependencies)
	case b.Connections != nil:
		if _, ok := b.Connections["properties"].(map[string]any); !ok {
			b.Connections["properties"] = map[string]any{}
		}
		b.dependencySchema = b.Connections
	default:
		b.dependencySchema = map[string]any{"properties": map[string]any{}}
	}
}

// Per-entry validation happens earlier, during bundle schema validation.
func dependenciesToSchema(deps map[string]Dependency) map[string]any {
	properties := map[string]any{}
	required := []any{}
	for name, dep := range deps {
		isRequired := dep.Required != nil && *dep.Required
		switch {
		case dep.IsMany() && isRequired:
			properties[name] = map[string]any{
				"type":                 "object",
				"additionalProperties": map[string]any{"$ref": dep.ResourceType},
				"minProperties":        1,
			}
		case dep.IsMany():
			// Without a default, an absent optional set renders as null rather than an empty map.
			properties[name] = map[string]any{
				"type":                 "object",
				"additionalProperties": map[string]any{"$ref": dep.ResourceType},
				"default":              map[string]any{},
			}
		default:
			properties[name] = map[string]any{"$ref": dep.ResourceType}
		}
		if isRequired {
			required = append(required, name)
		}
	}
	return map[string]any{"properties": properties, "required": required}
}
