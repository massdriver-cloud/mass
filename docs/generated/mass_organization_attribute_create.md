---
id: mass_organization_attribute_create.md
slug: /cli/commands/mass_organization_attribute_create
title: Mass Organization Attribute Create
sidebar_label: Mass Organization Attribute Create
---
## mass organization attribute create

Declare a custom attribute

### Synopsis

# Create a Custom Attribute

Declares a custom attribute. `--scope` is where it is set: `project`, `environment`, `component` or `repo`. `--values` is the closed set of values it may take, at least one. With `--required`, resources created at that scope must set it. Resources that already exist are not checked.

A key is 1 to 64 letters, digits and underscores, starting with a letter or underscore.

## Examples

```bash
# Tag each environment as a sandbox or not
mass organization attribute create sandbox --scope environment --values true,false

# Require an owning team on every new project
mass organization attribute create team --scope project --values ops,web,data --required
```


```
mass organization attribute create <key> [flags]
```

### Options

```
  -h, --help             help for create
      --required         Require the attribute when a resource is created at its scope
  -s, --scope string     Where the attribute is set (project, environment, component, repo)
  -v, --values strings   Allowed values, comma-separated or repeated
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass organization attribute](/cli/commands/mass_organization_attribute)	 - Declare the custom attributes your organization uses
