# Build a Bundle

Validates `massdriver.yaml`, dereferences its schemas, and generates the IaC input declarations (such as `_massdriver_variables.tf`) for every step.

An application that sets `app.runtime` is merged with the newest matching runtime in `.massdriver/build/`. See [Runtimes and Applications](https://docs.massdriver.cloud/bundle-development/runtimes-and-applications).

A dependency with `cardinality: many` is declared as a map of resources keyed by resource ID, and a `one` dependency as a single object. Changing a dependency between the two changes its variable type, so the IaC must change with it. See [Cardinality](https://docs.massdriver.cloud/bundle-development/dependencies-resources/cardinality).

## Examples

```bash
mass bundle build
mass bundle build ./bundles/payments-api
```
