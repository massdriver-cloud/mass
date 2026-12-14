---
id: mass_project_list.md
slug: /cli/commands/mass_project_list
title: Mass Project List
sidebar_label: Mass Project List
---
## mass project list

List projects

### Synopsis

# List Projects

Lists the projects in your organization.

## Examples

```bash
mass project list
mass project list --search ecomm -o json
```


```
mass project list [flags]
```

### Options

```
  -h, --help            help for list
      --name string     Filter to projects whose name exactly matches
  -o, --output string   Output format (table, json) (default "table")
      --search string   Free-text search across project name and description
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass project](/cli/commands/mass_project)	 - Project management
