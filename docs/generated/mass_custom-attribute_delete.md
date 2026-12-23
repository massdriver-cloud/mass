---
id: mass_custom-attribute_delete.md
slug: /cli/commands/mass_custom-attribute_delete
title: Mass Custom-Attribute Delete
sidebar_label: Mass Custom-Attribute Delete
---
## mass custom-attribute delete

Delete a custom attribute

### Synopsis

# Delete a Custom Attribute

Deletes a custom attribute. It is refused while a policy or grant condition uses the key; the error names each one. Values already set on resources stay, but the key can no longer be set.

Asks you to type the key unless `--force` is set.

## Examples

```bash
mass custom-attribute delete sandbox
```


```
mass custom-attribute delete <key> [flags]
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

* [mass custom-attribute](/cli/commands/mass_custom-attribute)	 - Declare the custom attributes your organization uses
