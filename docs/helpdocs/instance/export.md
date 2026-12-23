# Export Instance Details

Exports an instance to the local filesystem. This is useful for backups and migrations.

Data is exported under the current directory as `<project>/<environment>/<component>`. For example, `web-prod-app` is written to `web/prod/app`. Project and environment exports use the same layout, so exports from any of the three commands combine into one tree.

```bash
web
└── prod
    └── app
        ├── artifact_<name>.json
        ├── bundle
        │   ├── <data...>
        ├── params.json
        ├── <path>.tfstate.json
```

The data which will be exported for each instance includes:
- **`artifact_<name>.json`**: Each resource for the deployed instance (if applicable)
- **`bundle`**: Directory containing deployed bundle version
- **`params.json`**: Current instance configuration
- **`<path>.tfstate.json`**: Terraform/OpenTofu state file for each step (if applicable)

Data will only be exported for instances in the **`PROVISIONED`** state. Data will NOT be exported for instances in the **`INITIALIZED`**, **`DECOMMISSIONED`** or **`FAILED`** state. Instances which are remote references will only download the resource files.

## Usage

```bash
mass instance export <project-slug>-<environment-slug>-<instance-slug>
```

## Examples

```bash
# Export the "app" instance in the "prod" environment of the "web" project into web/prod/app
mass instance export web-prod-app
```
