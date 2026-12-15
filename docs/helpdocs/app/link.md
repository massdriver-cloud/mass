# Link an Application's Dependency

Fills one of the application's dependencies from another component's output. Runs `mass component link`, choosing the output whose resource type matches the dependency. Use `--from-field` when more than one output matches.

With `--bundle`, a component is first added from that bundle, with the dependency's name as its ID (override with `--id`).

## Examples

```shell
# Link to a component already in the project
mass app link billing-api database billing-database

# Add a Postgres component and link it
mass app link billing-api database --bundle aws-rds-postgres
```
