// Package organization holds the logic behind `mass organization`.
package organization

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"os"
	"strconv"
	"strings"

	"github.com/massdriver-cloud/mass/internal/cli"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/organizations"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

// AttributeAPI is the narrow SDK surface the attribute commands use.
type AttributeAPI interface {
	IterCustomAttributes(ctx context.Context, input organizations.ListCustomAttributesInput) iter.Seq2[types.CustomAttribute, error]
	CreateCustomAttribute(ctx context.Context, input organizations.CreateCustomAttributeInput) (*types.CustomAttribute, error)
	UpdateCustomAttribute(ctx context.Context, id string, input organizations.UpdateCustomAttributeInput) (*types.CustomAttribute, error)
	DeleteCustomAttribute(ctx context.Context, id string) (*types.CustomAttribute, error)
}

// NewAttributeAPI returns the production [AttributeAPI] backed by the SDK client.
func NewAttributeAPI(c *massdriver.Client) AttributeAPI { return c.Organizations }

// AttributeScopes are the values --scope accepts.
var AttributeScopes = []string{"project", "environment", "component", "repo"}

// RunAttributeList lists the custom attributes as a table or, with output
// "json", as JSON.
func RunAttributeList(ctx context.Context, api AttributeAPI, output string, out *os.File) error {
	if output != "table" && output != "json" {
		return fmt.Errorf("unsupported output format: %s", output)
	}
	seq := api.IterCustomAttributes(ctx, organizations.ListCustomAttributesInput{})
	if output == "json" {
		attrs, err := types.Collect(seq)
		if err != nil {
			return err
		}
		if attrs == nil {
			attrs = []types.CustomAttribute{}
		}
		data, err := json.MarshalIndent(attrs, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal to JSON: %w", err)
		}
		fmt.Fprintln(out, string(data))
		return nil
	}
	return cli.Paginate(seq, cli.PagerConfig[types.CustomAttribute]{
		Columns: []string{"Key", "Scope", "Required", "Values"},
		Row: func(a types.CustomAttribute) []string {
			return []string{a.Key, strings.ToLower(a.Scope), strconv.FormatBool(a.Required), strings.Join(a.Values, ", ")}
		},
		Out: out,
	})
}

// RunAttributeCreate declares a custom attribute.
func RunAttributeCreate(ctx context.Context, api AttributeAPI, key, scope string, values []string, required bool, out io.Writer) error {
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

// RunAttributeUpdate replaces an attribute's values and, when required is non-nil,
// whether it is required.
func RunAttributeUpdate(ctx context.Context, api AttributeAPI, key string, values []string, required *bool, out io.Writer) error {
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
	requiredNote := ""
	if required != nil {
		requiredNote = fmt.Sprintf(" (required: %t)", attr.Required)
	}
	fmt.Fprintf(out, "✅ Custom attribute `%s` now allows: %s%s\n", attr.Key, strings.Join(attr.Values, ", "), requiredNote)
	return nil
}

// RunAttributeDelete deletes an attribute after the user types its key, unless force is set.
func RunAttributeDelete(ctx context.Context, api AttributeAPI, key string, force bool, in io.Reader, out io.Writer) error {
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

func find(ctx context.Context, api AttributeAPI, key string) (*types.CustomAttribute, error) {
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
	return nil, fmt.Errorf("no custom attribute with key %q; see mass organization attribute list", key)
}

func parseScope(scope string) (organizations.AttributeScope, error) {
	for _, s := range AttributeScopes {
		if strings.EqualFold(scope, s) {
			return organizations.AttributeScope(strings.ToUpper(s)), nil
		}
	}
	return "", fmt.Errorf("scope %q must be one of %s", scope, strings.Join(AttributeScopes, ", "))
}
