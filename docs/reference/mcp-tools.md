---
title: "MCP tool parameters"
sidebarTitle: "Tool parameters"
description: "Read the live input contract for each stdio tool."
---

These rows come from `tools/list`. A nested requirement applies inside its parent. An action can impose additional conditions. Send objects inline, including the project source. [See tool results](/agent/MCP) or [try a call](/reference/examples).

## iso_capabilities

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `category` | `string` | No | Service category |
| `limit` | `integer` | No | Page size · ≥ `1` · ≤ `100` |
| `official` | `boolean` | No | Only verified installed artwork |
| `offset` | `integer` | No | Number of records to skip · ≥ `0` |
| `provider` | `string` | No | Service namespace |
| `query` | `string` | No | Search by name, abbreviation or alias |
| `section` | `string` | No | Capability subset · `quickstart`, `full`, `services`, `official`, `templates`, `motion`, `icons`, `themes`, `shapes` |
| `template` | `string` | No | Template name, omit to list |

## iso_design

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `clone` | `string[]` | No | Group or sibling IDs to copy · items ≥ `1` |
| `component_label` | `string` | No | Name for this inserted group |
| `deliver` | `boolean` | No | Check a revision and update current.json on success |
| `dsl` | `string` | Yes | Inline source text, never a file path |
| `expected_graph` | `object` | No | Independent inventory for delivery |
| `expected_graph.edges` | `object[]` | Yes | Expected edges with endpoints, label and arrow |
| `expected_graph.nodes` | `object[]` | Yes | Expected nodes with IDs, parent, shape, label and icon |
| `export_component` | `string` | No | ID of the group to export |
| `format` | `string` | No | Source format, defaults to YAML for DSL input · `yaml`, `d2`, `json` |
| `insert_component` | `object` | No | Previously exported component |
| `insert_template` | `string` | No | Cloud template for a manually placed YAML scene · length ≥ `1` |
| `output_dir` | `string` | No | Destination on the server machine |
| `previous` | `object` | No | Last accepted layout_state |
| `previous.display_width` | `number` | No | Reading width in pixels · ≥ `160` · ≤ `10000` |
| `previous.positions` | `object` | Yes | Map of part IDs to layout positions |
| `previous.positions.*.d` | `number` | Yes | Depth |
| `previous.positions.*.h` | `number` | Yes | Height |
| `previous.positions.*.locked` | `boolean` | No | Keep placement fixed |
| `previous.positions.*.w` | `number` | Yes | Width |
| `previous.positions.*.x` | `number` | Yes | Position along this world axis |
| `previous.positions.*.y` | `number` | Yes | Position along this world axis |
| `previous.positions.*.z` | `number` | Yes | Position along this world axis |
| `previous.presentation` | `string` | No | Label layout · `compact`, `whole-words`, `reading-v1`, `reading-v2`, `reading-v3` |
| `previous.purpose` | `string` | No | Audience and layout defaults · `overview`, `explanation`, `deployment` |
| `previous.version` | `integer` | Yes | Layout state version · `1` |
| `previous_project` | `string` | No | Original project JSON text for a checked edit, in place of previous |
| `purpose` | `string` | No | Target reading context · `overview`, `explanation`, `deployment` |
| `readable` | `boolean` | No | Arrange automatic isometric parts for reading |
| `reading_views` | `boolean` | No | Include detail SVGs and coverage |
| `reconnect` | `integer[]` | No | Zero-based external edge indexes to copy with clone |
| `reflow` | `boolean` | No | Recompose unlocked nodes · default `false` |
| `repair_missing` | `boolean` | No | Restore only missing YAML links with unique evidence in the new revision |
| `requirements` | `object` | No | Sealed inventory or original brief with nodes and edges. With previous_project supply the changes only |
| `review_summary` | `string` | No | Add context under the review heading |
| `review_title` | `string` | No | Add a heading to a separate review SVG |
| `width` | `number` | No | Display width in pixels · ≥ `160` · ≤ `10000` |

## iso_evaluate

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `dsl` | `string` | Yes | Inline source text, never a file path |
| `format` | `string` | No | Source format, defaults to YAML for DSL input · `yaml`, `d2`, `json` |

## iso_motion

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `action` | `string` | Yes | Operation to perform · `validate`, `preview`, `edit`, `export`, `changes` |
| `artifact` | `string` | No | File to return · `diagram.motion.svg`, `diagram.svg`, `steps.txt`, `player.html`, `manifest.json` |
| `at_ms` | `integer` | No | Preview time in milliseconds · ≥ `0` |
| `baseline` | `object` | No | Original project object |
| `change` | `object` | No | Proposed hold edit |
| `change.hold_ms` | `integer` | Yes | New hold time in milliseconds · ≥ `0` |
| `change.step` | `integer` | Yes | Zero-based step index · ≥ `0` |
| `change.track` | `string` | Yes | Track identifier |
| `expect` | `object` | No | Approved comparison rules |
| `motion_sha256` | `string` | No | Validated score digest |
| `project` | `object` | Yes | Inline saved project |
| `project_sha256` | `string` | No | Validated project digest |
| `projection` | `string` | No | View projection · `iso`, `top` |
| `scene` | `string` | No | Scene identifier |
| `score` | `string` | No | Motion source text · length ≤ `262144` |

