# Preview Event Destination

Lists recent audit log events that event types, attributes, and a condition select, newest first. Use it before you create or change a destination.

## Examples

```bash
mass event destination preview \
  --event-type 'deployment.*' \
  --attribute md-environment=staging \
  --condition '.data.metadata.deployment_action == "PROVISION"'
```
