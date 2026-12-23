package bundle

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/manifoldco/promptui"
	"github.com/massdriver-cloud/mass/internal/bundle"
	"github.com/massdriver-cloud/mass/internal/provisioners"
	yaml3 "gopkg.in/yaml.v3"
)

// RunImport checks for missing IaC parameters and updates massdriver.yaml with any found.
//
//nolint:funlen,gocognit
func RunImport(buildPath string, skipVerify bool) error {
	fmt.Println("Checking IaC for missing parameters...")

	mdYamlPath := filepath.Join(buildPath, "massdriver.yaml")
	fileBytes, readErr := os.ReadFile(mdYamlPath)
	if readErr != nil {
		return readErr
	}

	// unmarshaling into a yaml3.Node to maintain ordering, format and comments (for rewriting)
	var node yaml3.Node
	unmashalNodeErr := yaml3.Unmarshal(fileBytes, &node)
	if unmashalNodeErr != nil {
		return unmashalNodeErr
	}
	// unmarshaling into a bundle to access fields
	b, unmarshalBundleErr := bundle.Unmarshal(buildPath)
	if unmarshalBundleErr != nil {
		return unmarshalBundleErr
	}

	missingProperties := map[string]any{}
	missingRequired := []any{}
	for _, step := range b.Steps {
		prov := provisioners.NewProvisioner(step.Provisioner)
		inputs, readProvErr := prov.ReadProvisionerInputs(filepath.Join(buildPath, step.Path))
		if readProvErr != nil {
			return readProvErr
		}
		stepMissing := provisioners.FindMissingFromMassdriver(inputs, b.CombineParamsConnsMetadata())
		if properties, ok := stepMissing["properties"].(map[string]any); ok {
			maps.Copy(missingProperties, properties)
		}
		if required, ok := stepMissing["required"].([]any); ok {
			for _, name := range required {
				if !slices.Contains(missingRequired, name) {
					missingRequired = append(missingRequired, name)
				}
			}
		}
	}
	missing := map[string]any{"properties": missingProperties, "required": missingRequired}

	if !skipVerify {
		missing = verifyImport(missing)
	}
	// Names are collected from maps, whose order changes between runs.
	if required, ok := missing["required"].([]any); ok {
		slices.SortFunc(required, func(a, b any) int { return strings.Compare(fmt.Sprint(a), fmt.Sprint(b)) })
	}

	missingProps, missingPropsOk := missing["properties"].(map[string]any)
	if !missingPropsOk {
		return errors.New("missing properties is not a map[string]any")
	}
	if len(missingProps) == 0 {
		fmt.Println("No missing parameters found.")
		return nil
	}

	var encodedMissing yaml3.Node
	encodeErr := encodedMissing.Encode(missing)
	if encodeErr != nil {
		return encodeErr
	}

	// Walk the params node to find the properties and required nodes
	var paramsNodeValue *yaml3.Node
	var paramsNodePropertiesNodeValue *yaml3.Node
	var paramsNodeRequiredNodeValue *yaml3.Node
	for ii := 0; ii < len(node.Content[0].Content); ii += 2 {
		iiNodeName := node.Content[0].Content[ii]
		if iiNodeName.Value == "params" {
			paramsNodeValue = node.Content[0].Content[ii+1]
			paramsNodeValue.Style = 0
			for jj := 0; jj < len(paramsNodeValue.Content); jj += 2 {
				jjNodeName := paramsNodeValue.Content[jj]
				if jjNodeName.Value == "properties" {
					paramsNodePropertiesNodeValue = paramsNodeValue.Content[jj+1]
					paramsNodePropertiesNodeValue.Style = 0
				}
				if jjNodeName.Value == "required" {
					paramsNodeRequiredNodeValue = paramsNodeValue.Content[jj+1]
				}
			}
			break
		}
	}

	if paramsNodeValue == nil {
		paramsNodeValue = &yaml3.Node{Kind: yaml3.MappingNode}
		node.Content[0].Content = append(node.Content[0].Content, &yaml3.Node{Kind: yaml3.ScalarNode, Value: "params"}, paramsNodeValue)
	}
	fillNullNode(paramsNodeValue, yaml3.MappingNode)

	// If params node doesn't contain properties or required, add them
	if paramsNodePropertiesNodeValue == nil {
		paramsNodePropertiesNodeValue = &yaml3.Node{
			Kind:  yaml3.MappingNode,
			Style: 0,
		}
		paramsNodeValue.Content = append(paramsNodeValue.Content, &yaml3.Node{Kind: yaml3.ScalarNode, Value: "properties", Style: 0}, paramsNodePropertiesNodeValue)
	}
	if paramsNodeRequiredNodeValue == nil {
		paramsNodeRequiredNodeValue = &yaml3.Node{
			Kind: yaml3.SequenceNode,
		}
		paramsNodeValue.Content = append(paramsNodeValue.Content, &yaml3.Node{Kind: yaml3.ScalarNode, Value: "required", Style: 0}, paramsNodeRequiredNodeValue)
	}

	fillNullNode(paramsNodePropertiesNodeValue, yaml3.MappingNode)
	fillNullNode(paramsNodeRequiredNodeValue, yaml3.SequenceNode)

	// Convert the missing properties and required to yaml3.Nodes
	var missingPropertiesNodeValue *yaml3.Node
	var missingRequiredNodeValue *yaml3.Node
	for kk := 0; kk < len(encodedMissing.Content); kk += 2 {
		kkNodeName := encodedMissing.Content[kk]
		if kkNodeName.Value == "properties" {
			missingPropertiesNodeValue = encodedMissing.Content[kk+1]
			missingPropertiesNodeValue.Style = 0
		}
		if kkNodeName.Value == "required" {
			missingRequiredNodeValue = encodedMissing.Content[kk+1]
		}
	}

	// Append the missing properties and required to the existing params node
	paramsNodePropertiesNodeValue.Content = append(paramsNodePropertiesNodeValue.Content, missingPropertiesNodeValue.Content...)
	paramsNodeRequiredNodeValue.Content = append(paramsNodeRequiredNodeValue.Content, missingRequiredNodeValue.Content...)

	newBytes, marshalErr := yaml3.Marshal(&node)
	if marshalErr != nil {
		return marshalErr
	}

	// #nosec G306
	writeErr := os.WriteFile(mdYamlPath, newBytes, 0644)
	if writeErr != nil {
		return writeErr
	}

	fmt.Println("Updated massdriver.yaml with missing parameters.")

	return nil
}

