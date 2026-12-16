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
