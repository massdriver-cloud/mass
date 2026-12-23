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
