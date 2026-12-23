---
id: mass_custom-attribute.md
slug: /cli/commands/mass_custom-attribute
title: Mass Custom-Attribute
sidebar_label: Mass Custom-Attribute
---
## mass custom-attribute

Declare the custom attributes your organization uses

### Synopsis

# Custom Attributes

A custom attribute is a key your organization declares, the scope it is set at, and the closed set of values it may take. Policies and grants match on attributes, so declare a key before you set it on projects, environments, components or repositories, or write a condition on it.

Values set at the project, environment or component scope cascade down to instances, deployments and resources. Repo-scoped attributes apply to OCI repositories. Keys are case-insensitive, and `md-*` keys are reserved for Massdriver's system attributes.

Managing custom attributes requires the `organization:manageCustomAttributes` action.

## Subcommands

- `list`: list the declared attributes
- `create`: declare an attribute
- `update`: replace an attribute's allowed values
- `delete`: delete an attribute

See `mass custom-attribute <subcommand> --help` for details.


### Options

```
  -h, --help   help for custom-attribute
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass](/cli/commands/mass)	 - Massdriver Cloud CLI
* [mass custom-attribute create](/cli/commands/mass_custom-attribute_create)	 - Declare a custom attribute
* [mass custom-attribute delete](/cli/commands/mass_custom-attribute_delete)	 - Delete a custom attribute
* [mass custom-attribute list](/cli/commands/mass_custom-attribute_list)	 - List custom attributes
* [mass custom-attribute update](/cli/commands/mass_custom-attribute_update)	 - Replace a custom attribute's allowed values
