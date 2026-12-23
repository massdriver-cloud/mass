# Create a Custom Attribute

Declares a custom attribute. `--scope` is where it is set: `project`, `environment`, `component` or `repo`. `--values` is the closed set of values it may take, at least one. With `--required`, resources created at that scope must set it. Resources that already exist are not checked.

A key is 1 to 64 letters, digits and underscores, starting with a letter or underscore.

## Examples

```bash
# Tag each environment as a sandbox or not
mass organization attribute create sandbox --scope environment --values true,false

# Require an owning team on every new project
mass organization attribute create team --scope project --values ops,web,data --required
```
