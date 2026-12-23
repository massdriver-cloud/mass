---
id: mass_environment_fork.md
slug: /cli/commands/mass_environment_fork
title: Mass Environment Fork
sidebar_label: Mass Environment Fork
---
## mass environment fork

Fork an existing environment

### Synopsis

# Fork Environment

Creates an environment from an existing one, with every instance seeded from the parent's params and version. Forking the same parent to the same ID again resets the fork.

`new-ID` is the fork's own ID within the project, not a full environment ID: 1 to 20 lowercase letters and digits, with no dashes. The new environment's ID becomes `<project>-<new-ID>`, so forking `ecomm-production` to `staging` creates `ecomm-staging`.

See [Fork an Environment](https://docs.massdriver.cloud/continuous-delivery/fork-environment).

## Examples

```bash
mass environment fork ecomm-production staging \
  --copy-environment-defaults --copy-secrets
```


```
mass environment fork [parent-environment] [new-ID] [flags]
```

### Options

```
  -a, --attributes stringToString   Custom attributes for ABAC (e.g. -a region=uswest) (default [])
      --copy-environment-defaults   Copy the parent's default resource connections into the fork
      --copy-remote-references      Copy every instance's remote references from the parent into the fork
      --copy-secrets                Copy every instance's secrets from the parent into the fork
  -d, --description string          Optional environment description
  -h, --help                        help for fork
  -n, --name string                 Environment name (defaults to new-ID if not provided)
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass environment](/cli/commands/mass_environment)	 - Environment management
