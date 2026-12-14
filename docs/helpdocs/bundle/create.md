# Create Bundle Repository

Creates an empty bundle repository in your organization's catalog. Create it before the first `mass bundle publish`. Share it with `mass repository grant create`.

## Examples

```bash
mass bundle create aws-aurora-postgres
mass bundle create aws-aurora-postgres -a owner=data,service=database
```
