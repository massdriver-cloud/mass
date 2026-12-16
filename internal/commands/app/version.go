package app

import "context"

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
		_, restoreErr := api.SetInstanceVersion(ctx, instanceID, previous)
		return restoreErr
	}, nil
}
