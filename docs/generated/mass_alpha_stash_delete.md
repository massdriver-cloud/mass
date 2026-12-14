---
id: mass_alpha_stash_delete.md
slug: /cli/commands/mass_alpha_stash_delete
title: Mass Alpha Stash Delete
sidebar_label: Mass Alpha Stash Delete
---
## mass alpha stash delete

Delete a stash entry

### Synopsis

# Delete Stash Entry

Deletes an entry. Asks you to type the key to confirm unless you set `--force`.

See the [Stash guide](https://docs.massdriver.cloud/guides/stash).

## Examples

```bash
mass alpha stash delete billing-dev-app.schema.version
mass alpha stash delete billing-dev.md/v1/banner --force
```


```
mass alpha stash delete <scope>.<key> [flags]
```

### Options

```
  -f, --force   Skip the confirmation prompt
  -h, --help    help for delete
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass alpha stash](/cli/commands/mass_alpha_stash)	 - Share values between deployments, scripts, and the Massdriver UI
