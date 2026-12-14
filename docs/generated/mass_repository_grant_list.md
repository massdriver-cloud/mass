---
id: mass_repository_grant_list.md
slug: /cli/commands/mass_repository_grant_list
title: Mass Repository Grant List
sidebar_label: Mass Repository Grant List
---
## mass repository grant list

List the sharing grants on a repository

### Synopsis

# List Repository Grants

Lists a repository's grants and the projects each one shares it with. Pass a grant's ID to `mass repository grant delete`.

## Examples

```bash
mass repository grant list aws-aurora-postgres
```


```
mass repository grant list <name> [flags]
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

* [mass repository grant](/cli/commands/mass_repository_grant)	 - Manage sharing grants on an OCI repository
