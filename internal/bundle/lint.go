package bundle

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/massdriver-cloud/airlock/pkg/schema"
	"github.com/massdriver-cloud/mass/internal/jsonschema"
	"github.com/massdriver-cloud/mass/internal/prettylogs"
	"github.com/massdriver-cloud/mass/internal/provisioners"
)

// LintSeverity represents the severity level of a lint issue
type LintSeverity int

const (
	// LintWarning represents a non-blocking issue that should be reported but not halt execution
	LintWarning LintSeverity = iota
	// LintError represents a blocking issue that should halt execution
	LintError
)

// String returns the string representation of LintSeverity
func (s LintSeverity) String() string {
	switch s {
	case LintWarning:
		return prettylogs.Orange("WARNING").String()
	case LintError:
		return prettylogs.Red("ERROR").String()
	default:
		return "UNKNOWN"
	}
}

// LintIssue represents a single lint issue with its severity and message
type LintIssue struct {
	Severity LintSeverity
	Message  string
	Rule     string // The name of the lint rule that generated this issue
}

// LintResult holds the results of a linting operation
type LintResult struct {
	Issues []LintIssue
}

// AddError adds an error-level issue to the result
func (r *LintResult) AddError(rule, message string) {
	r.Issues = append(r.Issues, LintIssue{
		Severity: LintError,
		Message:  message,
		Rule:     rule,
	})
}

// AddWarning adds a warning-level issue to the result
func (r *LintResult) AddWarning(rule, message string) {
	r.Issues = append(r.Issues, LintIssue{
		Severity: LintWarning,
		Message:  message,
		Rule:     rule,
	})
}

// HasIssues returns true if the result contains any error-level issues
func (r *LintResult) HasIssues() bool {
	return len(r.Issues) > 0
}

// HasErrors returns true if the result contains any error-level issues
func (r *LintResult) HasErrors() bool {
	for _, issue := range r.Issues {
		if issue.Severity == LintError {
			return true
		}
	}
	return false
}

// HasWarnings returns true if the result contains any warning-level issues
func (r *LintResult) HasWarnings() bool {
	for _, issue := range r.Issues {
		if issue.Severity == LintWarning {
			return true
		}
	}
	return false
}

// Errors returns all error-level issues
func (r *LintResult) Errors() []LintIssue {
	var errors []LintIssue
	for _, issue := range r.Issues {
		if issue.Severity == LintError {
			errors = append(errors, issue)
		}
	}
	return errors
}

// Warnings returns all warning-level issues
func (r *LintResult) Warnings() []LintIssue {
	var warnings []LintIssue
	for _, issue := range r.Issues {
		if issue.Severity == LintWarning {
			warnings = append(warnings, issue)
		}
	}
	return warnings
}

// Merge combines this result with another result
func (r *LintResult) Merge(other LintResult) {
	r.Issues = append(r.Issues, other.Issues...)
}

// IsClean returns true if there are no issues at all
func (r *LintResult) IsClean() bool {
	return len(r.Issues) == 0
}

// LintSchema validates the bundle against the Massdriver bundle JSON schema
// served at serverURL.
func (b *Bundle) LintSchema(serverURL string) LintResult {
	var result LintResult

	bundleSchemaURL, err := url.JoinPath(serverURL, "json-schemas", "bundle.json")
	if err != nil {
		result.AddError("schema-validation", fmt.Sprintf("failed to construct bundle schema URL: %v", err))
		return result
	}

	sch, err := jsonschema.LoadSchemaFromURL(bundleSchemaURL)
	if err != nil {
		result.AddError("schema-validation", fmt.Sprintf("failed to compile bundle schema: %v", err))
		return result
	}

	err = jsonschema.ValidateGo(sch, b)
	if err != nil {
		result.AddError("schema-validation", err.Error())
		return result
	}

	return result
}

// stepPathPattern is the server's rule for steps[].path. The path is the
// step's ID: Massdriver uses it as one segment in stash keys and deployment
// step repositories, so it cannot contain "/" or be a dot path.
var stepPathPattern = regexp.MustCompile(`^[a-z0-9]+(?:(?:_|__|-+)[a-z0-9]+)*$`)

const maxStepPathLength = 63

// LintStepPaths checks that each step path is one top-level directory name.
func (b *Bundle) LintStepPaths() LintResult {
	var result LintResult
	for _, step := range b.Steps {
		if len(step.Path) <= maxStepPathLength && stepPathPattern.MatchString(step.Path) {
			continue
		}
		result.AddError("step-path", fmt.Sprintf(
			"step path %q must be one top-level directory name, such as \"src\": 1 to %d lowercase letters, digits, '_' or '-', starting and ending with a letter or digit, with no '/'",
			step.Path, maxStepPathLength))
	}
	return result
}

