---
id: mass_resource_get.md
slug: /cli/commands/mass_resource_get
title: Mass Resource Get
sidebar_label: Mass Resource Get
---
## mass resource get

Get an resource from Massdriver

### Synopsis

# Get Resource

Shows a resource: its type, the instance that provisioned it, its payload, and its download formats.

A resource ID is a UUID, or for a provisioned resource, `<project>-<env>-<component>-<field>`.

## Examples

```bash
mass resource get api-prod-database-connection
mass resource get 12345678-1234-1234-1234-123456789012 -o json
```


```
mass resource get [resource-id] [flags]
```

### Options

```
  -h, --help            help for get
  -o, --output string   Output format (text or json) (default "text")
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass resource](/cli/commands/mass_resource)	 - Manage resources
