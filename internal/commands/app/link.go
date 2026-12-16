package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/massdriver-cloud/mass/internal/commands/component"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/components"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

// LinkOptions selects what fills an app's dependency. Set exactly one of
// Source (an existing component) or Bundle (a new component added from it).
type LinkOptions struct {
	Source string
	Bundle string
	// ID is the short ID of the component added from Bundle. Defaults to the
	// dependency's name.
	ID string
	// FromField names the source's output. Defaults to the one output whose
	// resource type matches the dependency.
	FromField string
}

// RunLink fills the app's dependency field from another component's output.
func RunLink(ctx context.Context, api API, appID, field string, opts LinkOptions, out io.Writer) (*types.Link, error) {
	if (opts.Source == "") == (opts.Bundle == "") {
		return nil, errors.New("name the component to link, or pass --bundle to add one (not both)")
	}

	wantType, err := dependencyType(ctx, api, appID, field)
	if err != nil {
		return nil, err
	}

	sourceID := opts.Source
	if opts.Bundle != "" {
		if sourceID, err = addSource(ctx, api, appID, field, opts); err != nil {
			return nil, err
		}
		fmt.Fprintf(out, "✅ Component `%s` added from `%s`\n", sourceID, opts.Bundle)
	}

	fromField, err := pickOutput(ctx, api, sourceID, wantType, opts.FromField)
	if err != nil {
		return nil, err
	}

	link, err := api.AddLink(ctx, components.AddLinkInput{
		FromComponentID: sourceID,
		FromField:       fromField,
		FromVersion:     "latest",
		ToComponentID:   appID,
		ToField:         field,
		ToVersion:       "latest",
	})
	if err != nil {
		return nil, err
	}
	fmt.Fprintf(out, "✅ Linked `%s.%s` → `%s.%s`\n", sourceID, fromField, appID, field)
	return link, nil
}

func addSource(ctx context.Context, api API, appID, field string, opts LinkOptions) (string, error) {
	projectID, _, err := component.SplitComponentID(appID)
	if err != nil {
		return "", err
	}
	id := opts.ID
	if id == "" {
		id = field
	}
	if !shortIDPattern.MatchString(id) {
		return "", fmt.Errorf("%q is not a valid component ID; pass --id (up to 20 lowercase letters and digits)", id)
	}
	added, err := api.AddComponent(ctx, projectID, components.AddInput{OciRepoName: opts.Bundle, ID: id, Name: id})
	if err != nil {
		return "", err
	}
	return added.ID, nil
}

func dependencyType(ctx context.Context, api API, appID, field string) (string, error) {
	b, err := componentBundle(ctx, api, appID)
	if err != nil {
		return "", err
	}
	names := make([]string, 0, len(b.Dependencies))
	for _, d := range b.Dependencies {
		if d.Name == field {
			return resourceTypeID(d.ResourceType), nil
		}
		names = append(names, d.Name)
	}
	return "", fmt.Errorf("`%s` has no dependency `%s` (has: %s)", appID, field, strings.Join(names, ", "))
}

func pickOutput(ctx context.Context, api API, sourceID, wantType, fromField string) (string, error) {
	b, err := componentBundle(ctx, api, sourceID)
	if err != nil {
		return "", err
	}
	var matches, all []string
	for _, r := range b.Resources {
		all = append(all, r.Name)
		if r.Name == fromField {
			return fromField, nil
		}
		if wantType != "" && resourceTypeID(r.ResourceType) == wantType {
			matches = append(matches, r.Name)
		}
	}
	switch {
	case fromField != "":
		return "", fmt.Errorf("`%s` has no output `%s` (has: %s)", sourceID, fromField, strings.Join(all, ", "))
	case len(matches) == 1:
		return matches[0], nil
	case len(matches) == 0:
		return "", fmt.Errorf("`%s` has no output of type `%s` (has: %s)", sourceID, wantType, strings.Join(all, ", "))
	default:
		slices.Sort(matches)
		return "", fmt.Errorf("`%s` has several outputs of type `%s` (%s); choose one with --from-field", sourceID, wantType, strings.Join(matches, ", "))
	}
}

func componentBundle(ctx context.Context, api API, componentID string) (*types.Bundle, error) {
	c, err := api.GetComponent(ctx, componentID)
	if err != nil {
		return nil, err
	}
	if c.OciRepo == nil {
		return nil, fmt.Errorf("component `%s` has no bundle", componentID)
	}
	return api.GetBundle(ctx, c.OciRepo.Name)
}

func resourceTypeID(rt *types.ResourceType) string {
	if rt == nil {
		return ""
	}
	return rt.ID
}
