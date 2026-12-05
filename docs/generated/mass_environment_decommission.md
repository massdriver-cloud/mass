---
id: mass_environment_decommission.md
slug: /cli/commands/mass_environment_decommission
title: Mass Environment Decommission
sidebar_label: Mass Environment Decommission
---
## mass environment decommission

Decommission every instance in an environment, in reverse dependency order

### Synopsis

# Decommission Environment

Tears down every instance in an environment in reverse dependency order and keeps the empty environment. Delete it afterwards with `mass environment delete`.

It fails while the environment has decommission protection on.

## Examples

```bash
mass environment decommission ecomm-pr42 --follow
mass environment delete ecomm-pr42
```


```
mass environment decommission [environment] [flags]
```

### Options

```
      --follow   Stream every decommission deployment's logs to stdout until the rollout completes. Each line is prefixed with the instance id.
  -h, --help     help for decommission
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass environment](/cli/commands/mass_environment)	 - Environment management