// LintParamsConnectionsNameCollision reports an error if any param and connection share the same name.
//
//nolint:gocognit // inherently complex due to deep schema validation logic
func (b *Bundle) LintParamsConnectionsNameCollision() LintResult {
	var result LintResult

	if b.Params != nil {
		if params, ok := b.Params["properties"]; ok {
			if b.dependencySchema != nil {
				if connections, connectionsOk := b.dependencySchema["properties"]; connectionsOk {
					paramsMap, paramsMapOk := params.(map[string]any)
					connectionsMap, connectionsMapOk := connections.(map[string]any)
					if paramsMapOk && connectionsMapOk {
						for param := range paramsMap {
							for connection := range connectionsMap {
								if param == connection {
									result.AddError("name-collision", "a parameter and connection have the same name: "+param)
								}
							}
						}
					}
				}
			}
		}
	}
	return result
}

// LintMatchRequired checks that every required param is declared in the properties schema.
func (b *Bundle) LintMatchRequired() LintResult {
	var result LintResult

	jsonBytes, marshalErr := json.Marshal(b.Params)
	if marshalErr != nil {
		result.AddError("required-match", fmt.Sprintf("failed to marshal parameters: %v", marshalErr))
		return result
	}

	paramsSchema := schema.Schema{}
	unmarshalErr := paramsSchema.UnmarshalJSON(jsonBytes)
	if unmarshalErr != nil {
		result.AddError("required-match", fmt.Sprintf("failed to unmarshal parameters: %v", unmarshalErr))
		return result
	}

	err := matchRequired(&paramsSchema)
	if err != nil {
		result.AddError("required-match", err.Error())
	}

	return result
}

func matchRequired(sch *schema.Schema) error {
	expandedProperties := schema.ExpandProperties(sch)

	propertyNames := []string{}

	for pair := expandedProperties.Oldest(); pair != nil; pair = pair.Next() {
		propertyNames = append(propertyNames, pair.Key)
		prop := pair.Value
		if prop.Type == "object" || prop.Type == "" {
			err := matchRequired(prop)
			if err != nil {
				return err
			}
		}
	}

	for _, req := range sch.Required {
		if !slices.Contains(propertyNames, req) {
			return fmt.Errorf("required parameter %s is not defined in properties", req)
		}
	}

	return nil
}

// LintProvides checks `provides` against the closed set and the rules each
// value carries.
func (b *Bundle) LintProvides() LintResult {
	var result LintResult

	seen := map[string]bool{}
	for _, value := range b.Provides {
		if !slices.Contains(ProvidesValues, value) {
			result.AddError("provides", fmt.Sprintf("provides: '%s' is not one of %s", value, strings.Join(ProvidesValues, ", ")))
		}
		if seen[value] {
			result.AddError("provides", fmt.Sprintf("provides lists '%s' more than once", value))
		}
		seen[value] = true
	}

	if seen[ProvidesRuntime] && b.AppSpec != nil && b.AppSpec.Runtime != "" {
		result.AddError("provides", "A bundle cannot both provide `runtime` and set `app.runtime`; applications cannot run on other applications.")
	}
	return result
}

// LintInputsMatchProvisioner warns when massdriver.yaml params differ from the provisioner's declared variables.
//
//nolint:gocognit
func (b *Bundle) LintInputsMatchProvisioner() LintResult {
	var result LintResult

	massdriverInputs := b.CombineParamsConnsMetadata()
	massdriverInputsProperties, ok := massdriverInputs["properties"].(map[string]any)
	if !ok {
		result.AddError("param-mismatch", "enabled to convert to map[string]interface")
		return result
	}

	for _, step := range b.Steps {
		prov := provisioners.NewProvisioner(step.Provisioner)
		provisionerInputs, err := prov.ReadProvisionerInputs(step.Path)
		if err != nil {
			result.AddError("param-mismatch", err.Error())
			continue
		}
		// If this provisioner doesn't have "ReadProvisionerVariables" implemented, it returns nil
		if provisionerInputs == nil {
			continue
		}
		var provisionerInputsProperties map[string]any
		var exists bool
		if provisionerInputsProperties, exists = provisionerInputs["properties"].(map[string]any); !exists {
			provisionerInputsProperties = map[string]any{}
		}

		missingProvisionerInputs := []string{}
		for name := range massdriverInputsProperties {
			if _, exists = provisionerInputsProperties[name]; !exists {
				missingProvisionerInputs = append(missingProvisionerInputs, name)
			}
		}

		missingMassdriverInputs := []string{}
		for name := range provisionerInputsProperties {
			if _, exists = massdriverInputsProperties[name]; !exists {
				missingMassdriverInputs = append(missingMassdriverInputs, name)
			}
		}

		if len(missingMassdriverInputs) > 0 || len(missingProvisionerInputs) > 0 {
			var sb strings.Builder
			fmt.Fprintf(&sb, "missing inputs detected in step %s:\n", step.Path)

			for _, p := range missingMassdriverInputs {
				fmt.Fprintf(&sb, "\t- input \"%s\" declared in IaC but missing massdriver.yaml declaration\n", p)
			}
			for _, v := range missingProvisionerInputs {
				fmt.Fprintf(&sb, "\t- input \"%s\" declared in massdriver.yaml but missing IaC declaration\n", v)
			}

			result.AddWarning("param-mismatch", sb.String())
		}
	}

	return result
}
