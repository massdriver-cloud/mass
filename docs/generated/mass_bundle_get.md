---
id: mass_bundle_get.md
slug: /cli/commands/mass_bundle_get
title: Mass Bundle Get
sidebar_label: Mass Bundle Get
---
## mass bundle get

Get bundle information from Massdriver

### Synopsis

# Get Bundle

Shows a bundle's version, description, and source URL. Without a version, shows `latest`.

## Examples

```bash
mass bundle get aws-vpc
mass bundle get aws-vpc@1.0.0 -o json
```


```
mass bundle get <bundle-name>[@<version>] [flags]
```

### Options

```
  -h, --help            help for get
  -o, --output string   Output format (text or json) (default "text")
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass bundle](/cli/commands/mass_bundle)	 - Generate and publish bundles
