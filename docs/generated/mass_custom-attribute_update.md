---
id: mass_custom-attribute_update.md
slug: /cli/commands/mass_custom-attribute_update
title: Mass Custom-Attribute Update
sidebar_label: Mass Custom-Attribute Update
---
## mass custom-attribute update

Replace a custom attribute's allowed values

### Synopsis

# Update a Custom Attribute

Replaces the allowed values of a custom attribute, and with `--required` sets whether new resources must set it. The key and scope cannot change.

Adding a value is always accepted. Removing one is refused while a policy or grant condition would match no allowed value; the error names each one. Resources that already have a removed value keep it.

## Examples

```bash
mass custom-attribute update team --values ops,web,data,ml
mass custom-attribute update team --values ops,web --required=false
```


```
mass custom-attribute update <key> [flags]
```

### Options

```
  -h, --help             help for update
      --required         Require the attribute when a resource is created at its scope
  -v, --values strings   Allowed values, replacing the current set
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass custom-attribute](/cli/commands/mass_custom-attribute)	 - Declare the custom attributes your organization uses
