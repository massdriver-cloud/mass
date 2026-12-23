---
id: mass_organization_attribute_list.md
slug: /cli/commands/mass_organization_attribute_list
title: Mass Organization Attribute List
sidebar_label: Mass Organization Attribute List
---
## mass organization attribute list

List custom attributes

### Synopsis

# List Custom Attributes

Lists the custom attributes declared in your organization, with their scope, whether they are required and their allowed values.

## Examples

```bash
mass organization attribute list
mass organization attribute list -o json
```


```
mass organization attribute list [flags]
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

* [mass organization attribute](/cli/commands/mass_organization_attribute)	 - Declare the custom attributes your organization uses
