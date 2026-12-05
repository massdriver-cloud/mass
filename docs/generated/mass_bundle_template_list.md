---
id: mass_bundle_template_list.md
slug: /cli/commands/mass_bundle_template_list
title: Mass Bundle Template List
sidebar_label: Mass Bundle Template List
---
## mass bundle template list

List bundle templates

### Synopsis

# List Bundle Templates

Lists the templates in your templates path, set by `MASSDRIVER_TEMPLATES_PATH` or `templates_path` in your profile.

See [Bundle Templates](https://docs.massdriver.cloud/bundle-development/publishing/bundle-templates).

## Examples

```shell
mass bundle template list
```


```
mass bundle template list [flags]
```

### Options

```
  -h, --help            help for list
  -o, --output string   Output format (text, json) (default "text")
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass bundle template](/cli/commands/mass_bundle_template)	 - Application template development tools