## iso_network

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `candidate` | `string` | No | Proposed network inventory, requires move · length ≥ `1` |
| `failure` | `string` | No | One device, cable, rack or domain failure · length ≥ `1` |
| `inventory` | `string` | Yes | Original inventory as YAML text · length ≥ `1` |
| `move` | `object` | No | One permitted cable move |
| `move.cable` | `string` | Yes | Cable identifier · length ≥ `1` |
| `move.from` | `string` | Yes | Original endpoint · length ≥ `1` |
| `move.to` | `string` | Yes | Proposed endpoint · length ≥ `1` |
| `trace` | `string` | No | Cable ID to follow through panels · length ≥ `1` |

## iso_node_appearance

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `action` | `string` | Yes | Operation to perform · `list`, `inspect`, `build`, `apply`, `reset` |
| `assembly` | `object` | No | Native parametric parts |
| `asset_file` | `string` | No | Saved asset JSON path |
| `brief` | `string` | No | Design intent for the custom recipe · length ≤ `4096` |
| `dsl` | `string` | No | Inline source text, never a file path |
| `format` | `string` | No | Source format, defaults to YAML for DSL input · `yaml`, `json`, `d2` |
| `name` | `string` | No | Asset name · length ≤ `256` |
| `node` | `string` | No | Target node ID |
| `output_dir` | `string` | No | Destination on the server machine |
| `preset` | `string` | No | Offline preset ID from list |
| `previous` | `object` | No | Last accepted layout_state |
| `recipe` | `string` | No | Custom model recipe · length ≤ `65536` |

## iso_preview

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `dsl` | `string` | Yes | Inline source text, never a file path |
| `format` | `string` | No | Source format, defaults to YAML for DSL input · `yaml`, `d2`, `json` |
| `output_dir` | `string` | No | Destination on the server machine |
| `projection` | `string` | No | View projection · `""`, `top` |
| `selectors` | `string[]` | Yes | Node IDs, groups or edge:N |

## iso_render

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `dsl` | `string` | Yes | Inline source text, never a file path |
| `format` | `string` | No | Source format, defaults to YAML for DSL input · `yaml`, `d2`, `json` |
| `output_dir` | `string` | No | Destination on the server machine |

## iso_repair

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `compose` | `boolean` | No | Enable bounded alignment repair |
| `dsl` | `string` | Yes | Inline source text, never a file path |
| `format` | `string` | No | Source format, defaults to YAML for DSL input · `yaml` · default `yaml` |

## iso_review

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `after` | `object` | Yes | Revised project object |
| `after.format` | `string` | No | Source format · `yaml`, `json`, `d2` |
| `after.layout_state` | `object` | Yes | Saved layout state |
| `after.source` | `string` | Yes | Full diagram source · length ≥ `1` |
| `after.version` | `integer` | Yes | Project format version · `1` |
| `before` | `object` | Yes | Original project object |
| `before.format` | `string` | No | Source format · `yaml`, `json`, `d2` |
| `before.layout_state` | `object` | Yes | Saved layout state |
| `before.source` | `string` | Yes | Full diagram source · length ≥ `1` |
| `before.version` | `integer` | Yes | Project format version · `1` |
| `expect` | `object` | No | Approved comparison rules |
| `expect.connections` | `object` | No | Allowed connector changes |
| `expect.connections.add` | `object[]` | No | Connections to add |
| `expect.connections.add[].from` | `string` | Yes | Source ID |
| `expect.connections.add[].to` | `string` | Yes | Destination ID |
| `expect.connections.remove` | `object[]` | No | Connections to remove |
| `expect.connections.remove[].from` | `string` | Yes | Source ID |
| `expect.connections.remove[].to` | `string` | Yes | Destination ID |
| `expect.nodes` | `object` | No | Allowed node changes |
| `expect.nodes.add` | `string[]` | No | New IDs |
| `expect.nodes.labels` | `object` | No | Expected labels by ID |
| `expect.nodes.remove` | `string[]` | No | Removed IDs |
| `expect.preserve` | `object` | No | Unchanged layout requirements |
| `expect.preserve.positions` | `boolean` | No | Keep existing positions · default `true` |
| `expect.preserve.routes` | `boolean` | No | Keep existing routes · default `true` |
| `expect.version` | `integer` | Yes | Policy version · `1` |

## iso_snapshot

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `dsl` | `string` | Yes | Inline source text, never a file path |
| `format` | `string` | No | Source format, defaults to YAML for DSL input · `yaml`, `d2`, `json` |
| `output_dir` | `string` | No | Destination on the server machine |

## iso_validate

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `dsl` | `string` | Yes | Inline source text, never a file path |
| `format` | `string` | No | Source format, defaults to YAML for DSL input · `yaml`, `d2`, `json` |

## iso_views

| Parameter | Type | Required | Meaning and constraints |
|---|---|---|---|
| `project` | `object` | Yes | Inline saved project |
| `views` | `string` | Yes | Version 1 audience definitions as YAML · length ≥ `1` |
