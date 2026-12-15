package app

import (
	"context"
	"fmt"
	"io"
	"sort"
	"text/tabwriter"

	"github.com/massdriver-cloud/mass/internal/commands/component"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

// Status is an app's instance in one environment, with what feeds it and
// what it feeds.
type Status struct {
	Instance     *types.Instance            `json:"instance"`
	DependsOn    []types.InstanceDependency `json:"dependsOn"`
	DependedOnBy []Dependent                `json:"dependedOnBy"`
}

// Dependent is an instance in the same environment that consumes one of the
// app's outputs.
type Dependent struct {
	Instance  string `json:"instance"`
	Field     string `json:"field"`
	FromField string `json:"fromField"`
}

// GetStatus fetches the app's instance in env and the instances wired to it.
func GetStatus(ctx context.Context, api API, appID, env string) (*Status, error) {
	instanceID, err := InstanceID(appID, env)
	if err != nil {
		return nil, err
	}
	projectID, _, err := component.SplitComponentID(appID)
	if err != nil {
		return nil, err
	}

	inst, err := api.GetInstance(ctx, instanceID)
	if err != nil {
		return nil, err
	}
	project, err := api.GetProject(ctx, projectID)
	if err != nil {
		return nil, err
	}

	dependents, err := Dependents(project.Links, appID, env)
	if err != nil {
		return nil, err
	}
	return &Status{Instance: inst, DependsOn: inst.Dependencies, DependedOnBy: dependents}, nil
}

// Dependents lists the instances in env whose components the project links
// to one of the app's outputs.
func Dependents(links []types.Link, appID, env string) ([]Dependent, error) {
	var out []Dependent
	for _, l := range links {
		if l.FromComponent == nil || l.ToComponent == nil || l.FromComponent.ID != appID {
			continue
		}
		id, err := InstanceID(l.ToComponent.ID, env)
		if err != nil {
			return nil, err
		}
		out = append(out, Dependent{Instance: id, Field: l.ToField, FromField: l.FromField})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Instance < out[j].Instance })
	return out, nil
}

// WriteDependencies prints the two dependency tables of a status.
func WriteDependencies(w io.Writer, s *Status) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	fmt.Fprintln(tw, "\nDEPENDS ON")
	if len(s.DependsOn) == 0 {
		fmt.Fprintln(tw, "  nothing")
	} else {
		fmt.Fprintln(tw, "  FIELD\tRESOURCE\tFROM\tVIA")
		for _, d := range s.DependsOn {
			from := "-"
			if d.Resource.Instance != nil {
				from = d.Resource.Instance.ID
			}
			fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\n", d.Field, orDash(d.Resource.Name), from, orDash(d.Source))
		}
	}

	fmt.Fprintln(tw, "\nDEPENDED ON BY")
	if len(s.DependedOnBy) == 0 {
		fmt.Fprintln(tw, "  nothing")
	} else {
		fmt.Fprintln(tw, "  INSTANCE\tFIELD\tOUTPUT")
		for _, d := range s.DependedOnBy {
			fmt.Fprintf(tw, "  %s\t%s\t%s\n", d.Instance, d.Field, d.FromField)
		}
	}
	return tw.Flush()
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
