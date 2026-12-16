---
id: mass_app.md
slug: /cli/commands/mass_app
title: Mass App
sidebar_label: Mass App
---
## mass app

Create, wire, deploy, and promote applications

### Synopsis

# Applications

`mass app` groups the commands an application developer runs, from scaffolding to deploy. Each one is a shortcut over the `bundle`, `component`, `instance`, and `deployment` commands, which keep working as before.

An application is referred to by its component ID once it is in a project: `billing-api` is component `api` in project `billing`. `--env` takes the environment's short ID (`dev`) or its full ID (`billing-dev`); the instance is `billing-dev-api`.

```shell
mass app create billing-api --runtime lambda@~1.2 -c database=postgresql
mass app publish
mass app add billing-api --project billing
mass app link billing-api database --bundle aws-rds-postgres
mass app deploy billing-api --env dev
mass app promote billing-api --from dev --to prod
```


### Options

```
  -h, --help   help for app
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass](/cli/commands/mass)	 - Massdriver Cloud CLI
* [mass app add](/cli/commands/mass_app_add)	 - Add an application to a project
* [mass app create](/cli/commands/mass_app_create)	 - Write a massdriver.yaml for an application on a runtime
* [mass app deploy](/cli/commands/mass_app_deploy)	 - Deploy an application to an environment
* [mass app history](/cli/commands/mass_app_history)	 - List an application's deployments in an environment
* [mass app link](/cli/commands/mass_app_link)	 - Fill an application's dependency from another component
* [mass app logs](/cli/commands/mass_app_logs)	 - Stream the logs of an application's latest deployment
* [mass app promote](/cli/commands/mass_app_promote)	 - Deploy the version and configuration running in one environment to another
* [mass app publish](/cli/commands/mass_app_publish)	 - Publish an application
* [mass app rollback](/cli/commands/mass_app_rollback)	 - Propose returning an application to its previous successful deployment
* [mass app status](/cli/commands/mass_app_status)	 - Show an application's instance and what it is wired to
