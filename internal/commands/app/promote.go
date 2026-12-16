package app

import (
	"context"
	"fmt"
	"io"

	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/instances"
)

// RunPromote points the target instance at the version deployed on the
// source, then copies the source's configuration onto it. It returns the
// target instance ID; deploying it is left to the caller.
func RunPromote(ctx context.Context, api API, appID, from, to string, in instances.CopyInput, out io.Writer) (string, error) {
	sourceID, err := InstanceID(appID, from)
	if err != nil {
		return "", err
	}
	targetID, err := InstanceID(appID, to)
	if err != nil {
		return "", err
	}

	source, err := api.GetInstance(ctx, sourceID)
	if err != nil {
		return "", err
	}
	if source.DeployedVersion == "" {
		return "", fmt.Errorf("`%s` has not been deployed, so there is nothing to promote", sourceID)
	}

	if _, err = api.SetInstanceVersion(ctx, targetID, source.DeployedVersion); err != nil {
		return "", err
	}
	if _, err = api.CopyInstance(ctx, sourceID, targetID, in); err != nil {
		return "", err
	}

	fmt.Fprintf(out, "✅ `%s` set to %s with the configuration of `%s`\n", targetID, source.DeployedVersion, sourceID)
	return targetID, nil
}
