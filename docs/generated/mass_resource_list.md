---
id: mass_resource_list.md
slug: /cli/commands/mass_resource_list
title: Mass Resource List
sidebar_label: Mass Resource List
---
## mass resource list

List resources

### Synopsis

# List Resources

Lists the resources in your organization, both imported and provisioned.

## Examples

```bash
mass resource list
mass resource list --search database
mass resource list --type aws-iam-role --origin provisioned \
  --sort created_at --order desc
mass resource list --environment ecomm-staging -o json
```


```
mass resource list [flags]
```

### Options

```
  -e, --environment string   Limit to provisioned resources in an environment
  -h, --help                 help for list
      --order string         Sort order (asc, desc) (default "asc")
      --origin string        Filter by origin (imported, provisioned). Empty matches both
  -o, --output string        Output format (table, json) (default "table")
  -s, --search string        Full-text search across resource name
      --sort string          Sort field (name, created_at)
  -t, --type string          Filter by resource type id (e.g. aws-iam-role)
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass resource](/cli/commands/mass_resource)	 - Manage resources
