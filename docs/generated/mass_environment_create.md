---
id: mass_environment_create.md
slug: /cli/commands/mass_environment_create
title: Mass Environment Create
sidebar_label: Mass Environment Create
---
## mass environment create

Create an environment

### Synopsis

# Create Environment

Creates an environment. The project comes from the start of its ID.

## Examples

```bash
mass environment create ecomm-test
mass environment create ecomm-test --name "Test" -a region=uswest
```


```
mass environment create [ID] [flags]
```

### Options

```
  -a, --attributes stringToString   Custom attributes for ABAC (e.g. -a environment=staging,region=uswest) (default [])
  -d, --description string          Optional environment description
  -h, --help                        help for create
  -n, --name string                 Environment name (defaults to ID if not provided)
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass environment](/cli/commands/mass_environment)	 - Environment management
