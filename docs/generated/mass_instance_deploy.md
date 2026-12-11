---
id: mass_instance_deploy.md
slug: /cli/commands/mass_instance_deploy
title: Mass Instance Deploy
sidebar_label: Mass Instance Deploy
---
## mass instance deploy

Deploy instances

### Synopsis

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


```
mass instance deploy <project>-<env>-<manifest> [flags]
```

### Options

```
  -f, --follow              Stream the deployment's logs to stdout until it completes
  -h, --help                help for deploy
  -m, --message string      Add a message when deploying
  -p, --params string       Path to params json, tfvars or yaml file. Use '-' to read from stdin. When provided, the full configuration is replaced. $VAR and ${VAR} expand from the environment when set; $$ is a literal $.
  -P, --patch stringArray   Patch the last deployed configuration using a JQ expression. Can be specified multiple times.
      --plan                Run a dry-run plan (preview changes) instead of provisioning
      --propose             Create the deployment in PROPOSED status, awaiting approval before it runs
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass instance](/cli/commands/mass_instance)	 - Manage instances of IaC deployed in environments.
