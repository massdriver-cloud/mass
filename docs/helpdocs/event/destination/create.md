# Create Event Destination

Creates an event destination and prints its signing secret. Your receiver uses it to check each request's `webhook-signature` header.

Check event types, attributes, and a condition with `mass event destination preview` first.

See [Event Destinations](https://docs.massdriver.cloud/platform-operations/event-destinations).

## Examples

```bash
# Send environment deployment events to a URL
mass event destination create \
  --name "Staging deployments" \
  --url https://hooks.example.com/massdriver \
  --event-type 'deployment.*' \
  --attribute md-environment=staging

# Send credentials from a file
mass event destination create --name "Audit export" \
  --url https://hooks.example.com/massdriver --auth @auth.json
```
