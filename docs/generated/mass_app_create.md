---
id: mass_app_create.md
slug: /cli/commands/mass_app_create
title: Mass App Create
sidebar_label: Mass App Create
---
## mass app create

Write a massdriver.yaml for an application on a runtime

### Synopsis

# Create an Application

Writes a `massdriver.yaml` for an application that runs on a runtime. Same as `mass bundle new --name <name> --runtime <runtime>`.

The runtime supplies the infrastructure; the application declares its name, version, and dependencies.

## Examples

```shell
mass app create billing-api --runtime lambda@~1.2
mass app create billing-api --runtime ecs-service@~2 -c database=postgresql -o ./billing-api
```


```
mass app create <name> --runtime <runtime>@<constraint> [flags]
```

### Options

```
  -c, --connections strings       Dependencies and their resource types - example: database=postgresql
  -d, --description string        Description of the application
  -h, --help                      help for create
  -o, --output-directory string   Directory to write massdriver.yaml to (default ".")
      --runtime string            Runtime the application runs on (e.g. lambda@~1.2)
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass app](/cli/commands/mass_app)	 - Create, wire, deploy, and promote applications
