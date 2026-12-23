// Package customattribute holds the logic behind `mass custom-attribute`.
package customattribute

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"strconv"
	"strings"

	"github.com/massdriver-cloud/mass/internal/cli"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/organizations"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

// API is the narrow SDK surface the custom attribute commands use.
type API interface {
	IterCustomAttributes(ctx context.Context, input organizations.ListCustomAttributesInput) iter.Seq2[types.CustomAttribute, error]
	CreateCustomAttribute(ctx context.Context, input organizations.CreateCustomAttributeInput) (*types.CustomAttribute, error)
	UpdateCustomAttribute(ctx context.Context, id string, input organizations.UpdateCustomAttributeInput) (*types.CustomAttribute, error)
	DeleteCustomAttribute(ctx context.Context, id string) (*types.CustomAttribute, error)
}

// NewAPI returns the production [API] backed by the SDK client.
func NewAPI(c *massdriver.Client) API { return c.Organizations }

// Scopes are the values --scope accepts.
var Scopes = []string{"project", "environment", "component", "repo"}

// RunList writes every custom attribute as a table or, with output "json", as JSON.
func RunList(ctx context.Context, api API, output string, out io.Writer) error {
	attrs, err := types.Collect(api.IterCustomAttributes(ctx, organizations.ListCustomAttributesInput{}))
	if err != nil {
		return err
	}
	switch output {
	case "json":
		data, marshalErr := json.MarshalIndent(attrs, "", "  ")
		if marshalErr != nil {
			return marshalErr
		}
		fmt.Fprintln(out, string(data))
		return nil
	case "table", "":
		tbl := cli.NewTable("Key", "Scope", "Required", "Values").WithWriter(out)
		for _, a := range attrs {
			tbl.AddRow(a.Key, strings.ToLower(a.Scope), strconv.FormatBool(a.Required), strings.Join(a.Values, ", "))
		}
		tbl.Print()
		return nil
	default:
		return fmt.Errorf("unsupported output format %q (use table or json)", output)
	}
}

// RunCreate declares a custom attribute.
func RunCreate(ctx context.Context, api API, key, scope string, values []string, required bool, out io.Writer) error {
	sdkScope, err := parseScope(scope)
	if err != nil {
		return err
	}
	attr, err := api.CreateCustomAttribute(ctx, organizations.CreateCustomAttributeInput{
		Key:      key,
		Scope:    sdkScope,
		Required: &required,
		Values:   values,
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "✅ Custom attribute `%s` created at %s scope with values: %s\n", attr.Key, strings.ToLower(attr.Scope), strings.Join(attr.Values, ", "))
	return nil
}

// RunUpdate replaces an attribute's values and, when required is non-nil,
// whether it is required.
func RunUpdate(ctx context.Context, api API, key string, values []string, required *bool, out io.Writer) error {
	existing, err := find(ctx, api, key)
	if err != nil {
		return err
	}
	attr, err := api.UpdateCustomAttribute(ctx, existing.ID, organizations.UpdateCustomAttributeInput{
		Required: required,
		Values:   values,
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "✅ Custom attribute `%s` now allows: %s\n", attr.Key, strings.Join(attr.Values, ", "))
	return nil
}

// RunDelete deletes an attribute after the user types its key, unless force is set.
func RunDelete(ctx context.Context, api API, key string, force bool, in io.Reader, out io.Writer) error {
	existing, err := find(ctx, api, key)
	if err != nil {
		return err
	}
	if !force {
		fmt.Fprintf(out, "Values already set on resources stay, but `%s` can no longer be set.\nType `%s` to delete it: ", existing.Key, existing.Key)
		answer, readErr := bufio.NewReader(in).ReadString('\n')
		if readErr != nil && answer == "" {
			return errors.New("no confirmation given; set --force to delete without one")
		}
		if strings.TrimSpace(answer) != existing.Key {
			fmt.Fprintln(out, "Deletion cancelled.")
			return nil
		}
	}
	if _, err := api.DeleteCustomAttribute(ctx, existing.ID); err != nil {
		return err
	}
	fmt.Fprintf(out, "Custom attribute `%s` deleted\n", existing.Key)
	return nil
}

func find(ctx context.Context, api API, key string) (*types.CustomAttribute, error) {
	// Update and delete take the attribute's UUID, and the server treats keys
	// case-insensitively, so look the key up the same way.
	for attr, err := range api.IterCustomAttributes(ctx, organizations.ListCustomAttributesInput{}) {
		if err != nil {
			return nil, err
		}
		if strings.EqualFold(attr.Key, key) {
			return &attr, nil
		}
	}
	return nil, fmt.Errorf("no custom attribute with key %q; see mass custom-attribute list", key)
}

func parseScope(scope string) (organizations.AttributeScope, error) {
	for _, s := range Scopes {
		if strings.EqualFold(scope, s) {
			return organizations.AttributeScope(strings.ToUpper(s)), nil
		}
	}
	return "", fmt.Errorf("scope %q must be one of %s", scope, strings.Join(Scopes, ", "))
}
