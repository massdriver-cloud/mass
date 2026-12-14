---
id: mass_resource_download.md
slug: /cli/commands/mass_resource_download
title: Mass Resource Download
sidebar_label: Mass Resource Download
---
## mass resource download

Download an resource in the specified format

### Synopsis

# Download Resource

Downloads a resource, rendered in one of its resource type's formats. `mass resource get` lists the formats.

A resource ID is a UUID, or for a provisioned resource, `<project>-<env>-<component>-<field>`.

## Examples

```bash
mass resource download api-prod-database-connection
mass resource download 12345678-1234-1234-1234-123456789012 -f yaml
```


```
mass resource download [resource-id] [flags]
```

### Options

```
  -f, --format string   Download format (json, yaml, etc.) (default "json")
  -h, --help            help for download
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass resource](/cli/commands/mass_resource)	 - Manage resources
