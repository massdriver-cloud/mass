---
id: mass_bundle_list.md
slug: /cli/commands/mass_bundle_list
title: Mass Bundle List
sidebar_label: Mass Bundle List
---
## mass bundle list

List bundles in your organization

### Synopsis

# List Bundles

Lists the bundle repositories in your organization.

## Examples

```bash
mass bundle list
mass bundle list --search postgres
mass bundle list --sort created_at --order desc -o json
```


```
mass bundle list [flags]
```

### Options

```
  -h, --help            help for list
  -n, --name string     Filter by exact bundle name
      --order string    Sort order (asc, desc) (default "asc")
  -o, --output string   Output format (table, json) (default "table")
  -s, --search string   Search bundles by name, readme, and changelog
      --sort string     Sort field (name, created_at). Defaults to name, or relevance when using --search
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass bundle](/cli/commands/mass_bundle)	 - Generate and publish bundles
