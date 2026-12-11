---
id: mass_instance_orphan.md
slug: /cli/commands/mass_instance_orphan
title: Mass Instance Orphan
sidebar_label: Mass Instance Orphan
---
## mass instance orphan

Orphan an instance (reset to INITIALIZED, optionally clearing state locks)

### Synopsis

# Orphan an Instance

Break glass for an instance stuck so it can neither provision nor decommission. Resets it to `INITIALIZED`, clears its state locks, and aborts its active deployments.

The state files are kept, so the next deployment re-attaches to the existing infrastructure. With `--delete-state`, the next deployment starts from scratch and can duplicate resources.

## Examples

```shell
mass instance orphan api-staging-db
mass instance orphan api-staging-db --delete-state
```


```
mass instance orphan <project>-<env>-<manifest> [flags]
```

### Options

```
      --delete-state   Also delete the remote Terraform/OpenTofu state files (irreversible)
  -f, --force          Skip confirmation prompt
  -h, --help           help for orphan
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass instance](/cli/commands/mass_instance)	 - Manage instances of IaC deployed in environments.
