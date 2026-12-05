---
id: mass_deployment_abort.md
slug: /cli/commands/mass_deployment_abort
title: Mass Deployment Abort
sidebar_label: Mass Deployment Abort
---
## mass deployment abort

Abort a pending, approved, or running deployment

### Synopsis

# Abort a Deployment

Marks a `PENDING`, `APPROVED`, or `RUNNING` deployment `ABORTED`. A running provisioner is not stopped, and any changes it already made stay in place.

To discard a `PROPOSED` deployment, use `mass deployment reject`.

## Examples

```shell
mass deployment abort 12345678-1234-1234-1234-123456789012
```


```
mass deployment abort <deployment-id> [flags]
```

### Options

```
  -f, --force   Skip confirmation prompt
  -h, --help    help for abort
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass deployment](/cli/commands/mass_deployment)	 - Manage deployments
