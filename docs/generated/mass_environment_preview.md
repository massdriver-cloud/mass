---
id: mass_environment_preview.md
slug: /cli/commands/mass_environment_preview
title: Mass Environment Preview
sidebar_label: Mass Environment Preview
---
## mass environment preview

Converge a preview environment from a YAML config

### Synopsis

# Preview Environment

Creates or resets a preview environment from a YAML config: forks a base environment, applies the config's defaults and instance overrides, and deploys. Re-running it is safe, so run it on every push to a pull request.

The environment's ID becomes `<project>-<ID>`. `$VAR` and `${VAR}` in the config expand from the environment.

```yaml
project: ecomm
baseEnvironment: staging
copyEnvironmentDefaults: true
instances:
  api:
    version: "latest+dev"
    params:
      host: ecomm-pr-${PR_NUMBER}.example.com
```

See [Preview Environments](https://docs.massdriver.cloud/continuous-delivery/preview) for the full config and a GitHub Actions workflow.

## Examples

```bash
mass environment preview pr123
mass environment preview pr123 -n "PR #123" -f .github/preview.yaml \
  --follow
```


```
mass environment preview [ID] [flags]
```

### Options

```
  -a, --attributes attributes:   Custom attributes for ABAC (e.g. -a environment=preview,region=uswest). Overrides attributes: in the config file. (default [])
  -d, --description string       Optional environment description
  -f, --file string              Path to the preview config YAML (default "preview.yaml")
      --follow                   Stream every deployment's logs to stdout until the rollout completes. Each line is prefixed with the instance id.
  -h, --help                     help for preview
  -n, --name string              Environment name (defaults to ID if not provided)
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass environment](/cli/commands/mass_environment)	 - Environment management
