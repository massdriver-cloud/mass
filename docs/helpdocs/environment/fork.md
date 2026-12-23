# Fork Environment

Creates an environment from an existing one, with every instance seeded from the parent's params and version. Forking the same parent to the same ID again resets the fork.

`new-ID` is the fork's own ID within the project, not a full environment ID: 1 to 20 lowercase letters and digits, with no dashes. The new environment's ID becomes `<project>-<new-ID>`, so forking `ecomm-production` to `staging` creates `ecomm-staging`.

See [Fork an Environment](https://docs.massdriver.cloud/continuous-delivery/fork-environment).

## Examples

```bash
mass environment fork ecomm-production staging \
  --copy-environment-defaults --copy-secrets
```
