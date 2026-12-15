---
id: mass_bundle_build.md
slug: /cli/commands/mass_bundle_build
title: Mass Bundle Build
sidebar_label: Mass Bundle Build
---
## mass bundle build

Build schemas and generate IaC files from massdriver.yaml file

### Synopsis

# Build a Bundle

Validates `massdriver.yaml`, dereferences its schemas, and generates the IaC input declarations (such as `_massdriver_variables.tf`) for every step.

An application that sets `app.runtime` is merged with the newest matching runtime in `.massdriver/build/`. See [Runtimes and Applications](https://docs.massdriver.cloud/bundle-development/runtimes-and-applications).

A dependency with `cardinality: many` is declared as a map of resources keyed by resource ID, and a `one` dependency as a single object. Changing a dependency between the two changes its variable type, so the IaC must change with it. See [Cardinality](https://docs.massdriver.cloud/bundle-development/dependencies-resources/cardinality).

## Examples

```bash
mass bundle build
mass bundle build ./bundles/payments-api
```


```
mass bundle build [path] [flags]
```

### Options

```
  -b, --bundle-directory string   Path to a directory containing a massdriver.yaml file. (default ".")
  -h, --help                      help for build
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass bundle](/cli/commands/mass_bundle)	 - Generate and publish bundles
