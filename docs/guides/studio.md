---
title: "Studio"
description: "Edit diagrams in a local browser workbench with live source and canvas interactions."
---

For a complete example, [create and revise a service diagram with an agent](/guides/ai-architecture-diagram-workflow), then [keep manual layout edits across revisions](/guides/preserve-diagram-layout).


Studio is the local workbench opened by `isotopo serve`. The canvas is the main
workspace; a docked inspector holds **Properties** and **Source** tabs. Exported
`topology.html` files provide a static preview with editing features that require
a running server disabled.

```bash
isotopo serve path/to/input.yaml     # → http://localhost:8731
ISOTOPO_PORT=9000 isotopo serve …    # pick a port
```

![Studio showing an AI platform, docked node properties, and the command bar](../assets/studio.png)

## Find the right control

- The header identifies the bound file and separates automatic file-save status from
  render status. Open the **file-name menu → Save now** to trigger a write manually;
  **Retry save** appears beside a failed save.
- The command bar holds **Add node**, **Undo / Redo**, **Inspector** and **Export**.
  Beside the editing commands, **View** shows both **2.5D Isometric** and **Top view**,
  with the active view selected. The bottom bar keeps **Snap**, fit and zoom.
- **Properties** edits the selected object. **Node ID** identifies it in the source;
  **Display name** is its visible label. **More settings** opens all existing fields
  and node appearance controls.
- **Nodes** searches by name or ID and focuses the selected node on the canvas.
  **Open node pages** retains the separate node browser.
- **Source** contains the source editor, automatic rendering and composition controls.
  `⌘/Ctrl+E` opens Source, or closes it when already visible. Switching tabs preserves
  source and selection; merely hovering a node does not switch tabs.
- **Issues** lists the actual messages. **Locate object** selects a known node or
  connection; **View source** opens the affected source line. Document-level issues
  provide source navigation without guessing an object. The bottom issue count opens
  the same list, and errors reveal it automatically.
- **Export** downloads the current canvas as SVG/PNG, the source, or a portable project.
  **Original SVG** opens the SVG supplied by the server, separately from the current
  canvas download. Gesture instructions remain available in **Shortcuts**.

On narrow screens the inspector sits below the canvas. Tabs support arrow-key
navigation. Closing the inspector removes its controls from keyboard navigation.

## Select and adjust an object

Click a node to keep its label, size and position controls open. The inspector
identifies the selected object and groups fields under **Label**, **Dimensions**
and **Position**; connections use **Label**, **Stroke** and **Connection**. Set **Width**, **Depth**,
**Height**, or relative **Offset X/Y/Z**. Fields update automatically after a 300 ms
pause; Enter or leaving a changed field submits immediately. Pending and updating
states remain visible until the drawing is accepted. Invalid edits stay in the
field with a retry/discard action, leaving the accepted drawing intact. Export
waits for the property edit and refuses invalid drafts. Drag the node itself
to move it on the canvas. Click a connection to edit its line width and **From → To**
endpoints; its available segment handles remain visible after the pointer leaves.
Drag a segment handle to adjust the route. **More settings** opens the complete
property editor. Accepted edits support undo/redo and preserve source comments.

Dimensions and offsets use **diagram units**, the logical coordinates before
projection, rather than screen pixels. Connection width uses **SVG px** and scales
with the view. **Ratio: on** changes width, depth and height together in one undoable
edit; it is off by default. Advanced settings retain their explicit **Update**
button so a multi-field or model change can be reviewed as one operation.

Drag empty canvas to pan. **Shift + drag** adds nodes inside a selection rectangle;
**Shift + click** adds or removes an individual node. Hold **Space** or **Alt**, or
use the middle mouse button, to pan even when starting over an object. A pan keeps
your selection; click empty canvas or press **Escape** to clear it. Scroll to zoom.


## Keep automatic layout through edits

For a new architecture, create a portable project and open it in Studio:

