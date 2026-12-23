---
id: mass_instance_state_unlock.md
slug: /cli/commands/mass_instance_state_unlock
title: Mass Instance State Unlock
sidebar_label: Mass Instance State Unlock
---
## mass instance state unlock

Force-unlock a step's state

### Synopsis

# Unlock Instance State

Force-unlocks one step's state, for example after a run was stopped while it held the lock. `--step` can be left out when the instance has one step.

Unlock only when no deployment of the instance is running: two runs writing the same state can corrupt it. Asks you to type the step name unless `--force` is set. Requires `instance:deploy` on the instance.

## Examples

```bash
mass instance state unlock ecomm-prod-db --step src
```


```
mass instance state unlock <instance-id> [flags]
```

### Options

```
  -f, --force         Skip confirmation prompt
  -h, --help          help for unlock
  -s, --step string   Step whose state to unlock (required when the instance has several steps)
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass instance state](/cli/commands/mass_instance_state)	 - Inspect and unlock an instance's OpenTofu/Terraform state
