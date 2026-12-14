# Publish a Bundle

Builds, lints, and publishes a bundle to your organization's catalog. Create its repository first with `mass bundle create`.

An application that sets `app.runtime` is published merged with the newest matching runtime. See [Runtimes and Applications](https://docs.massdriver.cloud/bundle-development/runtimes-and-applications) and [Bundle Versioning](https://docs.massdriver.cloud/bundle-development/publishing/versioning).

## Examples

```bash
# Publish the bundle in the current directory
mass bundle publish

# Publish a development release
mass bundle publish --development
```
