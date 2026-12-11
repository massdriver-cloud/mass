# Fork Environment

Creates an environment from an existing one, with every instance seeded from the parent's params and version. Forking the same parent to the same ID again resets the fork.

The new environment's ID becomes `<project>-<new-ID>`.

See [Fork an Environment](https://docs.massdriver.cloud/continuous-delivery/fork-environment).

## Examples

```bash
mass environment fork ecomm-production staging \
  --copy-environment-defaults --copy-secrets
```
