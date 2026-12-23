---
id: mass_bundle_template.md
slug: /cli/commands/mass_bundle_template
title: Mass Bundle Template
sidebar_label: Mass Bundle Template
---
## mass bundle template

Application template development tools

### Synopsis

# Bundle Templates

Templates are boilerplate for extending the Massdriver platform with private infrastructure and applications. The boilerplates can be started with `mass bundle new` which will begin a questionnaire and interpolate your values into the boilerplate. From there you can customize the IaC in the src directory or UI in the massdriver.yaml file.

## Configuration

Templates are stored locally and configured via:

1. **Environment variable**: `MASSDRIVER_TEMPLATES_PATH`
2. **Config file**: `~/.config/massdriver/config.yaml` (per-profile)

### Config file example

```yaml
profiles:
  default:
    templates_path: /path/to/your/templates
```

## Available Commands

- `mass bundle template list` - List available templates in your configured templates directory

## Learn More

For more information on bundle templates, see the [Bundle Templates Guide](https://docs.massdriver.cloud/bundle-development/publishing/bundle-templates).


### Options

```
  -h, --help   help for template
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass bundle](/cli/commands/mass_bundle)	 - Generate and publish bundles
* [mass bundle template list](/cli/commands/mass_bundle_template_list)	 - List bundle templates
