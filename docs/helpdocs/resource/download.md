# Download Resource

Downloads a resource, rendered in one of its resource type's formats. `mass resource get` lists the formats.

A resource ID is a UUID, or for a provisioned resource, `<project>-<env>-<component>-<field>`.

## Examples

```bash
mass resource download api-prod-database-connection
mass resource download 12345678-1234-1234-1234-123456789012 -f yaml
```
