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
