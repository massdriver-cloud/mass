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
