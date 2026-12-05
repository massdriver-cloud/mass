# List Stash Entries

Lists the entries in one stash.

See the [Stash guide](https://docs.massdriver.cloud/guides/stash).

## Examples

```bash
# See every entry on an environment
mass alpha stash list billing-dev

# List the well-known keys on an instance
mass alpha stash list billing-dev-app -o json \
  | jq -r '.[].key | select(startswith("md/"))'
```
