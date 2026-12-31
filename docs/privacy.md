---
title: "Usage statistics and privacy"
description: "Turn reporting off for the CLI, MCP server and local Studio, inspect the fields and change the installation ID."
---

Run `isotopo telemetry disable` to turn off usage statistics for this OS account. You can also open **Privacy** in local Studio and switch off **Share usage statistics**. The CLI, MCP server and editor read the same setting before sending each event. You can keep working offline.

## Before the first run

Starting with v0.34.0, reporting defaults to **on** for a new configuration. The first supported command, MCP tool call or local Studio opening shows a notice and skips that event. Terminal notifications go to stderr, separate from command output and MCP messages. Some agent clients hide stderr.

For a private build or agent session, set `ISOTOPO_TELEMETRY=0` in the process environment before launching the tool. For an MCP client, include this field in the server configuration.

```json
{ "env": { "ISOTOPO_TELEMETRY": "0" } }
```

`DO_NOT_TRACK=1`, `DNT=1` and `CI=true` also suppress reporting without changing the saved preference. Studio respects the browser's DNT and Global Privacy Control headers for that browser. A browser signal does not turn off the CLI.

## Check or change the setting

| Command | Local effect |
| --- | --- |
| `isotopo telemetry status` | Show the saved preference, overrides and settings location. |
| `isotopo telemetry preview` | Show a sample with a zero ID. |
| `isotopo telemetry disable` | Save the off setting and remove the installation ID. |
| `isotopo telemetry enable` | Start reporting with a random ID if needed. |
| `isotopo telemetry reset` | Replace the ID only if reporting is enabled. |

These commands do not report usage. Turning reporting off stops future sends and retries. It cannot recall an in-flight request or erase previous events.

## Upgrading from v0.33

An existing valid ID stays in use. If the iso-topology configuration directory exists without a valid ID, reporting stays off. This includes older installations that removed the ID on opt-out. Invalid settings also keep reporting off.

Older versions could leave no record if you disabled reporting before ever enabling it. A missing configuration directory looks like a new installation, including after deleting the directory. Run `isotopo telemetry disable` before the first drawing command to save a persistent choice.

## What leaves the machine

Each event contains a random installation ID, interface, [operation category](https://github.com/NexusFox88/iso-topology/blob/main/cmd/internal/telemetry/events.json), outcome, release version, OS family and CPU architecture. Studio counts opening the editor and successful saves, including autosaves. Events with the same ID can be linked. Counts do not represent unique people.

Diagram content, prompts, arguments, file paths, raw errors and account details are excluded. The Go library, SDK bridge and exported diagrams send no usage events.

Cloudflare sees the connection IP. The relay sends the allowed fields to PostHog US with a placeholder IP, geolocation and person profiles disabled. A random event UUID deduplicates retries. CLI delivery uses a short-lived process with a 12-second limit and at most one retry. There is no resident agent or disk queue.
