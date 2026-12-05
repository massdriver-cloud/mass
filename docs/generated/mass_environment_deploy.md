---
id: mass_environment_deploy.md
slug: /cli/commands/mass_environment_deploy
title: Mass Environment Deploy
sidebar_label: Mass Environment Deploy
---
## mass environment deploy

Deploy every instance in an environment, in dependency order

### Synopsis

# Deploy Environment

Deploys every instance in an environment in dependency order, replacing any environment deployment in progress.

## Examples

```bash
mass environment deploy ecomm-staging
mass environment deploy ecomm-staging --follow
```


```
mass environment deploy [environment] [flags]
```

### Options

```
      --follow   Stream every deployment's logs to stdout until the rollout completes. Each line is prefixed with the instance id.
  -h, --help     help for deploy
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass environment](/cli/commands/mass_environment)	 - Environment management
