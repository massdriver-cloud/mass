---
id: mass_schema_validate.md
slug: /cli/commands/mass_schema_validate
title: Mass Schema Validate
sidebar_label: Mass Schema Validate
---
## mass schema validate

Validates a JSON document against a JSON Schema

### Synopsis

# Validate a JSON Document

Validates a JSON document against a JSON Schema.

## Examples

```shell
mass schema validate --document data.json --schema schema.json
```


```
mass schema validate [flags]
```

### Options

```
  -d, --document string   Path to JSON document (default "document.json")
  -h, --help              help for validate
  -s, --schema string     Path to JSON Schema (default "./schema.json")
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass schema](/cli/commands/mass_schema)	 - Manage JSON Schemas
