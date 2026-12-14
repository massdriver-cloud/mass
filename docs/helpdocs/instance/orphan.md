# Orphan an Instance

Break glass for an instance stuck so it can neither provision nor decommission. Resets it to `INITIALIZED`, clears its state locks, and aborts its active deployments.

The state files are kept, so the next deployment re-attaches to the existing infrastructure. With `--delete-state`, the next deployment starts from scratch and can duplicate resources.

## Examples

```shell
mass instance orphan api-staging-db
mass instance orphan api-staging-db --delete-state
```
