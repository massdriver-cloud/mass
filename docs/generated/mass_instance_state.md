---
id: mass_instance_state.md
slug: /cli/commands/mass_instance_state
title: Mass Instance State
sidebar_label: Mass Instance State
---
## mass instance state

Inspect and unlock an instance's OpenTofu/Terraform state

### Synopsis

# Instance State

Massdriver stores the OpenTofu or Terraform state of each step of an instance in its HTTP state backend, at `https://api.massdriver.cloud/state/<instance-id>/<step>`.

## Subcommands

- `list` — list each step and the URL of its state
- `backend` — print the environment variables that point the `http` backend at a step's state, for `tofu import`, `tofu state` and similar commands
- `unlock` — force-unlock a step's state after a run was stopped while holding the lock

See `mass instance state <subcommand> --help` for details.


### Options

```
  -h, --help   help for state
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass instance](/cli/commands/mass_instance)	 - Manage instances of IaC deployed in environments.
* [mass instance state backend](/cli/commands/mass_instance_state_backend)	 - Print the http backend configuration for a step's state
* [mass instance state list](/cli/commands/mass_instance_state_list)	 - List each step's state URL
* [mass instance state unlock](/cli/commands/mass_instance_state_unlock)	 - Force-unlock a step's state
