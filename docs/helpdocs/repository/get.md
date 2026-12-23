# Get Repository

Shows an OCI repository's details, its newest tags, and its release channels.

Tags are listed newest first. By default the 10 newest are shown; use
`--tags <n>` to show up to 100, or `--all` to page through every tag and
release channel.

## Examples

```bash
mass repository get aws-vpc
mass repository get aws-vpc --tags 50
mass repository get aws-vpc --all -o json
```
