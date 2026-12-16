# Add an Application to a Project

Adds a published application to a project's blueprint. Same as `mass component add <project> <bundle> --id <id>`.

`--id` defaults to the bundle name without the project prefix: `billing-api` in project `billing` gets ID `api`, and the application is then referred to as `billing-api`.

## Examples

```shell
mass app add billing-api --project billing
mass app add ledger-service --project billing --id ledger
```
