---
id: mass_resource-type_delete.md
slug: /cli/commands/mass_resource-type_delete
title: Mass Resource-Type Delete
sidebar_label: Mass Resource-Type Delete
---
## mass resource-type delete

Delete a resource type from Massdriver

### Synopsis

# Delete Resource Type

Permanently deletes a resource type. It fails while any bundle or resource uses it, and needs administrator permissions.

## Examples

```bash
mass resource-type delete aws-s3
mass resource-type delete my-org/aws-s3 --force
```


```
mass resource-type delete [resource-type] [flags]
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

* [mass resource-type](/cli/commands/mass_resource-type)	 - Resource type management
