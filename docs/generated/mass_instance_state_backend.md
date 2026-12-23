---
id: mass_instance_state_backend.md
slug: /cli/commands/mass_instance_state_backend
title: Mass Instance State Backend
sidebar_label: Mass Instance State Backend
---
## mass instance state backend

Print the http backend configuration for a step's state

### Synopsis

# Instance State Backend

Prints the environment variables that point the OpenTofu or Terraform `http` backend at one step's state. `--step` can be left out when the instance has one step. The lock and unlock addresses are the same URL as the state: the backend locks and unlocks a state at its own address.

The access token is never printed. Set `TF_HTTP_PASSWORD` to a personal access token or service account secret yourself. Reading state requires `instance:plan` on the instance; writing, locking and unlocking require `instance:deploy`.

## Examples

```bash
eval "$(mass instance state backend ecomm-prod-db --step src)"
export TF_HTTP_PASSWORD="$MASSDRIVER_API_KEY"

echo 'terraform {
  backend "http" {}
}' > backend.tf
tofu init
tofu import aws_instance.example i-1234567890abcdef0
```


```
mass instance state backend <instance-id> [flags]
```

### Options

```
  -h, --help          help for backend
  -s, --step string   Step whose state to use (required when the instance has several steps)
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass instance state](/cli/commands/mass_instance_state)	 - Inspect and unlock an instance's OpenTofu/Terraform state
