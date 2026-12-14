---
id: mass_environment_compare.md
slug: /cli/commands/mass_environment_compare
title: Mass Environment Compare
sidebar_label: Mass Environment Compare
---
## mass environment compare

Compare two environments instance-by-instance

### Synopsis

# Compare Environments

Compares two environments in the same project, instance by instance: the bundle version and each changed param, and the instances only one side has.

## Examples

```bash
mass environment compare ecomm-staging ecomm-production
mass environment compare ecomm-staging ecomm-production --all -o json
```


```
mass environment compare [source-environment] [target-environment] [flags]
```

### Options

```
      --all             Show unchanged params and matching instances too (default shows only differences)
  -h, --help            help for compare
  -o, --output string   Output format (text or json) (default "text")
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass environment](/cli/commands/mass_environment)	 - Environment management
