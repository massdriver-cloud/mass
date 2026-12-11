# Manage the Stash

The stash is a key and value store on every project, environment, instance, and deployment. Use it to share values between scripts and CI jobs, and to drive widgets in the Massdriver UI.

Stash is an alpha API. It can change or be removed at any time, without notice.

An address is `<scope>.<key>`, where the scope is a project, environment, or instance identifier, or a deployment ID. For example, `billing-dev-app.schema.version` is the key `schema.version` on the instance `billing-dev-app`.

See the [Stash guide](https://docs.massdriver.cloud/guides/stash) for scopes, permissions, limits, and the well-known `md/` keys.

## Examples

```bash
# Show an instance's health on the canvas for ten minutes
mass alpha stash set billing-dev-app.md/v1/health \
  '{"state": "Rolling out"}' --format json --ttl 600

# Store and read back your own key
mass alpha stash set billing-dev-app.schema.version 42
mass alpha stash get billing-dev-app.schema.version

# See every entry on an environment
mass alpha stash list billing-dev
```
