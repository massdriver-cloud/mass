---
id: mass_component_link.md
slug: /cli/commands/mass_component_link
title: Mass Component Link
sidebar_label: Mass Component Link
---
## mass component link

Link two components in a project's blueprint

### Synopsis

# Link Two Components

Creates a design-time link between two components: the source component's output (`fromField`) is wired to the destination component's input (`toField`). Both components must live in the same project. Massdriver validates that the resource types are compatible before creating the link.

At deploy time, each link becomes a **connection** that carries the actual resource data between instances.

## Usage

```shell
mass component link <from-component>.<from-field> <to-component>.<to-field> \
  [--from-version <version-constraint>] [--to-version <version-constraint>]
```

Versions default to `latest`.

A component ID is `<project-id>-<component-id>`. Write it as `<project-id>-*-<component-id>` (quoted, so the shell leaves the `*` alone) or `<project-id>--<component-id>` to make clear it names a component and not an environment.

## Examples

```shell
# Link the database's authentication output to the app's database input, with latest versions
mass component link ecomm-db.authentication ecomm-app.database

# Pin version constraints on both sides
mass component link 'ecomm-*-db.authentication' 'ecomm-*-app.database' \
  --from-version ~1.0 --to-version ~2.0
```


```
mass component link <from-component>.<from-field> <to-component>.<to-field> [flags]
```

### Options

```
      --from-version string   Version constraint for the source component (default "latest")
  -h, --help                  help for link
      --to-version string     Version constraint for the destination component (default "latest")
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass component](/cli/commands/mass_component)	 - Manage components in a project's blueprint
