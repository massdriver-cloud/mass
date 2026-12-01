---
id: mass_component_remove.md
slug: /cli/commands/mass_component_remove
title: Mass Component Remove
sidebar_label: Mass Component Remove
---
## mass component remove

Remove a component from a project's blueprint

### Synopsis

# Remove a Component from a Project

Removes a component from a project's blueprint, along with all its links. Any deployed instances of this component must be decommissioned first.

## Usage

```shell
mass component remove <component-id>
```

A component ID is `<project-id>-<component-id>`. Write it as `<project-id>-*-<component-id>` (quoted, so the shell leaves the `*` alone) or `<project-id>--<component-id>` to make clear it names a component and not an environment.

## Examples

```shell
mass component remove ecomm-db
mass component remove 'ecomm-*-db'
mass component remove ecomm--db
```


```
mass component remove <component-id> [flags]
```

### Options

```
  -h, --help   help for remove
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass component](/cli/commands/mass_component)	 - Manage components in a project's blueprint
