---
id: mass_app_publish.md
slug: /cli/commands/mass_app_publish
title: Mass App Publish
sidebar_label: Mass App Publish
---
## mass app publish

Publish an application

### Synopsis

# Publish an Application

Publishes the application in the current directory. Same as `mass bundle publish`.

## Examples

```shell
mass app publish
mass app publish --development
```


```
mass app publish [path] [flags]
```

### Options

```
  -b, --bundle-directory string   Path to a directory containing a massdriver.yaml file. (default ".")
  -d, --development               Publish the bundle as a development release.
  -f, --fail-warnings             Fail on warnings from the linter
  -h, --help                      help for publish
  -s, --skip-lint                 Skip linting
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass app](/cli/commands/mass_app)	 - Create, wire, deploy, and promote applications