// A key with no value, such as `params:`, parses as a null scalar, and the
// encoder drops any children added to a scalar.
func fillNullNode(node *yaml3.Node, kind yaml3.Kind) {
	if node.Kind == yaml3.ScalarNode && node.Tag == "!!null" {
		node.Kind, node.Tag, node.Value = kind, "", ""
	}
}

//nolint:gocognit // inherently complex due to deep schema validation logic
func verifyImport(params map[string]any) map[string]any {
	importedProperties := map[string]any{}
	paramsToImport := map[string]any{
		"properties": importedProperties,
		"required":   []any{},
	}

	missingProperties := map[string]any{}
	if _, ok := params["properties"]; ok {
		//nolint:errcheck // key presence checked by surrounding if; type is always map[string]any
		missingProperties = params["properties"].(map[string]any)
	}
	missingRequired := []any{}
	if _, ok := params["required"]; ok {
		//nolint:errcheck // key presence checked by surrounding if; type is always []any
		missingRequired = params["required"].([]any)
	}

	for paramName := range missingProperties {
		prompt := promptui.Prompt{
			Label:     "Would you like to import the parameter \"" + paramName + "\"",
			Default:   "y",
			IsConfirm: true,
		}

		validate := func(s string) error {
			//nolint:gocritic // mixed &&/|| precedence is intentional; matches promptui validation pattern
			if len(s) == 1 && strings.Contains("YyNn", s) || prompt.Default != "" && len(s) == 0 {
				return nil
			}
			return fmt.Errorf("\"%s\" is not a valid response, must be \"y\" or \"n\"", s)
		}
		prompt.Validate = validate

		_, err := prompt.Run()
		confirmed := !errors.Is(err, promptui.ErrAbort)

		if confirmed {
			importedProperties[paramName] = missingProperties[paramName]
			for _, req := range missingRequired {
				reqStr, reqOk := req.(string)
				if !reqOk {
					continue
				}
				if reqStr == paramName {
					currentReq, currentReqOk := paramsToImport["required"].([]any)
					if !currentReqOk {
						continue
					}
					paramsToImport["required"] = append(currentReq, paramName)
				}
			}
		}
	}

	return paramsToImport
}
