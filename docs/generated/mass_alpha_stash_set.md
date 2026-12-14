---
id: mass_alpha_stash_set.md
slug: /cli/commands/mass_alpha_stash_set
title: Mass Alpha Stash Set
sidebar_label: Mass Alpha Stash Set
---
## mass alpha stash set

Set a stash entry's value

### Synopsis

# Set Stash Entry

Stores a value under a key, replacing the whole entry. A value of `-` reads from standard input.

See the [Stash guide](https://docs.massdriver.cloud/guides/stash) for flags, limits, and the well-known `md/` keys.

## Examples

```bash
# Show an instance's health on the canvas for ten minutes
mass alpha stash set billing-dev-app.md/v1/health \
  '{"state": "Rolling out"}' --format json --ttl 600

# Show traffic on an instance's lines on the canvas
mass alpha stash set billing-dev-app.md/v1/traffic \
  '{"rps": 240, "errors_5m": 2, "p95_ms": 180}' --format json --ttl 600

# Store your own key, with a label for the Metadata panel
mass alpha stash set billing-dev-app.schema.version 42 \
  --label "Schema version"
```


```
mass alpha stash set <scope>.<key> <value> [flags]
```

### Options

```
      --format string   How the value is read (text, json) (default "text")
  -h, --help            help for set
      --immutable       Keep the first value; later writes fail
      --label string    Human-readable name for the entry, up to 255 characters
      --sensitive       Encrypt the value and hide it from callers without stash:export
      --ttl int         Delete the entry this many seconds after the write
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass alpha stash](/cli/commands/mass_alpha_stash)	 - Share values between deployments, scripts, and the Massdriver UI
