---
id: mass_bundle_pull.md
slug: /cli/commands/mass_bundle_pull
title: Mass Bundle Pull
sidebar_label: Mass Bundle Pull
---
## mass bundle pull

Pull bundle from Massdriver to local directory

### Synopsis

# Pull Bundle

Pulls a published bundle from your organization's catalog into a local
directory.

## Usage

```bash
mass bundle pull <bundle-name>[@<version>] [flags]
```

The version can be an exact version (`1.2.0`), a release channel (`~1.2`,
`~1`, `~0.1+dev`), or `latest`. When omitted, the latest stable version is
pulled, or the newest development build if there is no stable release.
Massdriver resolves the version, so any published version can be pulled, not
only the newest ones.

## Examples

```bash
# Pull the latest version into a directory named after the bundle
mass bundle pull aws-vpc

# Pull a specific version into a specific directory
mass bundle pull aws-vpc@1.2.0 --directory ./out

# Pull the newest 1.x development build
mass bundle pull aws-vpc@~1+dev
```


```
mass bundle pull <bundle-name>[@<version>] [flags]
```

### Options

```
  -d, --directory string   Directory to output the bundle. Defaults to bundle name.
  -f, --force              Force pull even if the directory already exists. This will overwrite existing files.
  -h, --help               help for pull
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass bundle](/cli/commands/mass_bundle)	 - Generate and publish bundles
