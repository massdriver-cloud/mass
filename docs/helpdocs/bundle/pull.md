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
