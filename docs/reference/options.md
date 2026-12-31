---
title: "Command-line options"
sidebarTitle: "CLI options"
description: "Find a flag by command, including options shared by several commands."
---

Start with the [command guide](/reference/cli) for positional inputs and exit codes. Uppercase words are placeholders. A flag without a value is a switch. Use `isotopo --help` for usage. Pass appearance options before the input path.

## General

| Option | Effect |
|---|---|
| `--version` | Print the installed version. |

## setup

| Option | Effect |
|---|---|
| `--config PATH` | Choose the client configuration file. |
| `--print` | Print the setup without modifying configuration. |
| `--list` | List supported clients. |

## studio

| Option | Effect |
|---|---|
| `--blank` | Start a new empty diagram. |
| `--background` | Leave Studio running after the command exits. |

## render · snapshot · preview · repair

| Option | Effect |
|---|---|
| `--layout ENGINE` | D2 layout, dagre (default) or elk. |
| `--projection VIEW` | Override the canvas projection with iso or top. |
| `--readable` | Fill missing label and padding settings for documentation. |
| `--theme NAME` | Apply a built-in theme beneath explicit styles. |
| `--repair` | Enable automatic projection repair (default). |
| `--no-repair` | Skip automatic projection repair. |
| `--report` | Write report.json alongside rendered output. |
| `--compose` | Also align nearby parts during repair. |
| `--write` | Persist repair results. Omit for a dry run. |

## capabilities

| Option | Effect |
|---|---|
| `--section KEY` | Choose quickstart, full (default), or icons, shapes and themes for a query. |
| `--query NAMES` | Look up up to 48 comma-separated names in the selected catalog. |

## design

| Option | Effect |
|---|---|
| `--seal-requirements` | Freeze the brief and inventory before drawing. For edits, pass the original project with --state. |
| `--requirements FILE` | With --deliver, compare the drawing to a frozen inventory and save the checks in requirements.json. |
| `--repair-missing` | Add uniquely evidenced links to the checked YAML copy. Requires --requirements. The input stays untouched. |
| `--state FILE` | Reuse the layout from layout-state.json or a saved .isotopo.json project. |
| `--extract-source` | Copy the editable source from a project to a new file. Existing files are protected. |
| `--purpose MODE` | Choose overview, explanation or deployment. |
| `--width PX` | Set the target reading width in pixels. |
| `--readable` | Use the reading layout for an automatic isometric scene. |
| `--deliver` | Check the saved project and export a local revision. |
| `--review-title TEXT` | With --deliver, include a separate review.svg with a heading. |
| `--review-summary TEXT` | Add context under --review-title. |
| `--expect-graph FILE` | With --deliver, compare with an independent graph JSON file. |
| `--reading-views` | Generate additional reading views. |
| `--reflow` | Recompute layout for this run. |
| `--clone IDS` | Clone the comma-separated node IDs. |
| `--reconnect INDEXES` | Redirect selected connections to the clone. |

## review

| Option | Effect |
|---|---|
| `--insert FROM NEW TO` | Check an insertion between two draw.io nodes. |
| `--json` | Write the comparison as JSON. |

## verify

| Option | Effect |
|---|---|
| `--expect FILE` | Read the expected changes from a rules file. |
| `--json` | Write the verdict as JSON. |

## bundle

| Option | Effect |
|---|---|
| `--png` | Include raster exports. |
| `--check` | Check the exported bundle. |
| `--views FILE` | Load named views from YAML. |
| `--from ID` | Start the selected path here. Pair with --to. |
| `--to ID` | End the selected path here. |
| `--edges INDEXES` | Select connectors by comma-separated index instead of a path. |
| `--note TEXT` | Include a note with the selection. |

## motion

| Option | Effect |
|---|---|
| `--expect FILE` | Check motion changes against a policy. |
| `--scene ID` | Limit the operation to one scene. |
| `--projection VIEW` | Select iso or top. |
| `--frames TIMES` | Select comma-separated frame times in milliseconds. |
| `--video FORMAT` | Export mp4 or gif. |
| `--size WxH` | Set the video dimensions in pixels. |
| `--fps RATE` | Set frames per second. |
| `--cover MS` | Pick the cover frame by time. |
| `--background COLOR` | Set the video background. Quote #RRGGBB in a shell. |
| `--captions` | Include captions in the export. |
| `--loop` | Request looping playback. |
| `--json` | Return machine-readable output. |

## appearance build · apply

| Option | Effect |
|---|---|
| `--node ID` | Target a node for apply. |
| `--preset NAME` | Choose a preset from appearance list. |
| `--assembly FILE` | Use a native assembly JSON file. |
| `--recipe FILE` | Build from a custom recipe. |
| `--brief TEXT` | Record intent alongside --recipe. |
| `--asset FILE` | Reuse a saved asset JSON file. |
| `--name NAME` | Name the asset (up to 256 bytes). |
| `--reset` | Restore the ordinary node shape. |
| `--output FILE` | Write to a file instead of stdout. |

## cloud

| Option | Effect |
|---|---|
| `--provider NAME` | Select the provider for search or index. |
| `--category NAME` | Filter search by category. |
| `--official` | Search official services. |
| `--limit N` | Return 1–100 services per search, default 20. |
| `--offset N` | Skip N matches, default 0. |
| `--version VERSION` | Record the indexed pack version. |
| `--source ORIGIN` | Record the upstream source of the pack. |
| `--license TERMS` | Record the usage terms for the pack. |
| `--portable` | Request a portable pack when indexing. |
| `--template NAME` | Insert a named template. |
| `--label NAME` | Set the inserted component label. |

## import jaeger

| Option | Effect |
|---|---|
| `--list` | List numbered requests with span and error counts. Use alone. |
| `--out DIR` | Write the offline report, SVGs and editable sheets to a new directory. |
| `--trace N` | Select a request in file order, starting at 1. Required for multiple requests. |
| `--aliases FILE` | Use approved display names from a private JSON map. The default masks service names. |
| `--mode NAME` | Use jaeger (default) for service hops or observed for cross-service parent and child spans. |

## network render

| Option | Effect |
|---|---|
| `--focus ID` | Focus on one inventory item. |
| `--failure KIND:ID` | Simulate a failure, for example device:sw1. |
| `--move ID FROM TO` | Preview moving one cable endpoint. |
| `--check` | Run network checks. |

## drift

| Option | Effect |
|---|---|
| `--kubernetes FILE` | Compare with a Kubernetes manifest. |
| `--terraform FILE` | Compare with Terraform show JSON. |

## Check every hop

Save the request and inventory in `requirements.yaml`. Freeze it before drawing so a missing hop cannot disappear from the checklist.

```yaml
brief: Scanner → Inbox → Archive
nodes:
  - {id: scan, label: Scanner}
  - {id: inbox, label: Inbox}
  - {id: archive, label: Archive}
edges:
  - {from: scan, to: inbox}
  - {from: inbox, to: archive}
```

```sh
isotopo design --seal-requirements requirements.yaml contract.json
isotopo design --deliver --requirements contract.json --repair-missing scene.yaml drawing
```

Use the same nodes in `scene.yaml`. The revision’s `requirements.json` distinguishes links independently identified in the brief from inventory assertions and inherited links. Omit `--repair-missing` to check only. For edits, pass `--state project.isotopo.json` to both commands. Supply the new brief and changes only, with deleted edges in `remove`. Projects retain hashes, roles, labels and relationships. The local inventory file contains the original request.
