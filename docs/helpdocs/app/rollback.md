# Roll Back an Application

Proposes returning the application to its previous successful deployment, as `mass instance rollback` does. The rollback waits for approval: approve it with `mass deployment approve <id>`.

The target is the successful deployment before the newest one. When the newest deployment failed or was aborted, it is the newest successful one.

## Examples

```shell
mass app rollback billing-api --env prod
```
