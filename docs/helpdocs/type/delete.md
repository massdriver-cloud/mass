# Delete Resource Type

Permanently deletes a resource type. It fails while any bundle or resource uses it, and needs administrator permissions.

## Examples

```bash
mass resource-type delete aws-s3
mass resource-type delete my-org/aws-s3 --force
```
