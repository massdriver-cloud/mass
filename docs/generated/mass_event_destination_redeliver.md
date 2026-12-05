---
id: mass_event_destination_redeliver.md
slug: /cli/commands/mass_event_destination_redeliver
title: Mass Event Destination Redeliver
sidebar_label: Mass Event Destination Redeliver
---
## mass event destination redeliver

Send failed deliveries again

### Synopsis

# Redeliver Events

Sends a destination's `FAILED` deliveries again. A paused destination sends them once it resumes.

## Examples

```bash
# Every failed delivery
mass event destination redeliver 4f9b2c1e-8d3a-4c6e-9f1b-2a7d5e8c0b13

# One delivery
mass event destination redeliver 4f9b2c1e-8d3a-4c6e-9f1b-2a7d5e8c0b13 \
  --delivery 7c1d0e2f-5a4b-4f3e-8d2c-1b0a9f8e7d6c
```


```
mass event destination redeliver <id> [flags]
```

### Options

```
      --delivery stringArray   Failed delivery id to send again; repeat for more. Leave out to send every failed delivery
  -h, --help                   help for redeliver
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass event destination](/cli/commands/mass_event_destination)	 - Event destination management
