---
id: mass_organization_attribute.md
slug: /cli/commands/mass_organization_attribute
title: Mass Organization Attribute
sidebar_label: Mass Organization Attribute
---
## mass organization attribute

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

See `mass organization attribute <subcommand> --help` for details.


### Options

```
  -h, --help   help for attribute
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass organization](/cli/commands/mass_organization)	 - Organization settings
* [mass organization attribute create](/cli/commands/mass_organization_attribute_create)	 - Declare a custom attribute
* [mass organization attribute delete](/cli/commands/mass_organization_attribute_delete)	 - Delete a custom attribute
* [mass organization attribute list](/cli/commands/mass_organization_attribute_list)	 - List custom attributes
* [mass organization attribute update](/cli/commands/mass_organization_attribute_update)	 - Replace a custom attribute's allowed values
