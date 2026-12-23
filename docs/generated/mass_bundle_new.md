---
id: mass_bundle_new.md
slug: /cli/commands/mass_bundle_new
title: Mass Bundle New
sidebar_label: Mass Bundle New
---
## mass bundle new

Create a new bundle from a template

### Synopsis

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


```
mass bundle new [flags]
```

### Options

```
  -c, --connections strings       Connections and names to add to the bundle - example: network=massdriver/vpc
  -d, --description string        Description of the new bundle
  -h, --help                      help for new
  -n, --name string               Name of the new bundle. Setting this along with --template-name will disable the interactive prompt.
  -o, --output-directory string   Directory to output the new bundle (default ".")
  -p, --params-directory string   Path with existing params to use - opentofu module directory or helm chart values.yaml
      --runtime string            Create an application that runs on this runtime (e.g. lambda@~1.2). Setting this along with --name will disable the interactive prompt.
  -t, --template-name string      Name of the bundle template to use. Setting this along with --name will disable the interactive prompt.
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass bundle](/cli/commands/mass_bundle)	 - Generate and publish bundles
