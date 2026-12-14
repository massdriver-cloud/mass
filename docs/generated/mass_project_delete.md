---
id: mass_project_delete.md
slug: /cli/commands/mass_project_delete
title: Mass Project Delete
sidebar_label: Mass Project Delete
---
## mass project delete

Delete a project

### Synopsis

# Delete Project

Permanently deletes a project and everything in it.

## Examples

```bash
mass project delete ecomm
mass project delete ecomm --force
```


```
mass project delete [project] [flags]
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

* [mass project](/cli/commands/mass_project)	 - Project management
