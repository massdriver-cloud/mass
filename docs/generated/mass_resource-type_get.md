---
id: mass_resource-type_get.md
slug: /cli/commands/mass_resource-type_get
title: Mass Resource-Type Get
sidebar_label: Mass Resource-Type Get
---
## mass resource-type get

Get a resource type from Massdriver

### Synopsis

# Get Resource Type

Shows a resource type: its label, schema, UI configuration, and connection settings.

## Examples

```bash
mass resource-type get aws-s3
mass resource-type get aws-s3 -o json --schema
```


```
mass resource-type get [resource-type] [flags]
```

### Options

```
  -h, --help            help for get
  -o, --output string   Output format (text or json) (default "text")
      --schema          With -o json, output only the resolved JSON schema
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass resource-type](/cli/commands/mass_resource-type)	 - Resource type management
