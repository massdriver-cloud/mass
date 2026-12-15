# Publish a Bundle

Builds, lints, and publishes a bundle to your organization's catalog. Create its repository first with `mass bundle create`.

An application that sets `app.runtime` is published merged with the newest matching runtime. See [Runtimes and Applications](https://docs.massdriver.cloud/bundle-development/runtimes-and-applications) and [Bundle Versioning](https://docs.massdriver.cloud/bundle-development/publishing/versioning).

Changing a dependency's `cardinality` between `one` and `many` breaks the bundle's IaC and changes the connections of every instance that upgrades, so publish it as a new major version. Do not set `$md.copyable: true` on a `$md.enum` param that reads a `many` dependency: the copied resource ID does not exist in the target environment. See [Cardinality](https://docs.massdriver.cloud/bundle-development/dependencies-resources/cardinality).

## Examples

```bash
# Publish the bundle in the current directory
mass bundle publish

# Publish a development release
mass bundle publish --development
```
