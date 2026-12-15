---
id: mass_app_logs.md
slug: /cli/commands/mass_app_logs
title: Mass App Logs
sidebar_label: Mass App Logs
---
## mass app logs

Stream the logs of an application's latest deployment

### Synopsis

# Application Logs

Streams the logs of the application's most recent deployment in an environment. Same as `mass deployment logs` on the newest deployment from `mass app history`.

## Examples

```shell
mass app logs billing-api --env dev
```


```
mass app logs <app> --env <env> [flags]
```

### Options

```
      --env string   Environment: its short ID (dev) or full ID (billing-dev)
  -h, --help         help for logs
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass app](/cli/commands/mass_app)	 - Create, wire, deploy, and promote applications
