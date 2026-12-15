package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/deployments"
	"github.com/massdriver-cloud/massdriver-sdk-go/massdriver/platform/types"
)

const rollbackSearchLimit = 100

// LatestDeployment returns the instance's most recent deployment.
func LatestDeployment(ctx context.Context, api API, instanceID string) (*types.Deployment, error) {
	deps, err := api.ListDeployments(ctx, newestFirst(instanceID), 1)
	if err != nil {
		return nil, err
	}
	if len(deps) == 0 {
		return nil, fmt.Errorf("`%s` has no deployments", instanceID)
	}
	return &deps[0], nil
}

// FindRollbackTarget returns the deployment `mass app rollback` returns the
// instance to.
func FindRollbackTarget(ctx context.Context, api API, instanceID string) (*types.Deployment, error) {
	in := newestFirst(instanceID)
	in.Action = deployments.ActionProvision
	deps, err := api.ListDeployments(ctx, in, rollbackSearchLimit)
	if err != nil {
		return nil, err
	}
	target, err := RollbackTarget(deps)
	if err != nil {
		return nil, fmt.Errorf("`%s`: %w", instanceID, err)
	}
	return target, nil
}

// RollbackTarget picks, from provision deployments newest first, the one to
// roll back to: the completed deployment before the newest one, or, when the
// newest deployment failed or was aborted, the newest completed one.
// Deployments that never ran (proposed or rejected) are skipped.
func RollbackTarget(deps []types.Deployment) (*types.Deployment, error) {
	var ran []types.Deployment
	for _, d := range deps {
		switch deployments.Status(d.Status) {
		case deployments.StatusProposed, deployments.StatusRejected:
			continue
		case deployments.StatusPending, deployments.StatusApproved, deployments.StatusRunning:
			if len(ran) == 0 {
				return nil, fmt.Errorf("deployment %s is still in progress", d.ID)
			}
		case deployments.StatusCompleted, deployments.StatusFailed, deployments.StatusAborted:
		}
		ran = append(ran, d)
	}
	if len(ran) == 0 {
		return nil, errors.New("no deployments to roll back")
	}

	start := 0
	if deployments.Status(ran[0].Status) == deployments.StatusCompleted {
		start = 1
	}
	for i := start; i < len(ran); i++ {
		if deployments.Status(ran[i].Status) == deployments.StatusCompleted {
			return &ran[i], nil
		}
	}
	return nil, errors.New("no earlier successful deployment to roll back to")
}

func newestFirst(instanceID string) deployments.ListInput {
	return deployments.ListInput{
		InstanceID: instanceID,
		SortBy:     deployments.SortByCreatedAt,
		SortOrder:  deployments.SortDesc,
	}
}
