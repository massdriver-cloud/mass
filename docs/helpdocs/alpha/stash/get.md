# Get Stash Entry

Prints an entry's value with no trailing newline. Fails when the key has no value or has expired.

See the [Stash guide](https://docs.massdriver.cloud/guides/stash).

## Examples

```bash
# Read a value into a variable
VERSION=$(mass alpha stash get billing-dev-app.schema.version)

# Read one field of a JSON value
mass alpha stash get billing-dev-app.md/v1/health -o json | jq .data.state
```
