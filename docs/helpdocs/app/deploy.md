# Deploy an Application

Deploys the application's instance in an environment. Same as `mass instance deploy <instance>`, with the same flags.

`<app>@<version>` first sets the instance's version, as `mass instance version` does. The version stays set for later deploys.

## Examples

```shell
mass app deploy billing-api --env dev

# Change a param, such as an image tag; the path depends on the bundle's params
mass app deploy billing-api --env dev -P '.image.tag = "7f3a1c"'

# Deploy a specific version and follow the logs
mass app deploy billing-api@1.9.0 --env dev --follow
```
