---
id: mass_resource_grant_list.md
slug: /cli/commands/mass_resource_grant_list
title: Mass Resource Grant List
sidebar_label: Mass Resource Grant List
---
## mass resource grant list

List the sharing grants on a resource

### Synopsis

# List Resource Grants

Lists a resource's grants and the environments each one shares it with. Pass a grant's ID to `mass resource grant delete`.

## Examples

```bash
mass resource grant list api-prod-database-connection
```


```
mass resource grant list <resource-id> [flags]
```

### Options

```
  -h, --help            help for list
  -o, --output string   Output format (table, json) (default "table")
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass resource grant](/cli/commands/mass_resource_grant)	 - Manage sharing grants on a resource
