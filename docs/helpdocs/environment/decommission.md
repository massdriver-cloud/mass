# Decommission Environment

Tears down every instance in an environment in reverse dependency order and keeps the empty environment. Delete it afterwards with `mass environment delete`.

It fails while the environment has decommission protection on.

## Examples

```bash
mass environment decommission ecomm-pr42 --follow
mass environment delete ecomm-pr42
```
