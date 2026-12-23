---
id: mass_custom-attribute_list.md
slug: /cli/commands/mass_custom-attribute_list
title: Mass Custom-Attribute List
sidebar_label: Mass Custom-Attribute List
---
## mass custom-attribute list

List custom attributes

### Synopsis

# List Custom Attributes

Lists the custom attributes declared in your organization, with their scope, whether they are required and their allowed values.

## Examples

```bash
mass custom-attribute list
mass custom-attribute list -o json
```


```
mass custom-attribute list [flags]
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

* [mass custom-attribute](/cli/commands/mass_custom-attribute)	 - Declare the custom attributes your organization uses
