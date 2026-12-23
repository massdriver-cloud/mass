# Export Project Details

Exports a project to the local filesystem. This is useful for backups and migrations.

Each instance is exported under the current directory as `<project>/<environment>/<component>`:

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
