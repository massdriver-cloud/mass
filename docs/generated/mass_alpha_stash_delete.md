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

Deletes an entry. Deleting a well-known `md/` key removes its widget from the UI. Deleting an immutable entry lets the key be set again.

You must type the key to confirm, unless you set `--force`. Any other answer cancels the delete and exits 0, so scripts should use `--force`.

## Usage

```bash
mass alpha stash delete <scope>.<key> [flags]
```

## Flags

- `--force, -f`: Skip the confirmation prompt

## Examples

Delete an entry after confirming:

```bash
mass alpha stash delete billing-dev-app.ami-id
```

Remove an environment's maintenance banner now, before its TTL ends:

```bash
mass alpha stash delete billing-dev.md/v1/banner --force
```

Choose the environment when a component has the same identifier:

```bash
mass alpha stash delete env:billing-app.config/v2 --force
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

* [mass alpha stash](/cli/commands/mass_alpha_stash)	 - Store and read small values in a project, environment, component, instance, or deployment
