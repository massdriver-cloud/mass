# Abort a Deployment

Marks a `PENDING`, `APPROVED`, or `RUNNING` deployment `ABORTED`. A running provisioner is not stopped, and any changes it already made stay in place.

To discard a `PROPOSED` deployment, use `mass deployment reject`.

## Examples

```shell
mass deployment abort 12345678-1234-1234-1234-123456789012
```
