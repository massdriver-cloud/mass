# Dashboard

A live map of your organization in the terminal: environments, the resources they share, deployments, alarms, and stash widgets as they happen. Approve, reject, and redeploy from it, follow deployment logs, replay the audit log, and write up incidents.

Press `?` inside the dashboard for every key. `--tutorial` walks through the map on a made-up organization.

When the output is not a terminal, it prints the same data as tables.

See the [dashboard guide](https://docs.massdriver.cloud/guides/dashboard) for a tour, and the [reference](https://docs.massdriver.cloud/guides/dashboard/reference) for every key, theme, and the key bindings file.

## Examples

```shell
mass dashboard
mass dashboard --tutorial
mass dashboard --env ecomm-prod --depth 2
mass dashboard --watch --read-only
mass dashboard --theme radar --palette rain
mass dashboard \
  --playback incident-ecomm-prod-database-cpu-high-20261126-1402.json
mass dashboard | less
```
