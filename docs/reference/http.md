---
title: "Studio HTTP API"
sidebarTitle: "Studio HTTP"
description: "Inspect a local file, preview edits and save with conflict detection."
---

Run `isotopo serve scene.d2` on a trusted local machine. The default origin is `http://localhost:8731`. Keep this file editor on loopback. [Try a read-only request](/reference/examples).

`?` denotes query parameters. For `source`, send the raw source bytes. Use `format=yaml`, `json` or `d2` and `projection=iso` or `top`. For JSON send `Content-Type: application/json`. ZIP uploads need `Content-Type: application/zip` and `X-Isotopo-Import: pack`.

With a `.isotopo.json` project, wrap raw source requests in JSON with `source` and `previous` (the prior `layout_state`). Optional keys are `purpose`, `width` and `reflow`. Keep the same source format. A network inventory uses a separate server with just the network API.

## Source and preview

| Endpoint | Inputs | Result |
|---|---|---|
| `POST /api/privacy` | `X-Isotopo-Privacy` | Same-origin local Studio only. Use `status`, `open`, `enable` or `disable` to check the setting, register the first open or update [usage statistics](/privacy). No project body or ID. |
| `GET /api/ping` | — | Check that the server is listening. |
| `GET /api/source` | — | Read the current file and ETag. |
| `POST /api/render` | `source · ?format, projection` | Preview SVG and diagnostics in memory. |
| `POST /api/save` | `source · ?format` | Write to the bound file. Returns ok, path and bytes or layout_state. |

## Editing

| Endpoint | Inputs | Result |
|---|---|---|
| `POST /api/fields` | `source · ?kind, id, ci, uilang` | Read localized fields and appearance, or scopes for kind=scopes. |
| `POST /api/edit` | `source · ?kind, id, ci, f` | Apply URL-encoded JSON field changes in f. |
| `POST /api/move` | `source · ?kind, id, ids, ci, dwx, dwy, snap, wp, segment` | Move a node, waypoint or segment by world coordinates. |
| `POST /api/op` | `source · ?op, kind, id, ci` | Apply a structural edit. See the operation table. |
| `GET /api/appearances` | — | List built-in node appearances. |
| `POST /api/appearance` | `JSON source, appearance, previous` | Preview a node appearance with the current layout. |

## Cloud services and components

| Endpoint | Inputs | Result |
|---|---|---|
| `GET /api/services` | `?q, provider, category, official, offset` | Search in pages of 12. Use official=1 for official services. |
| `GET /api/cloud-templates` | — | List templates and IDs. |
| `POST /api/cloud-templates` | `source · ?id` | Insert a template and return source and ids. |
| `POST /api/service-audit` | `source` | Check service references in the diagram. |
| `POST /api/service-pack` | `ZIP · ?install` | Inspect pack metadata. Only install=1 persists the pack. |
| `POST /api/component` | `JSON source, group, component, label` | Extract a group or insert a component with an optional label. |

## Project files only

| Endpoint | Inputs | Result |
|---|---|---|
| `POST /api/requirements` | `source, previous, X-Requirements` | Check the submitted project against its inventory and preview safe link additions without saving. |
| `POST /api/project-delivery` | `If-Match` | Check and export the saved project to a sibling revision directory. |
| `POST /api/project-copy` | `JSON project, name` | Create a sibling project without rebinding the editor. |
| `POST /api/review` | `JSON before, after, expect · ?download` | Compare inline projects. Returns result and views. Request download=changes for the change archive. |
| `POST /api/bundle` | `JSON project, views, selection, note, approved` | Download the handoff archive for the selected views. |
| `POST /api/motion` | `JSON project, score, options, add, change, organize, revision, download` | Preview scenes, timeline and SVG or download an export. |

## Network inventory only

| Endpoint | Inputs | Result |
|---|---|---|
| `POST /api/network` | `JSON source, focus, failure, move` | Open a .network.yaml inventory to request a network drawing packet. |

## Operation arguments

Use `kind=node` with `id` or `kind=edge` with connector index `ci`. Repeat `part` for multiple parts. For segment dragging, supply `ci`, `segment`, `dwx` and `dwy` together and omit `wp` and `ids`.

| Value of `op` | Additional query keys |
|---|---|
| `add, delete, duplicate` | `kind, id, ci` |
| `add-edge` | `from, to, fanchor, tanchor, arrow` |
| `reparent` | `target` |
| `clone` | `part, reconnect` |
| `scope, arrange` | `part, action, label, color, scale` |
| `service` | `ref, centerX, centerY, parent, view` |

## Reading a response

A preview contains `svg`, `issues`, `model`, `routes`, `screenLabels`, `planLabels`, `layout_state` and `report`. A successful edit also includes updated source in `yaml`. Inspect it before saving. The `appearance` object accepts `node`, `preset`, `reset`, `fields`, `assembly`, `glb` and `name`.

Send the latest `ETag` as `If-Match` on save. A `412` means the file changed. Keep your draft and fetch the new source. Read error bodies as text. Use `/` for the editor, `/topology.svg` for the drawing and `/nodes/` for the node gallery.
