# Get Event Destination

Shows an event destination: its status, the events it selects, and its config. `-o json` includes the signing secret.

## Examples

```bash
mass event destination get 4f9b2c1e-8d3a-4c6e-9f1b-2a7d5e8c0b13
mass event destination get 4f9b2c1e-8d3a-4c6e-9f1b-2a7d5e8c0b13 \
  -o json | jq -r .signingSecret
```
