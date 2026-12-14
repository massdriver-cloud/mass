---
id: mass_environment_default.md
slug: /cli/commands/mass_environment_default
title: Mass Environment Default
sidebar_label: Mass Environment Default
---
## mass environment default

Set an environment default connection

### Synopsis

# Set Environment Default

Sets a resource as an environment's default connection for its resource type.

## Examples

```bash
mass environment default ecomm-staging \
  12345678-1234-1234-1234-123456789012
```


```
mass environment default [environment] [resource-id] [flags]
```

### Options

```
  -h, --help   help for default
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass environment](/cli/commands/mass_environment)	 - Environment management
