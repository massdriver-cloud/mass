---
id: mass_resource_update.md
slug: /cli/commands/mass_resource_update
title: Mass Resource Update
sidebar_label: Mass Resource Update
---
## mass resource update

Update an imported resource

### Synopsis

# Update Resource

Updates an imported resource's payload or name. Provisioned resources cannot be updated.

## Examples

```shell
mass resource update 12345678-1234-1234-1234-123456789012 -f resource.json
mass resource update 12345678-1234-1234-1234-123456789012 -n new-name
```


```
mass resource update [resource-id] [flags]
```

### Options

```
  -f, --file string   Resource payload file
  -h, --help          help for update
  -n, --name string   New resource name
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass resource](/cli/commands/mass_resource)	 - Manage resources
