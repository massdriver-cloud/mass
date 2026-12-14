# Compare Deployments

Shows how two deployments' configuration differs: the bundle version and each changed param.

## Examples

```bash
mass deployment compare "$BEFORE_ID" "$AFTER_ID"
mass deployment compare "$BEFORE_ID" "$AFTER_ID" --all -o json
```
