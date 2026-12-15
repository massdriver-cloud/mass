---
id: mass_app_status.md
slug: /cli/commands/mass_app_status
title: Mass App Status
sidebar_label: Mass App Status
---
## mass app status

Show an application's instance and what it is wired to

### Synopsis

# Application Status

Shows the application's instance in an environment (as `mass instance get` does), what it depends on, and what depends on it within the project.

## Examples

```shell
mass app status billing-api --env dev
mass app status billing-api --env prod -o json
```


```
mass app status <app> --env <env> [flags]
```

### Options

```
      --env string      Environment: its short ID (dev) or full ID (billing-dev)
  -h, --help            help for status
  -o, --output string   Output format (text or json) (default "text")
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass app](/cli/commands/mass_app)	 - Create, wire, deploy, and promote applications
