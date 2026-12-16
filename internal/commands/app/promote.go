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
func RunPromote(ctx context.Context, api API, appID, from, to string, in instances.CopyInput, out io.Writer) (string, func(context.Context) error, error) {
	sourceID, err := InstanceID(appID, from)
	if err != nil {
		return "", nil, err
	}
	targetID, err := InstanceID(appID, to)
	if err != nil {
		return "", nil, err
	}

	source, err := api.GetInstance(ctx, sourceID)
	if err != nil {
		return "", nil, err
	}
	if source.DeployedVersion == "" {
		return "", nil, fmt.Errorf("`%s` has not been deployed, so there is nothing to promote", sourceID)
	}

	restore, err := SetVersion(ctx, api, targetID, source.DeployedVersion)
	if err != nil {
		return "", nil, err
	}
	if _, err = api.CopyInstance(ctx, sourceID, targetID, in); err != nil {
		restored, restoreErr := RestoreVersion(ctx, err, targetID, restore)
		if restored {
			fmt.Fprintf(out, "↩️  Instance `%s` put back on its previous version\n", targetID)
		}
		return "", nil, restoreErr
	}

	fmt.Fprintf(out, "✅ `%s` set to %s with the configuration of `%s`\n", targetID, source.DeployedVersion, sourceID)
	return targetID, restore, nil
}
