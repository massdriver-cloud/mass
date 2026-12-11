# Update Component

Updates a component's name, description, or attributes. Attributes are replaced, not merged, so pass every attribute you want to keep.

## Examples

```bash
mass component update ecomm-db --name "Primary DB"
mass component update ecomm-db -a priority=high,cost-center=engineering
```
