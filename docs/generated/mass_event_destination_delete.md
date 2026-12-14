---
id: mass_event_destination_delete.md
slug: /cli/commands/mass_event_destination_delete
title: Mass Event Destination Delete
sidebar_label: Mass Event Destination Delete
---
## mass event destination delete

Delete an event destination

### Synopsis

# Delete Event Destination

Deletes an event destination and its deliveries. Events waiting to be sent are dropped.

## Examples

```bash
mass event destination delete 4f9b2c1e-8d3a-4c6e-9f1b-2a7d5e8c0b13
```


```
mass event destination delete <id> [flags]
```

### Options

```
  -f, --force   Skip confirmation prompt
  -h, --help    help for delete
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass event destination](/cli/commands/mass_event_destination)	 - Event destination management
