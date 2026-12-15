---
id: mass_app_promote.md
slug: /cli/commands/mass_app_promote
title: Mass App Promote
sidebar_label: Mass App Promote
---
## mass app promote

Deploy the version and configuration running in one environment to another

### Synopsis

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


```
mass app promote <app> --from <env> --to <env> [flags]
```

### Options

```
      --copy-remote-references   Copy remote-reference overrides from the source instance
      --copy-secrets             Copy secrets from the source instance
  -f, --follow                   Stream the deployment's logs to stdout until it completes
      --from string              Environment to promote from
  -h, --help                     help for promote
  -m, --message string           Add a message to the deployment
  -o, --overrides string         Path to a JSON or YAML file of param overrides deep-merged onto the copied params
      --propose                  Create the deployment in PROPOSED status, awaiting approval before it runs
      --to string                Environment to promote to
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass app](/cli/commands/mass_app)	 - Create, wire, deploy, and promote applications
