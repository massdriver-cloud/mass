# Export Environment Details

Exports an environment to the local filesystem. This is useful for backups and migrations.

Data is exported into a directory named after the environment ID, with one subdirectory per instance named after its component. For example, `web-prod` is written to:

```bash
web-prod
├── app
│   ├── <data...>
└── db
    ├── <data...>
```

For information about what will be exported for each instance, refer to the `mass instance export` command.

## Usage

```bash
mass environment export <project-slug>-<environment-slug>
```

## Examples

```bash
# Export the "prod" environment in the "web" project into web-prod/
mass environment export web-prod
```
