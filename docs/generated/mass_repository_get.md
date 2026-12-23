---
id: mass_repository_get.md
slug: /cli/commands/mass_repository_get
title: Mass Repository Get
sidebar_label: Mass Repository Get
---
## mass repository get

Get an OCI repository by name

### Synopsis

# Get Repository

Shows an OCI repository's details, its newest tags, and its release channels.

Tags are listed newest first. By default the 10 newest are shown; use
`--tags <n>` to show up to 100, or `--all` to page through every tag and
release channel.

## Examples

```bash
mass repository get aws-vpc
mass repository get aws-vpc --tags 50
mass repository get aws-vpc --all -o json
```


```
mass repository get <name> [flags]
```

### Options

```
      --all             Show every tag and release channel
  -h, --help            help for get
  -o, --output string   Output format (text or json) (default "text")
  -n, --tags int        Number of newest tags to show (1-100) (default 10)
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass repository](/cli/commands/mass_repository)	 - Manage OCI repositories (bundles and resource types)