```bash
isotopo design architecture.yaml out
isotopo serve out/project.isotopo.json
```

You can also open a `.isotopo.json` downloaded from the browser playground.
The source editor shows your architecture, while the project separately retains
positions and locks. Dragging a node locks its new position without writing
coordinates for unrelated nodes into the source. Undo/redo restores both parts
of the project. Adding or duplicating a node retains the existing composition
and uses the measured node family for the new object.

**Recompose** explores a fresh composition for unlocked nodes; explicitly authored
positions and saved locks still win. The 2.5D / Top view toggle only changes the preview.
**Project** downloads source and layout together. **Source** downloads only the
architecture. SVG/PNG and Project exports wait for the source and displayed
layout to agree, so invalid source cannot be exported as a new successful drawing.

Project autosave writes the source/state pair atomically after an accepted render;
invalid source leaves the previous file intact. A project can contain YAML, JSON
or D2 source; YAML supports the complete canvas editing workflow. As with ordinary
source files, this is local file synchronization, not multi-writer collaboration.

For a saved project that explicitly uses model appearances, ordinary edits keep
its established composition and run local placement checks for new or resized
nodes. They do not search whole-scene layout alternatives on every edit.
Use **Recompose** when you want that broader search. A local edit renders and
checks the complete result. If it adds no visual defects, the established model
composition is retained; otherwise local placement repair still runs. Ordinary
node layout and styling defaults are unchanged.

The selection panel shows **Updating…** until the accepted drawing is ready.
Canvas panning and drag previews respond directly to pointer movement. Larger
projects, new collisions and **Recompose** can take longer than a simple property
edit; wait for the rendered and saved indicators before closing the page.

## Choose a node appearance

If a model cannot be rendered (for example, its geometry exceeds the render
budget), Studio rejects the update and reports the affected node and reason.
It does not accept a partial diagram with that node missing.

In local Studio, double-click a node and open **Node appearance**. Choose a
built-in model, or use **Import GLB model** for a self-contained static model
(up to 8 MiB). Press **Update** to apply the appearance together with any other
property edits. An invalid model leaves the previous diagram intact.

The model resource is embedded in the diagram source and travels with a
portable project. Reopening and rendering saved models work offline. Undo/redo
restores the corresponding appearance; **Use basic shape** restores the node's
ordinary shape without deleting resources used by other nodes. Labels and
connections remain diagram elements rather than text or arrows baked into a model.
Appearance selection supports YAML, JSON and D2 atomic nodes. Containers keep
their ordinary group rendering. In D2, the dialog offers appearance operations;
edit architecture labels and relationships in the D2 source editor. Resources
are stored in a leading D2 comment, leaving the authored architecture unchanged.
Keep that comment when copying the complete source; other D2 tools ignore the
resources and show the basic shapes.

For a custom shape, use **Describe a custom shape** and copy the request to
an Agent connected to iso-topology. The Agent handles the modeling recipe through
`iso_node_appearance`; Studio does not call an AI provider from this text field.
You do not need to install or learn a separate modeling application.

Newly generated shapes keep their modeling recipe and original description with
the saved resource. The Agent can use `iso_node_appearance` with `action: inspect`
to read that recipe, the selected node, its group and connected neighbors before
redesigning it. Imported GLB files and older projects remain usable even without
a recipe. Opening, inspecting and rendering a saved project do not regenerate
models. Ordinary node styles remain unchanged until you explicitly apply a model.

### Creating a custom shape in the browser playground

Select a component and expand **Node appearance**. Describe the shape and use
**Copy request for Agent**. The request includes the selected node and current
architecture; paste it into your Agent and ask it to return the design JSON file.
Choose **Open design from Agent**, review its name and description, then choose
**Generate and apply**. Opening the design alone does not modify the diagram.
The playground constructs the actual geometry in a local worker; it does not
send the description to an AI provider or select a fixed model for you.

