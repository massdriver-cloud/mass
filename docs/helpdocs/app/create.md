# Create an Application

Writes a `massdriver.yaml` for an application that runs on a runtime. Same as `mass bundle new --name <name> --runtime <runtime>`.

The runtime supplies the infrastructure; the application declares its name, version, and dependencies.

## Examples

```shell
mass app create billing-api --runtime lambda@~1.2
mass app create billing-api --runtime ecs-service@~2 -c database=postgresql -o ./billing-api
```
