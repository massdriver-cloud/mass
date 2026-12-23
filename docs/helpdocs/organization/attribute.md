# Custom Attributes

A custom attribute is a key your organization declares, the scope it is set at, and the closed set of values it may take. Policies and grants match on attributes, so declare a key before you set it on projects, environments, components or repositories, or write a condition on it.

Values set at the project, environment or component scope cascade down to instances, deployments and resources. Repo-scoped attributes apply to OCI repositories. Keys are case-insensitive, and `md-*` keys are reserved for Massdriver's system attributes.

Managing custom attributes requires the `organization:manageCustomAttributes` action.

## Subcommands

- `list`: list the declared attributes
- `create`: declare an attribute
- `update`: replace an attribute's allowed values
- `delete`: delete an attribute

See `mass organization attribute <subcommand> --help` for details.
