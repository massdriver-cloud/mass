---
id: mass_deployment_compare.md
slug: /cli/commands/mass_deployment_compare
title: Mass Deployment Compare
sidebar_label: Mass Deployment Compare
---
## mass deployment compare

Compare two deployments' bundle version and params

### Synopsis

# Compare Deployments

Shows how two deployments' configuration differs: the bundle version and each changed param.

## Examples

```bash
mass deployment compare "$BEFORE_ID" "$AFTER_ID"
mass deployment compare "$BEFORE_ID" "$AFTER_ID" --all -o json
```


```
mass deployment compare <source-deployment-id> <target-deployment-id> [flags]
```

### Options

```
      --all             Show unchanged params too (default shows only differences)
  -h, --help            help for compare
  -o, --output string   Output format (text or json) (default "text")
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass deployment](/cli/commands/mass_deployment)	 - Manage deployments
