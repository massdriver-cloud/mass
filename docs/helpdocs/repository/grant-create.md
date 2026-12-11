# Create Repository Grant

Shares an OCI repository with the projects whose attributes match, so they can pull it. Name the recipients with `--condition` or `--conditions-file`, or share with every project with `--all-projects`.

Grants cannot be changed. To change one, delete it and create a new one.

See [Share Bundles with Projects](https://docs.massdriver.cloud/guides/share-bundles).

## Examples

```bash
# Share with projects whose team is platform or data
mass repository grant create aws-aurora-postgres \
  --condition team=platform --condition team=data

# Share with projects that have any region (quote the *)
mass repository grant create aws-aurora-postgres --condition 'region=*'

# Share with every project
mass repository grant create aws-aurora-postgres --all-projects
```
