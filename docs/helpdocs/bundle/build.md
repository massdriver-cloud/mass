# Build a Bundle

Validates `massdriver.yaml`, dereferences its schemas, and generates the IaC input declarations (such as `_massdriver_variables.tf`) for every step.

An application that sets `app.runtime` is merged with the newest matching runtime in `.massdriver/build/`. See [Runtimes and Applications](https://docs.massdriver.cloud/bundle-development/runtimes-and-applications).

## Examples

```bash
mass bundle build
mass bundle build ./bundles/payments-api
```
