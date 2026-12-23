# Instance State

Massdriver stores the OpenTofu or Terraform state of each step of an instance in its HTTP state backend, at `https://api.massdriver.cloud/state/<instance-id>/<step>`.

## Subcommands

- `list` — list each step and the URL of its state
- `backend` — print the environment variables that point the `http` backend at a step's state, for `tofu import`, `tofu state` and similar commands
- `unlock` — force-unlock a step's state after a run was stopped while holding the lock

See `mass instance state <subcommand> --help` for details.
