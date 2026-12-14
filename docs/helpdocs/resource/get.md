# Get Resource

Shows a resource: its type, the instance that provisioned it, its payload, and its download formats.

A resource ID is a UUID, or for a provisioned resource, `<project>-<env>-<component>-<field>`.

## Examples

```bash
mass resource get api-prod-database-connection
mass resource get 12345678-1234-1234-1234-123456789012 -o json
```
