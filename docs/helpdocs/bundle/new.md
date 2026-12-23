# Create a New Bundle

Creates a bundle from a template. Run it with no flags to be prompted, or set `--name` and `--template-name` to skip the prompts.

With `--name` and `--runtime`, it writes an application that runs on a runtime instead of using a template. See [Runtimes and Applications](https://docs.massdriver.cloud/bundle-development/runtimes-and-applications).

Templates come from `MASSDRIVER_TEMPLATES_PATH`, or `templates_path` in your profile. List them with `mass bundle template list`.

See [Bundle Templates](https://docs.massdriver.cloud/bundle-development/publishing/bundle-templates).

## Examples

```shell
# Answer the prompts
mass bundle new

# Populate params from an existing OpenTofu module
mass bundle new -n foo -t opentofu -c network=massdriver/vpc \
  -p ./path/to/module

# Populate params from a Helm chart's values.yaml (pass the chart directory)
mass bundle new -n foo -t helm-chart -c network=massdriver/vpc \
  -p ./chart

# An application on a runtime
mass bundle new -n billing-api --runtime lambda@~1.2 -c database=postgresql
```