First use downloads a pinned, integrity-checked modeling runtime. Generation can
be cancelled. Changing source or selecting another component cancels a pending
generation; an old result cannot overwrite the new revision. Invalid designs or
failed renders retain the accepted diagram. **Use basic shape** removes the
selected appearance; Undo restores it. Save a project to keep the generated
geometry, editable design and layout together. Reopening it needs no generation.

The same offline preset can be applied from the command line:

```bash
isotopo appearance list
isotopo appearance apply --node api --preset gateway --output styled.yaml architecture.yaml
isotopo design styled.yaml out
```

Imported models must contain their own geometry and solid materials. External
resources, textures, transparency and animation are rejected. Model bodies are
rasterized within the SVG; labels and connectors remain vector elements.

## Reading the save indicator

The header separates file persistence from rendering. **Auto-saved to file** means the
bound source is synchronized; **Unsaved changes** and **Saving…** describe pending
writes. **Not saved** means the write failed or the server rejected the source;
hover the indicator for the reason. A successful render alone does not prove the
source was saved. Static previews and an unreachable renderer are labeled separately.

The inspector opens on a first desktop visit and remembers whether it is open. On
narrow screens it sits below the canvas. Help and property dialogs support Tab,
Shift+Tab, and Escape, and return focus to the control that opened them.

## Before you edit

**When serving a plain source file, Studio automatically saves parseable, nonempty source changes to the bound file.** Keep a source copy or Git commit before experimenting. The Auto checkbox controls rendering, not saving. A document can parse and save while still having validation issues.

Use YAML for the complete direct-manipulation workflow. D2 and JSON can be edited as source and previewed; do not assume every YAML text-edit operation supports those formats. See [format selection](./choose-format.md).

For a plain source file, the first drag in an automatically arranged scope can freeze positions into explicit offsets. A `.isotopo.json` project keeps automatic layout and drag locks in separate state. Undo restores the preceding source. [Source and layout](../concepts/source-and-layout.md) explains this transition and external-file synchronization.

## Why it exists

iso-topology is agent-first: most diagrams here are *written by a
coding agent* against the DSL contract. But the loop only closes when
a human can look at the result, point at a node, and say "make this
one violet". Studio is that pointing device. It grew out of three
design positions:

1. **Accepted source is the persistent document.** In `serve` mode,
   accepted edits auto-save to the bound local file; external file changes
   reload in the editor. A segment-drag preview does not change the editor
   source, disk file or undo history. Static `topology.html` keeps a local
   draft and requires a running server for direct manipulation.
2. **Source and canvas are the same thing seen twice.** Hover a node
   or edge → its YAML block highlights and scrolls into view. Click it
   → the highlight pins (click again, or the empty canvas, to unpin).
   Put the caret inside a block → the node is outlined. Click a validation
   error → the offending line flashes. If you can see it, you can find
   it — in either direction.
3. **Local-first, zero cloud.** Studio is a single self-contained HTML
   page served by the same static binary that renders your diagrams.
   No accounts, no telemetry, no build step.

## Direct manipulation

Studio is not just a viewer — you can lay the diagram out and restyle
it by hand, drawio-style, and source-editing gestures preserve YAML comments and formatting. In project mode, position-only drags update layout state; other edits update the source and re-render.

### Move a node

Drag any node. The cursor reads `move` (4-way) on hover and `grabbing`
while dragging; connectors docked to that node **follow it live** so
the line never lags behind the gesture. On release the node lands
exactly under the cursor.

The **first** manual drag freezes the scene into explicit coordinates
and drops auto-layout — the drawio model. From then on the engine
never re-decides positions: every node sits where you put it, and you
own the layout. (Until that first drag, the diagram is whatever the
layout engine produced.)

### Connect specific ports

Hover a node to reveal its connection ports. Drag a port to another node;
the target ports appear and the preview snaps to the nearest one. Release
to create the connection. The selected displayed instance is retained,
including an upper stack replica, and one undo removes the new edge.

