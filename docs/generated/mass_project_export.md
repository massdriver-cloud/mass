---
id: mass_project_export.md
slug: /cli/commands/mass_project_export
title: Mass Project Export
sidebar_label: Mass Project Export
---
## mass project export

Export a project from Massdriver

### Synopsis

# Export Project Details

Exports a project to the local filesystem. This is useful for backups and migrations.

Data is exported into a directory named after the project ID, with a subdirectory per environment and, inside each, a subdirectory per instance named after its component. For example, `web` is written to:

```bash
web
├── prod
│   ├── app
│   │   ├── <data...>
│   └── db
│       ├── <data...>
└── staging
    ├── app
    │   ├── <data...>
    └── db
        ├── <data...>
```

For information about what will be exported for each environment, refer to the `mass environment export` command.
For information about what will be exported for each instance, refer to the `mass instance export` command.

## Usage

```bash
mass project export <project-slug>
```

## Examples

```bash
# Export the "web" project into web/
mass project export web
```


```
mass project export [project] [flags]
```

### Options

```
  -h, --help   help for export
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass project](/cli/commands/mass_project)	 - Project management
