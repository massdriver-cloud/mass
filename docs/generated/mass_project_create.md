---
id: mass_project_create.md
slug: /cli/commands/mass_project_create
title: Mass Project Create
sidebar_label: Mass Project Create
---
## mass project create

Create a project

### Synopsis

# Create Project

Creates a project.

## Examples

```bash
mass project create ecomm
mass project create ecomm --name "E-commerce" -a team=ops
```


```
mass project create [slug] [flags]
```

### Options

```
  -a, --attributes stringToString   Custom attributes for ABAC (repeat or comma-separate, e.g. -a team=ops,system=api) (default [])
  -d, --description string          Optional project description
  -h, --help                        help for create
  -n, --name string                 Project name (defaults to slug if not provided)
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass project](/cli/commands/mass_project)	 - Project management
