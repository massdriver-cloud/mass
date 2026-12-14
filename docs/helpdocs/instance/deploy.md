# Deploy an Instance

Deploys an instance. With no flags it reuses the configuration of the last deployment.

See [Deployments](https://docs.massdriver.cloud/concepts/deployments).

## Examples

```shell
# Redeploy with the last configuration
mass instance deploy ecomm-prod-vpc

# Deploy a new configuration from a file, or from stdin
mass instance deploy ecomm-prod-vpc --params params.yaml
mass instance get api-prod-web -o json | jq .params \
  | mass instance deploy api-staging-web --params -

# Change part of the last configuration
mass instance deploy ecomm-prod-db --patch '.version = "13.4"'

# Plan the change without applying it, and stream the output
mass instance deploy ecomm-prod-db --plan --patch '.version = "13.4"' \
  --follow

# Propose it for approval
mass instance deploy ecomm-prod-db --propose -m "bump db to 13.4" \
  --patch '.version = "13.4"'
```
