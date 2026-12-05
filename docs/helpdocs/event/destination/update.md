# Update Event Destination

Changes an event destination. Only the flags you set change. An empty value, such as `--event-type ''` or `--condition ''`, clears the setting.

## Examples

```bash
# Rotate the credentials
mass event destination update 4f9b2c1e-8d3a-4c6e-9f1b-2a7d5e8c0b13 \
  --auth @auth.json

# Receive every event
mass event destination update 4f9b2c1e-8d3a-4c6e-9f1b-2a7d5e8c0b13 \
  --event-type ''
```
