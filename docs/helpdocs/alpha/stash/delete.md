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
