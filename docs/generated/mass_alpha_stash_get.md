---
id: mass_alpha_stash_get.md
slug: /cli/commands/mass_alpha_stash_get
title: Mass Alpha Stash Get
sidebar_label: Mass Alpha Stash Get
---
## mass alpha stash get

Print a stash entry's value

### Synopsis

# Get Stash Entry

Prints an entry's value with no trailing newline. Fails when the key has no value or has expired.

See the [Stash guide](https://docs.massdriver.cloud/guides/stash).

## Examples

```bash
# Read a value into a variable
VERSION=$(mass alpha stash get billing-dev-app.schema.version)

# Read one field of a JSON value
mass alpha stash get billing-dev-app.md/v1/health -o json | jq .data.state
```


```
mass alpha stash get <scope>.<key> [flags]
```

### Options

```
  -h, --help            help for get
  -o, --output string   Output format (text, json) (default "text")
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass alpha stash](/cli/commands/mass_alpha_stash)	 - Share values between deployments, scripts, and the Massdriver UI
