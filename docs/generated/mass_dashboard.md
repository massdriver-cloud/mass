---
id: mass_dashboard.md
slug: /cli/commands/mass_dashboard
title: Mass Dashboard
sidebar_label: Mass Dashboard
---
## mass dashboard

Watch your environments, alarms, and runtimes live

### Synopsis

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


```
mass dashboard [flags]
```

### Options

```
      --depth int          How many hops from the focus to read (default 1)
      --env string         Environment to center on, by id; the most recently deployed one when left out
      --events duration    How often to read new activity from the audit log; 0 turns the live ticker off (default 5s)
      --flashes string     What rises over an environment where something happens: emoji, words, off (default "emoji")
  -h, --help               help for dashboard
      --keys string        Key bindings file; the default is $XDG_CONFIG_HOME/massdriver/dashboard.yaml, or ~/.config/massdriver/dashboard.yaml without XDG_CONFIG_HOME, when it exists
      --palette string     Colors and backdrop: night, blueprint, rain (default "night")
      --playback string    Replay an incident recording written with w, offline
      --read-only          Turn off approving, rejecting, and deploying
      --refresh duration   How often to re-read the status, deployments, and alarms of the instances in view, unless every environment in view streams; 0 re-reads them only when the audit log shows a change (default 30s)
      --render string      How the map's dots are drawn: braille dots, or solid blocks for terminals that draw block characters themselves, such as Ghostty (default "braille")
      --stash duration     How often to read the stash when it cannot be streamed, as when the profile signs in without a personal access token or while a stream reconnects; 0 reads it with each refresh (default 3s)
      --theme string       How the map is drawn: constellation, metro, radar, plain (default "constellation")
      --tutorial           Walk through what the map shows, offline, on a made-up organization of its own; cannot be combined with --theme, --watch, --read-only, --env, --depth, or --playback
      --watch              Jump to any alarm that starts firing in view while the dashboard is open, and send a desktop notification
```

### Options inherited from parent commands

```
      --profile string   Configuration profile to use (overrides MASSDRIVER_PROFILE and the active profile)
```

### SEE ALSO

* [mass](/cli/commands/mass)	 - Massdriver Cloud CLI
