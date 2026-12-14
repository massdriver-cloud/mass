---
id: mass_environment_delete.md
slug: /cli/commands/mass_environment_delete
title: Mass Environment Delete
sidebar_label: Mass Environment Delete
---
## mass environment delete

Delete an environment

### Synopsis

# Delete Environment

Permanently deletes an environment. It does not tear down infrastructure: run `mass environment decommission` first.

## Examples

```bash
mass environment delete ecomm-staging
mass environment delete ecomm-staging --force
```


```
mass environment delete [environment] [flags]
```

### Options

```
  -f, --force   Skip confirmation prompt
  -h, --help    help for delete
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass environment](/cli/commands/mass_environment)	 - Environment management
