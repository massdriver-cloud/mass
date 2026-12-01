---
id: mass_component_unlink.md
slug: /cli/commands/mass_component_unlink
title: Mass Component Unlink
sidebar_label: Mass Component Unlink
---
## mass component unlink

Remove a link between two components

### Synopsis

# Unlink Two Components

Removes a design-time link between two components, identified by the `fromComponent.fromField → toComponent.toField` wiring. Existing connections in deployed environments are not affected until the next deployment.

## Usage

```shell
mass component unlink <from-component>.<from-field> <to-component>.<to-field>
```

A component ID is `<project-id>-<component-id>`. Write it as `<project-id>-*-<component-id>` (quoted, so the shell leaves the `*` alone) or `<project-id>--<component-id>` to make clear it names a component and not an environment.

## Examples

```shell
mass component unlink ecomm-db.authentication ecomm-app.database
mass component unlink ecomm--db.authentication ecomm--app.database
```


```
mass component unlink <from-component>.<from-field> <to-component>.<to-field> [flags]
```

### Options

```
  -h, --help   help for unlink
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass component](/cli/commands/mass_component)	 - Manage components in a project's blueprint
