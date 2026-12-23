---
id: mass_organization_attribute_delete.md
slug: /cli/commands/mass_organization_attribute_delete
title: Mass Organization Attribute Delete
sidebar_label: Mass Organization Attribute Delete
---
## mass organization attribute delete

Delete a custom attribute

### Synopsis

# Delete a Custom Attribute

Deletes a custom attribute. It is refused while a policy or grant condition uses the key; the error names each one. Values already set on resources stay, but the key can no longer be set.

Asks you to type the key unless `--force` is set.

## Examples

```bash
mass organization attribute delete sandbox
```


```
mass organization attribute delete <key> [flags]
```

### Options

```
  -f, --force   Skip confirmation prompt
  -h, --help    help for delete
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass organization attribute](/cli/commands/mass_organization_attribute)	 - Declare the custom attributes your organization uses
