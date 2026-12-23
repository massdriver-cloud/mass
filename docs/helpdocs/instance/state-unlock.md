# Unlock Instance State

Force-unlocks one step's state, for example after a run was stopped while it held the lock. `--step` can be left out when the instance has one step.

Unlock only when no deployment of the instance is running: two runs writing the same state can corrupt it. Asks you to type the step name unless `--force` is set. Requires `instance:deploy` on the instance.

## Examples

```bash
mass instance state unlock ecomm-prod-db --step src
```
