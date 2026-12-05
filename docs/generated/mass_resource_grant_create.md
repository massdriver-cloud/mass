---
id: mass_resource_grant_create.md
slug: /cli/commands/mass_resource_grant_create
title: Mass Resource Grant Create
sidebar_label: Mass Resource Grant Create
---
## mass resource grant create

Share a resource with recipient environments

### Synopsis

# Create Resource Grant

Shares a resource with the environments whose attributes match, so they can use it. Name the recipients with `--condition` or `--conditions-file`, or share with every environment with `--all-environments`.

Grants cannot be changed. To change one, delete it and create a new one.

See [Share Resources with Environments](https://docs.massdriver.cloud/guides/share-resources).

## Examples

```bash
# Share with environments whose stage is dev or staging
mass resource grant create api-prod-database-connection \
  --condition stage=dev --condition stage=staging

# Share with environments that have any region (quote the *)
mass resource grant create api-prod-database-connection \
  --condition 'region=*'

# Share with every environment
mass resource grant create api-prod-database-connection --all-environments
```


```
mass resource grant create <resource-id> [flags]
```

### Options

```
      --action string            Action to grant (default resource:export)
      --all-environments         Share with every environment in the organization
      --condition stringArray    Recipient environment attribute condition; repeat a key to accept a set of values, or write key=* to accept any value
      --conditions-file string   Read recipient conditions from a JSON file
  -h, --help                     help for create
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass resource grant](/cli/commands/mass_resource_grant)	 - Manage sharing grants on a resource
