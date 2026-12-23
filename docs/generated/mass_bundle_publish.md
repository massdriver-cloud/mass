---
id: mass_bundle_publish.md
slug: /cli/commands/mass_bundle_publish
title: Mass Bundle Publish
sidebar_label: Mass Bundle Publish
---
## mass bundle publish

Publish bundle to Massdriver's package manager

### Synopsis

# Publish a Bundle

Builds, lints, and publishes a bundle to your organization's catalog. Create its repository first with `mass bundle create`.

An application that sets `app.runtime` is published merged with the newest matching runtime. See [Runtimes and Applications](https://docs.massdriver.cloud/bundle-development/runtimes-and-applications) and [Bundle Versioning](https://docs.massdriver.cloud/bundle-development/publishing/versioning).

Changing a dependency's `cardinality` between `one` and `many` changes the bundle's IaC and the connections of every instance that upgrades, so publish it as a new major version. Do not set `$md.copyable: true` on a `$md.enum` param that reads a `many` dependency: the copied resource ID does not exist in the target environment. See [Cardinality](https://docs.massdriver.cloud/bundle-development/dependencies-resources/cardinality).

Hidden files, OpenTofu/Terraform state and `.tfvars` files are left out of the published bundle. To leave out more, list them in a `.mdignore` file next to `massdriver.yaml`, in `.gitignore` syntax. With a `.mdignore`, every other top-level file is published too. To publish one of these files anyway, name it there with a leading `!`, for example `!src/files/.bashrc`.

## Examples

```bash
# Publish the bundle in the current directory
mass bundle publish

# Publish a development release
mass bundle publish --development
```


```
mass bundle publish [path] [flags]
```

### Options

```
  -b, --bundle-directory string   Path to a directory containing a massdriver.yaml file. (default ".")
  -d, --development               Publish the bundle as a development release.
  -f, --fail-warnings             Fail on warnings from the linter
  -h, --help                      help for publish
  -s, --skip-lint                 Skip linting
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass bundle](/cli/commands/mass_bundle)	 - Generate and publish bundles
