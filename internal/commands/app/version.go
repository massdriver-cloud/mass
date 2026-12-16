package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/massdriver-cloud/mass/internal/commands/instance"
)

// SetVersion points an instance at version and returns a func that puts back
// the version it had. The API can't attach a version to a deployment, so the
// caller undoes the change when the deployment that needed it never happens.
func SetVersion(ctx context.Context, api API, instanceID, version string) (func(context.Context) error, error) {
	inst, err := api.GetInstance(ctx, instanceID)
	if err != nil {
		return nil, err
	}
	previous := inst.Version
	if _, err = api.SetInstanceVersion(ctx, instanceID, version); err != nil {
		return nil, err
	}
	return func(ctx context.Context) error {
		if previous == "" {
			return fmt.Errorf("`%s` had no version before, so it stays on %s", instanceID, version)
		}
		_, restoreErr := api.SetInstanceVersion(ctx, instanceID, previous)
		return restoreErr
	}, nil
}

// RestoreVersion runs restore after err, unless a deployment was already
// created: that deployment ran on the new version, so the instance keeps it.
// It reports whether the version was put back.
func RestoreVersion(ctx context.Context, err error, instanceID string, restore func(context.Context) error) (bool, error) {
	var created *instance.DeploymentCreatedError
	if errors.As(err, &created) {
		return false, err
	}
	if restoreErr := restore(ctx); restoreErr != nil {
		return false, fmt.Errorf("%w (and putting back the version of `%s` failed: %w)", err, instanceID, restoreErr)
	}
	return true, err
}
