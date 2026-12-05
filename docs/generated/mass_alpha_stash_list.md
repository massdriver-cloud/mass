---
id: mass_alpha_stash_list.md
slug: /cli/commands/mass_alpha_stash_list
title: Mass Alpha Stash List
sidebar_label: Mass Alpha Stash List
---
## mass alpha stash list

List the stash entries in a scope

### Synopsis

# List Stash Entries

Lists the entries in one stash.

See the [Stash guide](https://docs.massdriver.cloud/guides/stash).

## Examples

```bash
# See every entry on an environment
mass alpha stash list billing-dev

# List the well-known keys on an instance
mass alpha stash list billing-dev-app -o json \
  | jq -r '.[].key | select(startswith("md/"))'
```


```
mass alpha stash list <scope> [flags]
```

### Options

```
  -h, --help            help for list
  -o, --output string   Output format (table, json) (default "table")
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass alpha stash](/cli/commands/mass_alpha_stash)	 - Share values between deployments, scripts, and the Massdriver UI
