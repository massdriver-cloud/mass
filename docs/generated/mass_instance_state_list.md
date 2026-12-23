---
id: mass_instance_state_list.md
slug: /cli/commands/mass_instance_state_list
title: Mass Instance State List
sidebar_label: Mass Instance State List
---
## mass instance state list

List each step's state URL

### Synopsis

# List Instance State

Lists each step of an instance and the URL of its state on the Massdriver state backend.

## Examples

```bash
mass instance state list ecomm-prod-db
```


```
mass instance state list <instance-id> [flags]
```

### Options

```
  -h, --help   help for list
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass instance state](/cli/commands/mass_instance_state)	 - Inspect and unlock an instance's OpenTofu/Terraform state
