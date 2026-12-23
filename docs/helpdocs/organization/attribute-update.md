# Update a Custom Attribute

Replaces the allowed values of a custom attribute, and with `--required` sets whether new resources must set it. The key and scope cannot change.

Adding a value is always accepted. Removing one is refused while a policy or grant condition would match no allowed value; the error names each one. Resources that already have a removed value keep it.

## Examples

```bash
mass organization attribute update team --values ops,web,data,ml
mass organization attribute update team --values ops,web --required=false
```
