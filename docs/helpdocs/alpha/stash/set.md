# Set Stash Entry

Stores a value under a key, replacing the whole entry. A value of `-` reads from standard input.

See the [Stash guide](https://docs.massdriver.cloud/guides/stash) for flags, limits, and the well-known `md/` keys.

## Examples

```bash
# Show an instance's health on the canvas for ten minutes
mass alpha stash set billing-dev-app.md/v1/health \
  '{"state": "Rolling out"}' --format json --ttl 600

# Show traffic on an instance's lines on the canvas
mass alpha stash set billing-dev-app.md/v1/traffic \
  '{"rps": 240, "errors_5m": 2, "p95_ms": 180}' --format json --ttl 600

# Store your own key, with a label for the Metadata panel
mass alpha stash set billing-dev-app.schema.version 42 \
  --label "Schema version"
```
