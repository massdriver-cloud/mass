---
id: mass_app_link.md
slug: /cli/commands/mass_app_link
title: Mass App Link
sidebar_label: Mass App Link
---
## mass app link

Fill an application's dependency from another component

### Synopsis

# Link an Application's Dependency

Fills one of the application's dependencies from another component's output. Runs `mass component link`, choosing the output whose resource type matches the dependency. Use `--from-field` when more than one output matches.

With `--bundle`, a component is first added from that bundle, with the dependency's name as its ID (override with `--id`).

## Examples

```shell
# Link to a component already in the project
mass app link billing-api database billing-database

# Add a Postgres component and link it
mass app link billing-api database --bundle aws-rds-postgres
```


```
mass app link <app> <dependency> [<component>] [flags]
```

### Options

```
      --bundle string       Add a new component from this bundle and link it
      --from-field string   Output of the component to link (defaults to the one output whose type matches)
  -h, --help                help for link
      --id string           Short ID of the component added with --bundle (defaults to the dependency name)
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass app](/cli/commands/mass_app)	 - Create, wire, deploy, and promote applications
