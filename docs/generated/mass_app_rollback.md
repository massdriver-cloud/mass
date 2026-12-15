---
id: mass_app_rollback.md
slug: /cli/commands/mass_app_rollback
title: Mass App Rollback
sidebar_label: Mass App Rollback
---
## mass app rollback

Propose returning an application to its previous successful deployment

### Synopsis

# Roll Back an Application

Proposes returning the application to its previous successful deployment, as `mass instance rollback` does. The rollback waits for approval: approve it with `mass deployment approve <id>`.

The target is the successful deployment before the newest one. When the newest deployment failed or was aborted, it is the newest successful one.

## Examples

```shell
mass app rollback billing-api --env prod
```


```
mass app rollback <app> --env <env> [flags]
```

### Options

```
      --env string   Environment: its short ID (dev) or full ID (billing-dev)
  -h, --help         help for rollback
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass app](/cli/commands/mass_app)	 - Create, wire, deploy, and promote applications
