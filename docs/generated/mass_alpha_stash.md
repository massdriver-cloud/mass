---
id: mass_alpha_stash.md
slug: /cli/commands/mass_alpha_stash
title: Mass Alpha Stash
sidebar_label: Mass Alpha Stash
---
## mass alpha stash

Share values between deployments, scripts, and the Massdriver UI

### Synopsis

# Manage the Stash

The stash is a key and value store on every project, environment, instance, and deployment. Use it to share values between scripts and CI jobs, and to drive widgets in the Massdriver UI.

Stash is an alpha API. It can change or be removed at any time, without notice.

An address is `<scope>.<key>`, where the scope is a project, environment, or instance identifier, or a deployment ID. For example, `billing-dev-app.schema.version` is the key `schema.version` on the instance `billing-dev-app`.

See the [Stash guide](https://docs.massdriver.cloud/guides/stash) for scopes, permissions, limits, and the well-known `md/` keys.

## Examples

```bash
# Show an instance's health on the canvas for ten minutes
mass alpha stash set billing-dev-app.md/v1/health \
  '{"state": "Rolling out"}' --format json --ttl 600

# Store and read back your own key
mass alpha stash set billing-dev-app.schema.version 42
mass alpha stash get billing-dev-app.schema.version

# See every entry on an environment
mass alpha stash list billing-dev
```


### Options

```
  -h, --help   help for stash
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass alpha](/cli/commands/mass_alpha)	 - Commands for features in alpha
* [mass alpha stash delete](/cli/commands/mass_alpha_stash_delete)	 - Delete a stash entry
* [mass alpha stash get](/cli/commands/mass_alpha_stash_get)	 - Print a stash entry's value
* [mass alpha stash list](/cli/commands/mass_alpha_stash_list)	 - List the stash entries in a scope
* [mass alpha stash set](/cli/commands/mass_alpha_stash_set)	 - Set a stash entry's value
