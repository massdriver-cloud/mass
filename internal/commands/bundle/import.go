package bundle

import (
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/manifoldco/promptui"
	"github.com/massdriver-cloud/mass/internal/bundle"
	"github.com/massdriver-cloud/mass/internal/prettylogs"
	"github.com/massdriver-cloud/mass/internal/provisioners"
	yaml3 "gopkg.in/yaml.v3"
)

// RunImport checks for missing IaC parameters and updates massdriver.yaml with any found.
func RunImport(buildPath string, skipVerify bool) error {
	fmt.Println("Checking IaC for missing parameters...")

	b, err := bundle.Unmarshal(buildPath)
	if err != nil {
		return err
	}

	missingProps := map[string]any{}
	missingRequired := []any{}
	for _, step := range b.Steps {
		inputs, readErr := provisioners.NewProvisioner(step.Provisioner).ReadProvisionerInputs(filepath.Join(buildPath, step.Path))
		if readErr != nil {
			return readErr
		}
		if inputs == nil {
			fmt.Println(prettylogs.Orange(fmt.Sprintf("Warning: mass can't read params from code for provisioner %q, so step %q was skipped.", step.Provisioner, step.Path)))
			continue
		}
		stepMissing := provisioners.FindMissingFromMassdriver(inputs, b.CombineParamsConnsMetadata())
		if props, ok := stepMissing["properties"].(map[string]any); ok {
			maps.Copy(missingProps, props)
		}
		if required, ok := stepMissing["required"].([]any); ok {
			for _, r := range required {
				if !slices.Contains(missingRequired, r) {
					missingRequired = append(missingRequired, r)
				}
			}
		}
	}

	missing := map[string]any{"properties": missingProps, "required": missingRequired}
	if !skipVerify {
		missing = verifyImport(missing)
	}
	if props, _ := missing["properties"].(map[string]any); len(props) == 0 {
		fmt.Println("No missing parameters found.")
		return nil
	}

	if err := appendParams(filepath.Join(buildPath, "massdriver.yaml"), missing); err != nil {
		return err
	}
	fmt.Println("Updated massdriver.yaml with missing parameters.")
	return nil
}

func appendParams(mdYAMLPath string, missing map[string]any) error {
	var encoded yaml3.Node
	if err := encoded.Encode(missing); err != nil {
		return err
	}
	_, missingProps := mappingPair(&encoded, "properties")
	_, missingRequired := mappingPair(&encoded, "required")

	md, err := readMassdriverYAML(mdYAMLPath)
	if err != nil {
		return err
	}
	paramsKey, params := mappingPair(md.root, "params")
	if params != nil {
		emptyAs(params, yaml3.MappingNode)
	}
	switch {
	case paramsKey == nil:
		err = md.add("params", &encoded)
	case params.Kind != yaml3.MappingNode:
		return errors.New("params in massdriver.yaml is not a mapping")
	default:
		params.Style = 0
		appendTo(params, "properties", yaml3.MappingNode, missingProps.Content)
		if len(missingRequired.Content) > 0 {
			appendTo(params, "required", yaml3.SequenceNode, missingRequired.Content)
		}
		err = md.set(paramsKey, params, params)
	}
	if err != nil {
		return err
	}

	// A ui:order without "*" hides every field it doesn't list.
	if _, ui := mappingPair(md.root, "ui"); ui != nil && ui.Kind == yaml3.MappingNode {
		if orderKey, order := mappingPair(ui, "ui:order"); orderKey != nil && order.Kind == yaml3.SequenceNode && !slices.ContainsFunc(order.Content, func(n *yaml3.Node) bool { return n.Value == "*" }) {
			for i := 0; i+1 < len(missingProps.Content); i += 2 {
				order.Content = append(order.Content, &yaml3.Node{Kind: yaml3.ScalarNode, Value: missingProps.Content[i].Value})
			}
			if err := md.set(orderKey, order, order); err != nil {
				return err
			}
		}
	}
	// #nosec G306 G703 -- massdriver.yaml in the bundle directory the user pointed at; keeps the file's existing 0644
	return md.write(0644)
}

func appendTo(m *yaml3.Node, key string, kind yaml3.Kind, content []*yaml3.Node) {
	_, v := mappingPair(m, key)
	if v == nil {
		v = &yaml3.Node{Kind: kind}
		m.Content = append(m.Content, &yaml3.Node{Kind: yaml3.ScalarNode, Value: key}, v)
	}
	emptyAs(v, kind)
	v.Style = 0
	v.Content = append(v.Content, content...)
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

	for _, paramName := range slices.Sorted(maps.Keys(missingProperties)) {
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

func emptyAs(n *yaml3.Node, kind yaml3.Kind) {
	// A key with no value, such as `params:`, parses as a null scalar, and
	// the encoder drops anything appended to a scalar.
	if n.Kind == yaml3.ScalarNode && n.Tag == "!!null" {
		n.Kind, n.Tag, n.Value = kind, "", ""
	}
}
