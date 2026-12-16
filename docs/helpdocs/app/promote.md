# Promote an Application

Deploys what is running in one environment to another. It:

1. sets the target's version to the version deployed in the source (`mass instance version`),
2. copies the source's configuration to the target (`mass instance copy`), and
3. deploys the target (`mass instance deploy`).

Unlike `mass instance promote`, which only copies configuration, this deploys. Use `--overrides` to keep values that differ between environments, and `--propose` when the target requires approval.

## Examples

```shell
mass app promote billing-api --from dev --to prod
mass app promote billing-api --from staging --to prod --overrides prod.yaml --propose
```