These gestures write explicit `port-left`, `port-back`, `port-right`, or
`port-front` references with `orthogonal2` routing. They work in isometric
and plan views; switching projection keeps the source reference. Fixed
ports use the body contour in isometric view and footprint sides in plan
view. Dashed port outlines mark the approximate array/rack envelope.
Text-only parts retain legacy anchor behavior. Existing authored face
anchors are not rewritten. Plan connection creation is supported; plan
segment dragging is still pending.

### Move an edge — one segment at a time

In isometric view, drag a visible segment or its circular handle. Horizontal
legs move along their perpendicular world axis; vertical risers move in the
XY plane. Heights and docked endpoints are preserved. Dragging an endpoint
leg retains a short lead at the port. The saved `waypoints3d` field records
absolute world coordinates, and subsequent edits preserve this 3-D intent.

The server computes the complete preview. Release commits that exact result
and creates one undo step; requests are coalesced so a late response cannot
replace a newer preview. Escape, switching projection, changing the source,
or losing window focus cancels the gesture. A failed request preserves the
source and both undo and redo histories. Preview requests do not save files;
the normal `serve` auto-save follows a successful commit.

A transparent hit corridor keeps thin lines easy to grab without changing
their visible width; it stays in the line’s painter layer. Handles appear
only on mapped, uncovered portions of the actual path.
Ambiguous projected overlaps are not independently editable. At a crossing or
an equally close pair of segments, move the pointer along the intended segment
until it is distinct; zooming in also helps separate close paths. Handles only
appear where their own midpoint identifies a unique visible segment. Clipped
away portions do not block editing the remaining path. A stale diagram
must be rendered before editing its segments. Curved/straight edges retain
bend editing, and plan segment dragging remains pending. Manual corners can
still route through a body; this gesture does not promise obstacle avoidance.

### Cursors & affordances

| Cursor / cue | Meaning |
|---|---|
| open hand (`grab`) | empty canvas — drag to pan |
| 4-way (`move`) + outline | over a movable node or edge |
| closed hand (`grabbing`) | a drag is in progress |

