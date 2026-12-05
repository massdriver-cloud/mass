---
id: mass_project_clone.md
slug: /cli/commands/mass_project_clone
title: Mass Project Clone
sidebar_label: Mass Project Clone
---
## mass project clone

Clone a project's blueprint into a new project

### Synopsis

# Clone Project

Creates a project with a copy of another project's components and links. The two are independent afterwards. Environments are not cloned.

## Examples

```bash
mass project clone ecomm ecommeu -n "Ecomm (EU)" -a region=eu
```


```
mass project clone [source-project] [new-id] [flags]
```

### Options

```
  -a, --attributes stringToString   Custom attributes for ABAC (e.g. -a team=ops,system=api) (default [])
  -d, --description string          Optional project description
  -h, --help                        help for clone
  -n, --name string                 New project name (defaults to new-id if not provided)
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass project](/cli/commands/mass_project)	 - Project management
