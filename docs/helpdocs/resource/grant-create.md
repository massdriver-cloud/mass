# Create Resource Grant

Shares a resource with the environments whose attributes match, so they can use it. Name the recipients with `--condition` or `--conditions-file`, or share with every environment with `--all-environments`.

Grants cannot be changed. To change one, delete it and create a new one.

See [Share Resources with Environments](https://docs.massdriver.cloud/guides/share-resources).

## Examples

```bash
# Share with environments whose stage is dev or staging
mass resource grant create api-prod-database-connection \
  --condition stage=dev --condition stage=staging

# Share with environments that have any region (quote the *)
mass resource grant create api-prod-database-connection \
  --condition 'region=*'

# Share with every environment
mass resource grant create api-prod-database-connection --all-environments
```
