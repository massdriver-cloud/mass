---
id: mass_instance_destroy.md
slug: /cli/commands/mass_instance_destroy
title: Mass Instance Destroy
sidebar_label: Mass Instance Destroy
---
## mass instance destroy

Destroy (decommission) an instance

### Synopsis

# Destroy Instance

Decommissions an instance, deleting everything it provisioned.

## Examples

```bash
mass instance destroy api-staging-db
mass instance destroy api-staging-db --force --follow
```


```
mass instance destroy <project>-<env>-<manifest> [flags]
```

### Options

```
      --follow              Stream the deployment's logs to stdout until it completes
  -f, --force               Skip confirmation prompt
  -h, --help                help for destroy
  -m, --message string      Add a message when decommissioning
  -p, --params string       Path to params json, tfvars or yaml file. Use '-' to read from stdin. When provided, the full configuration is replaced. $VAR and ${VAR} expand from the environment when set; $$ is a literal $.
  -P, --patch stringArray   Patch the last deployed configuration using a JQ expression. Can be specified multiple times.
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass instance](/cli/commands/mass_instance)	 - Manage instances of IaC deployed in environments.
