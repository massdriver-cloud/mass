---
id: mass_resource_delete.md
slug: /cli/commands/mass_resource_delete
title: Mass Resource Delete
sidebar_label: Mass Resource Delete
---
## mass resource delete

Delete a resource

### Synopsis

# Delete Resource

Deletes an imported resource. A provisioned resource belongs to its instance: remove it with `mass instance destroy`.

## Examples

```bash
mass resource delete 12345678-1234-1234-1234-123456789012
```


```
mass resource delete [resource-id] [flags]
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

* [mass resource](/cli/commands/mass_resource)	 - Manage resources
