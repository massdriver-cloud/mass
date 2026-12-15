# Application Deployment History

Lists the application's deployments in an environment, newest first. Same as `mass deployment list <instance>`, with the same flags.

## Examples

```shell
mass app history billing-api --env prod
mass app history billing-api --env prod --status failed -n 5
```
