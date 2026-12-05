---
id: mass_resource-type_publish.md
slug: /cli/commands/mass_resource-type_publish
title: Mass Resource-Type Publish
sidebar_label: Mass Resource-Type Publish
---
## mass resource-type publish

Publish a resource type to Massdriver

### Synopsis

# Publish Resource Type

Publishes a resource type from its `massdriver.yaml` to your organization's catalog. Each `version` can be published once.

A raw JSON schema still publishes, but it is deprecated. Convert it with `mass resource-type convert`.

See [Crafting Custom Resource Types](https://docs.massdriver.cloud/guides/custom-resource-type) and [Bundle Versioning](https://docs.massdriver.cloud/bundle-development/publishing/versioning).

## Examples

```bash
# Publish the resource type in the current directory
mass resource-type publish

# Publish from another directory
mass resource-type publish ./my-resource-type

# Publish a development release
mass resource-type publish --development
```


```
mass resource-type publish [path] [flags]
```

### Options

```
  -d, --development   Publish the resource type as a development release.
  -h, --help          help for publish
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass resource-type](/cli/commands/mass_resource-type)	 - Resource type management
