---
id: mass_app_history.md
slug: /cli/commands/mass_app_history
title: Mass App History
sidebar_label: Mass App History
---
## mass app history

List an application's deployments in an environment

### Synopsis

# Application Deployment History

Lists the application's deployments in an environment, newest first. Same as `mass deployment list <instance>`, with the same flags.

## Examples

```shell
mass app history billing-api --env prod
mass app history billing-api --env prod --status failed -n 5
```


```
mass app history <app> --env <env> [flags]
```

### Options

```
      --action string   Filter by action (provision, decommission, plan)
      --bundle string   Filter by bundle version (name@version) or release channel (name@latest)
      --env string      Environment: its short ID (dev) or full ID (billing-dev)
  -h, --help            help for history
  -n, --limit int       Maximum number of deployments to return (max 100) (default 10)
  -o, --output string   Output format (table, json) (default "table")
      --repo string     Filter by OCI repo name
      --status string   Filter by status (pending, approved, running, completed, failed, aborted, rejected, proposed)
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass app](/cli/commands/mass_app)	 - Create, wire, deploy, and promote applications
