---
id: mass_instance_copy.md
slug: /cli/commands/mass_instance_copy
title: Mass Instance Copy
sidebar_label: Mass Instance Copy
---
## mass instance copy

Copy an instance's configuration to another instance of the same component

### Synopsis

# Copy Instance

Copies an instance's params to another instance of the same component, without deploying it. Also available as `mass instance promote`.

See [Promote Configs Across Environments](https://docs.massdriver.cloud/continuous-delivery/promote).

## Examples

```bash
mass instance promote ecomm-staging-db --to ecomm-production-db
mass instance deploy ecomm-production-db

# With overrides and secrets
mass instance copy ecomm-staging-db --to ecomm-production-db \
  --overrides prod-overrides.yaml --copy-secrets
```


```
mass instance copy [source] --to [destination] [flags]
```

### Options

```
      --copy-remote-references   Copy remote-reference overrides from the source instance to the destination
      --copy-secrets             Copy secrets from the source instance to the destination
  -h, --help                     help for copy
  -o, --overrides string         Path to a JSON or YAML file of param overrides deep-merged onto the source params
      --to string                Destination instance (required). Must be built from the same component as the source.
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass instance](/cli/commands/mass_instance)	 - Manage instances of IaC deployed in environments.
