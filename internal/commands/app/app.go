// Package app implements `mass app`: application-centric macros over the
// component, instance, and deployment commands.
package app

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/massdriver-cloud/mass/internal/commands/component"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/components"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/deployments"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/instances"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

var shortIDPattern = regexp.MustCompile(`^[a-z0-9]{1,20}$`)

// API is the SDK surface the app commands need.
type API interface {
	GetComponent(ctx context.Context, id string) (*types.Component, error)
	AddComponent(ctx context.Context, projectID string, in components.AddInput) (*types.Component, error)
	AddLink(ctx context.Context, in components.AddLinkInput) (*types.Link, error)
	GetBundle(ctx context.Context, ref string) (*types.Bundle, error)
	GetProject(ctx context.Context, id string) (*types.Project, error)
	GetInstance(ctx context.Context, id string) (*types.Instance, error)
	SetInstanceVersion(ctx context.Context, id, version string) (*types.Instance, error)
	CopyInstance(ctx context.Context, sourceID, destinationID string, in instances.CopyInput) (*types.Instance, error)
	ListDeployments(ctx context.Context, in deployments.ListInput, limit int) ([]types.Deployment, error)
}

// NewAPI returns the production [API] backed by the SDK client.
func NewAPI(c *massdriver.Client) API { return sdkAPI{c: c} }

type sdkAPI struct{ c *massdriver.Client }

func (a sdkAPI) GetComponent(ctx context.Context, id string) (*types.Component, error) {
	return a.c.Components.Get(ctx, id)
}

func (a sdkAPI) AddComponent(ctx context.Context, projectID string, in components.AddInput) (*types.Component, error) {
	return a.c.Components.Add(ctx, projectID, in)
}

func (a sdkAPI) AddLink(ctx context.Context, in components.AddLinkInput) (*types.Link, error) {
	return a.c.Components.AddLink(ctx, in)
}

func (a sdkAPI) GetBundle(ctx context.Context, ref string) (*types.Bundle, error) {
	return a.c.Bundles.Get(ctx, ref)
}

func (a sdkAPI) GetProject(ctx context.Context, id string) (*types.Project, error) {
	return a.c.Projects.Get(ctx, id)
}

func (a sdkAPI) GetInstance(ctx context.Context, id string) (*types.Instance, error) {
	return a.c.Instances.Get(ctx, id)
}

func (a sdkAPI) SetInstanceVersion(ctx context.Context, id, version string) (*types.Instance, error) {
	return a.c.Instances.Update(ctx, id, instances.UpdateInput{Version: version})
}

func (a sdkAPI) CopyInstance(ctx context.Context, sourceID, destinationID string, in instances.CopyInput) (*types.Instance, error) {
	return a.c.Instances.Copy(ctx, sourceID, destinationID, in)
}

func (a sdkAPI) ListDeployments(ctx context.Context, in deployments.ListInput, limit int) ([]types.Deployment, error) {
	var out []types.Deployment
	for d, err := range a.c.Deployments.Iter(ctx, in) {
		if err != nil {
			return nil, err
		}
		if len(out) >= limit {
			break
		}
		out = append(out, d)
	}
	return out, nil
}

// InstanceID returns the instance of an app in an environment. appID is the
// app's component ID (billing-api); env is the environment's short ID (dev)
// or its full ID (billing-dev). Project, environment, and component IDs are
// all lowercase alphanumeric, so the parts join without ambiguity.
func InstanceID(appID, env string) (string, error) {
	projectID, shortID, err := component.SplitComponentID(appID)
	if err != nil {
		return "", err
	}
	envID := strings.TrimPrefix(env, projectID+"-")
	if envID == "" || strings.Contains(envID, "-") {
		return "", fmt.Errorf("environment %q is not in project %q", env, projectID)
	}
	return projectID + "-" + envID + "-" + shortID, nil
}

// ParseRef splits "<app>[@<version>]".
func ParseRef(ref string) (appID, version string, err error) {
	appID, version, hasVersion := strings.Cut(ref, "@")
	if appID == "" || (hasVersion && version == "") {
		return "", "", fmt.Errorf("invalid app %q: expected <app>[@<version>]", ref)
	}
	return appID, version, nil
}

// DefaultComponentID derives a component's short ID from its bundle name by
// dropping the project prefix: billing-api in project billing becomes api.
func DefaultComponentID(projectID, bundleName string) (string, error) {
	id := strings.TrimPrefix(bundleName, projectID+"-")
	if !shortIDPattern.MatchString(id) {
		return "", errors.New("cannot derive a component ID from the bundle name; pass --id (up to 20 lowercase letters and digits)")
	}
	return id, nil
}
