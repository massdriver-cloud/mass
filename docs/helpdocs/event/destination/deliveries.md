# List Event Destination Deliveries

Lists a destination's deliveries, newest first: one for each event it selects. Send `FAILED` ones again with `mass event destination redeliver`.

## Examples

```bash
mass event destination deliveries 4f9b2c1e-8d3a-4c6e-9f1b-2a7d5e8c0b13 \
  --status FAILED
```