Toggle **Snap** in the toolbar to round dragged nodes to the grid (one
cell). Every structural edit — drag, detail edit, add/duplicate/delete —
is undoable with **⌘Z** / **⌘⇧Z** (when focus isn't in the editor).

## Right-click menu

Right-click an element for a context menu:

- **node** → Edit details · Duplicate (clone with a fresh id) · Delete
  (also removes its connectors and frees any sibling `place:`d against it)
- **container** (a group/lane with nested parts) → Edit details only.
  Duplicate/Delete are hidden: cloning would collide the children's ids,
  and deleting would wipe the whole lane. Edit those in the YAML pane.
- **edge** → Edit details · Delete
- **empty canvas** → ＋ Add node (a default rectangle) · Edit details
  (the canvas background/grid)

The same guards hold server-side (`ApplyOp` refuses a container
duplicate/delete), so embedders get them too.

**Drag a node between groups.** Dropping a node onto a group's slab moves it
INTO that group; dropping it on the bare canvas moves it OUT to the scene root.
The re-home rewrites the DSL hierarchy and drops the node's old offset so the
new parent lays it out — an in-group nudge (same parent) is unaffected.

## Edit details

**Edit details** — double-click an element (or right-click → Edit
details) — opens a modal of its visually-relevant
properties. Change them, hit **Update**, and both the canvas and the
YAML update for that element only.

The form is **schema-driven**: each editable DSL key is declared once
with an English label, a one-line description, an input type, and the
raw dotted key (shown in muted monospace beside the label, so the
friendly field stays anchored to the source). Highlights:

- **Tabbed, master-detail layout** — fields are grouped and split into
  tabs down the left rail; the selected tab's fields show on the right,
  so you see one small group at a time instead of one long scroll. A
  node's tabs read *Content* → *Size* → *Position* → *Layout*
  (containers only) → *Fill* → *Gradients* → *Border* → *Label* →
  *Effects*. Switching tabs **keeps unsaved edits** in the others —
  **Update** writes every change across all tabs at once.
- **Shape-aware sections** — the colour groups depend on what the shape
  can render: the box family gets *Fill — faces* (top/left/right) plus
  per-face *Gradients*; a flat *text* node gets only its label; a
  *boundary* gets its dashed border; containers (group/composite) gain a
  *Layout — children* group (mode / gap / columns).
- **Empty fields show their effective value, not a bare blank** — an
  unset field is hinted with what the canvas actually uses, so it never
  reads as "missing". The verb tells you where the value comes from:
  `inherits …` (a colour/size/weight from a preset or the theme),
  `auto …` (a width/depth the layout solver computed for a container),
  or `default …` (a connector's built-in routing/stroke). The editable
  value stays empty, so an untouched field keeps deferring; type a value
  to override. Fields that are genuinely *off* (no glow, no pattern,
  opacity 1) stay blank with no hint — empty there means empty.
- **Icon color** — a tint picker for `iso://` glyph and logo icons
  (the color lives in the ref suffix, e.g. `iso://glyph/cpu/7C3AED`;
  the picker writes it for you, blank reverts to default ink). It is
  a no-op for image-URL / local-file icons, which carry their own
  colors.
- **Illustrated choices** — enums render as tiles with a glyph, not bare
  words: node **shape** (cube / cylinder / circle / cloud / person /
  hexprism / octprism / …), canvas **grid** (iso / dots / hatch / solid),
  edge **arrowhead**, **routing** (orthogonal / straight / bezier), and
  edge **line style** (solid / dashed / dotted).
- **Colors** get a native picker plus a free-text field (any CSS color).
- **Icon** takes an `iso://…` ref, an image URL, or a local file via
  **Browse…** — the picked file is embedded as a data URI so it renders
  on the canvas and exports standalone. A local file *path* in the YAML
  is also inlined at render time.

Editing the canvas covers the whole image: **Fill color**, **Grid
pattern**, **Grid color**, **Grid step**, **Padding** (it creates the
`canvas:` block if your file doesn't have one yet).

## The rest of the surface

| Area | What it does |
|---|---|
| **Canvas** | Scroll to zoom, drag to pan, double-click resets, `⌘0` fits. The backdrop tints itself after `canvas.background`. Zoom controls bottom-right. |
| **Editor** | Syntax-highlighted YAML over a line-number gutter. Tab indents. Drag-resizable splitter (remembers its width). |
| **Render** | `Auto` re-renders (debounced) as you type; `⌘↵` forces it. A failed edit keeps the last good render with a "showing last good render" badge — the canvas never goes blank. |
| **View toggle** | **◳ Iso / ◰ Plan** — flip between the 2.5D isometric view and a flat top-down **plan view** (footprints + orthogonal edges) to read the layout/flow. Preview-only: it sends `?projection=top` on the render round-trip and never rewrites your source. (Persist it with `canvas.projection: top`.) |
| **Status** | One indicator, top-right: `Rendered HH:MM:SS` (green) stamps the last successful render so you can see how current the canvas is; `Render failed` (red) when the source has errors; `Offline` when the renderer is unreachable (re-checked every 5 s, so it re-enables itself when `isotopo serve` is back). |
| **Issues** | Validation problems under the editor with did-you-mean suggestions. Click one to jump to (and flash) the line. |
| **Export** | `↓ SVG` / `↓ PNG` (2×) / `↓ YAML` — capture exactly what the canvas shows (unsaved edits included). |
| **Browse nodes** | Per-part gallery — every node as a standalone SVG/YAML fragment, served live from the current file. |

Keyboard map lives behind `?` (or the "all shortcuts" footer link).

## Static degradation

`isotopo render out/` writes the same page as `out/topology.html`.
Opened as a file it keeps everything except live operations — the
status reads "Static file" and Render/move/edit are disabled until you
point `isotopo serve` at the source. Exports still work.

## Endpoints (for tooling)

| Route | Meaning |
|---|---|
| `GET /` | Studio, freshly rendered from the file on disk |
| `GET /topology.svg` | current render of the file on disk |
| `GET /nodes/_index.html`, `/nodes/<id>.svg\|.yaml\|.html` | per-part gallery |
| `POST /api/render?format=yaml` | render the posted source; returns `{"svg","issues","model","routes","screenLabels"}` |
| `POST /api/move?kind=node\|edge&…` | text-edit a node offset / edge route in the posted source; add `segment=<index>` for a 3-D segment delta; returns `{"yaml","svg","issues","model","routes","screenLabels"}` |
| `POST /api/fields?kind=node\|edge\|canvas&…` | the detail-editor schema for an element, with current values |
| `POST /api/edit?kind=…&f=<json>` | apply detail-editor changes to the posted source; returns `{"yaml","svg","issues","model","routes","screenLabels"}` |
| `POST /api/op?op=add\|delete\|duplicate\|reparent&kind=node\|edge&…` | structural ops (add / delete / duplicate; `reparent&id=&target=` moves a node into a group or to root); returns `{"yaml","svg","issues","model","routes","screenLabels"}` |
| `GET /api/ping` | health |

`screenLabels` comes from the same emission as `svg`; its record fields follow
the [emitted scene contract](../reference/api.md#consume-the-emitted-scene).
Studio uses the recorded pointer rectangles for bound-font label selection,
applying each group's current screen transform so zoom, pan and live drag
remain aligned. It caches the identity mapping per committed SVG. Unknown
fonts, older servers and mismatched records retain the browser geometry
fallback. An empty array means that this render has no isometric screen-label
layer; switching projection clears prior records.

The edit endpoints listed above do comment-preserving text surgery on the YAML
you POST and leave the file on disk untouched. They are a thin HTTP layer over
the stateless Go edit contract (`ApplyOp` / `EditOp` / `RenderSource`):
an embedder building a non-HTTP UI (desktop, WASM) can call those
directly instead of re-serializing JSON — see the **[API reference](../reference/api.md#direct-manipulation-editing-for-embedders)**.

Studio separately uses `POST /api/save` to persist its current source, including
automatic saving after a successful UI edit. Calling a render/edit endpoint
alone does not invoke that save path.

For a `.isotopo.json` project, POST bodies are JSON envelopes containing
`source`, `previous` (the accepted layout state), optional `reflow`, and `width`.
Responses include `layout_state` and the canonical design `report` alongside
`svg`, interaction geometry and issues. `/api/source` returns the full project.
The shared Go edit entry point is `ApplyDesignOpText`; `DesignResult.Preview`
projects the selected geometry, and `DesignResult.Fields` exposes its effective
style and measured dimensions. Every preview remains read-only with respect to
the file. Only `/api/save` persists the pair.

## How it's built

The page is assembled at compile time from three embedded assets, so
the binary stays single-file while the front-end is ordinary, lintable
code:

```
studio/studio.html   page shell ({{CSS}}/{{JS}} + data placeholders)
studio/studio.css    all styles
studio/studio.js     all behaviour (zoom/pan, render, code mapping,
                     drag-to-edit, detail editor, context menu)
output.go            //go:embed + a two-pass replacer → the final page
```

## How it's tested

`tools/viewer-test/cdp_test.py` drives headless Chrome over CDP and
asserts the surface end-to-end. Run it whenever the `studio/` assets or
the serve handlers change:

```bash
python3 tools/viewer-test/cdp_test.py
```

[简体中文](/zh/guides/studio)

<link rel="alternate" hrefLang="en" href="https://iso-topology.mintlify.site/guides/studio" />
<link rel="alternate" hrefLang="zh" href="https://iso-topology.mintlify.site/zh/guides/studio" />
