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
