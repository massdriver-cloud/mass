---
id: mass_event_destination_create.md
slug: /cli/commands/mass_event_destination_create
title: Mass Event Destination Create
sidebar_label: Mass Event Destination Create
---
## mass event destination create

Create an event destination

### Synopsis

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


```
mass event destination create [flags]
```

### Options

```
      --adapter string           How the destination receives events (default "HTTP")
      --attribute stringArray    Attribute the event's entity must have had, key=value; repeat for more
      --auth string              Adapter credentials as JSON, or @file. Never returned by the API
      --condition string         jq expression that must output true for the event to be sent
      --config string            Adapter config as JSON, or @file
      --event-type stringArray   Event type, or <entity>.* for every event of an entity; repeat for more
      --header stringArray       Header sent with each event, Name=value (sets headers in the HTTP config, which the API returns; put credentials in --auth); repeat for more
  -h, --help                     help for create
      --name string              Name of the destination, unique in the organization
      --url string               URL to post events to (sets url in the HTTP config)
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass event destination](/cli/commands/mass_event_destination)	 - Event destination management
