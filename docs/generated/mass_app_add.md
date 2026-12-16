---
id: mass_app_add.md
slug: /cli/commands/mass_app_add
title: Mass App Add
sidebar_label: Mass App Add
---
## mass app add

Add an application to a project

### Synopsis

# Add an Application to a Project

Adds a published application to a project's blueprint. Same as `mass component add <project> <bundle> --id <id>`.

`--id` defaults to the bundle name without the project prefix: `billing-api` in project `billing` gets ID `api`, and the application is then referred to as `billing-api`.

## Examples

```shell
mass app add billing-api --project billing
mass app add ledger-service --project billing --id ledger
```


```
mass app add <bundle> --project <project> [flags]
```

### Options

```
  -a, --attributes stringToString   Custom attributes for ABAC (e.g. -a priority=high,cost-center=engineering) (default [])
  -d, --description string          Optional description
  -h, --help                        help for add
      --id string                   Short component ID (defaults to the bundle name without the project prefix)
  -n, --name string                 Display name (defaults to --id)
      --project string              Project to add the application to
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass app](/cli/commands/mass_app)	 - Create, wire, deploy, and promote applications
