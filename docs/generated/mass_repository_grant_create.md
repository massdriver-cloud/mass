---
id: mass_repository_grant_create.md
slug: /cli/commands/mass_repository_grant_create
title: Mass Repository Grant Create
sidebar_label: Mass Repository Grant Create
---
## mass repository grant create

Share a repository with recipient projects

### Synopsis

# Create Repository Grant

Shares an OCI repository with the projects whose attributes match, so they can pull it. Name the recipients with `--condition` or `--conditions-file`, or share with every project with `--all-projects`.

Grants cannot be changed. To change one, delete it and create a new one.

See [Share Bundles with Projects](https://docs.massdriver.cloud/guides/share-bundles).

## Examples

```bash
# Share with projects whose team is platform or data
mass repository grant create aws-aurora-postgres \
  --condition team=platform --condition team=data

# Share with projects that have any region (quote the *)
mass repository grant create aws-aurora-postgres --condition 'region=*'

# Share with every project
mass repository grant create aws-aurora-postgres --all-projects
```


```
mass repository grant create <name> [flags]
```

### Options

```
      --action string            Action to grant (default repo:pull)
      --all-projects             Share with every project in the organization
      --condition stringArray    Recipient project attribute condition; repeat a key to accept a set of values, or write key=* to accept any value
      --conditions-file string   Read recipient conditions from a JSON file
  -h, --help                     help for create
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass repository grant](/cli/commands/mass_repository_grant)	 - Manage sharing grants on an OCI repository
