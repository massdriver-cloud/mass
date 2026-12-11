# List Resources

Lists the resources in your organization, both imported and provisioned.

## Examples

```bash
mass resource list
mass resource list --search database
mass resource list --type aws-iam-role --origin provisioned \
  --sort created_at --order desc
mass resource list --environment ecomm-staging -o json
```
