---
id: mass_app_deploy.md
slug: /cli/commands/mass_app_deploy
title: Mass App Deploy
sidebar_label: Mass App Deploy
---
## mass app deploy

Deploy an application to an environment

### Synopsis

# Deploy an Application

Deploys the application's instance in an environment. Same as `mass instance deploy <instance>`, with the same flags.

`<app>@<version>` first sets the instance's version, as `mass instance version` does. The version stays set for later deploys. With `--plan`, the plan runs that version and the instance's version stays as it was.

## Examples

```shell
mass app deploy billing-api --env dev

# Change a param, such as an image tag; the path depends on the bundle's params
mass app deploy billing-api --env dev -P '.image.tag = "7f3a1c"'

# Deploy a specific version and follow the logs
mass app deploy billing-api@1.9.0 --env dev --follow

# Preview an upgrade without changing the instance's version
mass app deploy billing-api@1.9.0 --env prod --plan
```


```
mass app deploy <app>[@<version>] --env <env> [flags]
```

### Options

```
      --env string          Environment: its short ID (dev) or full ID (billing-dev)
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

* [mass app](/cli/commands/mass_app)	 - Create, wire, deploy, and promote applications
