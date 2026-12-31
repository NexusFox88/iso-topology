---
title: "Edit a diagram in Studio"
sidebarTitle: "Studio"
description: "Open a local project, change a label, drag a node and check what Studio saves to disk."
---

Already have the project open in your editor? [Check a draft in VS Code](/integrations/vscode) before opening the saved file in Studio.

Download the [label printer project](/assets/claude-code/start.isotopo.json). With Node.js and npm installed, open a terminal in your downloads folder and run

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio start.isotopo.json
```

Open the local URL printed in the terminal. Select the yellow **Renderer** and change **Display name** to **Label maker**. Drag **Operator** on the left. Wait for the saved indicator in the header and reload to check both changes.

![Studio with the label printer on the left and the inspector on the right](/assets/claude-code/studio.png)

[Watch the 27-second edit](/assets/claude-code/flow.mp4) · [Start from Claude Code](/guides/claude-code-architecture-diagram) · [Try an AWS project](/guides/agent-isometric-cloud-architecture)

Editing a connection? [Switch reporting reads to a replica](./open-source-architecture-diagram-tools.md#move-just-the-reporting-query) and compare the other two paths in both saved projects.

**To edit your own file**, run `isotopo studio input.yaml` with the installed CLI. Studio saves to that file, so make a copy first if you want to keep the original. Running `isotopo studio` opens `architecture.yaml` in the current directory and creates a starter if it is missing. Stop the server with Ctrl+C.

`isotopo serve` also opens Studio. Use `ISOTOPO_PORT=9000 isotopo serve input.yaml` to choose another port. An exported HTML preview has no local file connection.

## Try a change without overwriting the project

Open an `.isotopo.json` project. Click the filename, then **Try edits on a copy** before you make a change. The header now says **Copy · autosave off**. If you change your mind, use Undo. To keep the result, choose **Save a new project** in the same menu and give it a new name. Reopen that file in Studio to edit it with autosave.

To review two files, open the proposed version and choose **Compare versions**. Pick the original project. You can also supply an [expected change file](/articles/verify-architecture-diagram-changes). Select a removed connection to see it on the original drawing, then select an added connection to check its destination. Switch projections to see the same selection from above.

**Save original as a new project** writes the selected baseline next to the open file. A name conflict leaves both files untouched. If the folder is read-only, use **Export → Project file** to download the current edit elsewhere.

## Where do the reports read from?

The client calls the API, which writes to the primary database. Reports read from a replica. We haven't confirmed how the data gets there, so leave the two databases unconnected.

![The blue primary accepts writes from the API. The orange reporting service reads from the replica on a separate path.](/assets/studio-handoff/orders.svg)

[Start with five unconnected nodes](/assets/studio-handoff/starter.isotopo.json) · [Watch the edit](/assets/studio-handoff/edit.mp4) · [Open the finished project](/assets/studio-handoff/orders.isotopo.json) · [Check the arrows from above](/assets/studio-handoff/orders-plan.svg)

1. Run `isotopo studio starter.isotopo.json` and choose **Try edits on a copy**. Double-click **Service**. Under **Icon & Text**, change its label to **API** and pick a local SVG or PNG. If the file is missing, keep the built-in icon or choose another file. Leave the ID `api` in place.
2. Drag from the right port of **Client** to the left port of **API**. Repeat for **API → Primary** and **Reports → Replica**. Select a line to change its width. The recording uses 6. To remove an extra line, select it and press Delete.
3. Switch to **Top view**. Follow the arrows from Reports. Only Replica should be reachable. Save as `orders.isotopo.json` and reopen it from a different folder to check the embedded logo.

To make the same change with an agent, give it the starter project and this instruction.

```text
Open starter.isotopo.json. Keep the five IDs and their positions.
Change the display name of api to API. Use only a logo file I select.
If it's missing, ask me or leave the built-in icon. Don't upload my files.
Connect client → api → primary and reports → replica.
Use port-right to port-left, triangle arrows and stroke width 6.
List replication as an open question. Ask before adding any other edge.
Save a new orders.isotopo.json and check all three arrows in both views.
```

## Add your own logo

Double-click **API** in the [sample project](/assets/articles/queue-edit/logo.isotopo.json). Under **Icon & Text → Icon**, choose **Replace…** for an embedded image or **Browse…** for a new one. Pick an SVG or PNG, click **Update** and wait for the save.

![An API carrying the iso-topology mark still has it after a queue is inserted ahead of the worker](/assets/articles/queue-edit/logo-queued.svg)

[Project with the logo](/assets/articles/queue-edit/logo.isotopo.json) · [Project after the edit](/assets/articles/queue-edit/logo-queued.isotopo.json) · [Full SVG](/assets/articles/queue-edit/logo-queued.svg)

We used the iso-topology mark for the API. Try your own, then ask your agent for one more change.

```text
Reopen the project Studio just saved. Insert a queue between API and Worker.
Keep the API logo and existing positions. Save a copy, reopen it and export SVG.
```

The file picker embeds the image in the project. Copy just that project into an empty folder and reopen it offline to check. If you write `icon: ./logo.svg` in YAML, the renderer embeds the image in the exported SVG. Keep the original image alongside your source for future renders.

[Follow the Kite recording](/examples/custom-logos) to start with a folder of logos, replace the dispatch mark in Studio and hand off a single file.

## Did the node jump back after the next edit?

[Download the three saved projects](https://nexusfox88.github.io/iso-topology/files/4b08bcb9ce1fe942b436171a9b2e161ed6559a432ba312a25a04067c0c186c33/handoff-v1.zip). Open `studio.isotopo.json` and check the position of **Operator** and the new name **Label maker**. Ask your agent to change only **Submit** to **Receive**.

Compare the result with `finish.isotopo.json`. If both the drag and the rename disappeared, look for a reference to the original `start.isotopo.json`. An [MCP client](/agent/MCP) needs the source and layout from the same save.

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

You can also reopen a `.isotopo.json` exported from an earlier editing session.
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

In local Studio, double-click a node and open **Node appearance**. Choose a
built-in model, or use **Import GLB model** for a self-contained static model
(up to 8 MiB). Press **Update** to apply the appearance together with any other
property edits. If a model is invalid or exceeds the render budget, Studio reports the node and reason and keeps the previous diagram.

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

For the optional browser editor, see [build and run it locally](./local-browser-build.md).

The same offline preset can be applied from the command line:

```bash
isotopo appearance list
isotopo appearance apply --node api --preset gateway --output styled.yaml architecture.yaml
isotopo design styled.yaml out
```

Imported models must contain their own geometry and solid materials. External
resources, textures, transparency and animation are rejected. Model bodies are
rasterized within the SVG; labels and connectors remain vector elements.

## Parametric node assemblies

When you want a node to keep fixed edge thickness while its dimensions change,
ask your connected Agent for a **parametric node assembly**. This is an explicit
appearance choice. It does not change ordinary nodes or the scaling of existing
imported models.

The Agent can apply a bounded declaration through `iso_node_appearance` with
`action: apply`, `node`, `dsl`, and `assembly`, then keep the returned source and
layout state. Use `action: inspect` before the next edit. In the YAML/JSON node
properties, **Shape & Size → Assembly material** exposes the finish, body color,
accent color and name placement. Width, depth and height continue to use the
existing controls; invalid dimensions leave the previous valid diagram intact.

An assembly supports matte and soft finishes, body/accent/inset/metal material
slots, box/cylinder/convex-prism parts, local rotation, parent frames, proportional
sizes, fixed dimensions and physical bevel bands. The renderer rebuilds these
bounded primitives on size edits. It does not execute a saved JavaScript recipe,
use a network modeling service or replace semantic nodes and connections.

The optional `surface` name placement uses horizontal screen text over a verified
body region, with a contrasting plate. If the complete measured name does not
fit or another object/connection occupies it, the name stays outside the body;
it is never shortened or reduced to preserve a decoration. Review the actual
output width: complex graphs can still need a larger view, and a successful
render does not certify that every label is readable.

For a manual workflow, save the Agent-authored declaration as `appearance.json`:

```bash
isotopo appearance apply --node api --assembly appearance.json --output styled.yaml architecture.yaml
isotopo design --width 960 styled.yaml out
isotopo studio out/project.isotopo.json
```

See the [assembly field reference](../reference/shapes-geometry.md#parametric-node-assemblies)
for constraints and supported geometry. Assembly bodies use the existing local
mesh rasterizer inside SVG; names and connections remain vector elements.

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

<span id="why-it-exists" />

## Direct manipulation

Move nodes, adjust routes and change styles directly on the canvas. Source edits preserve YAML comments and formatting. In project mode, position-only drags update layout state; other edits update the source and re-render.

### Move a node

Drag any node. The cursor reads `move` (4-way) on hover and `grabbing`
while dragging; connectors docked to that node **follow it live** so
the line never lags behind the gesture. On release the node lands
exactly under the cursor.

In a `.isotopo.json` project, dragging locks that node in the saved layout state. In a plain YAML file, the first drag can replace the affected automatic layout with explicit offsets. Undo restores the previous version. See [source and layout](../concepts/source-and-layout.md) before switching between those workflows.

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

`isotopo render input.yaml out/` writes the same page as `out/topology.html`.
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

<span id="how-its-built" />
<span id="how-its-tested" />

For implementation and browser tests, see the [development guide](https://github.com/NexusFox88/iso-topology/blob/main/CONTRIBUTING.md#before-submitting).

[简体中文](/zh/guides/studio)

<link rel="alternate" hrefLang="en" href="https://iso-topology.beauty/guides/studio" />
<link rel="alternate" hrefLang="zh" href="https://iso-topology.beauty/zh/guides/studio" />

## Walk through a request

Select a connection and [animate a path](/guides/animate-a-path). You can change the hold on one step, try another projection and take the editable score home with the project.

[Choose an editing path for D2, Mermaid, draw.io or a screenshot](/articles/edit-architecture-diagrams-with-ai#which-file-do-you-have).

Have a Jaeger export? [Open a trace as a separate copy](/integrations/jaeger) and keep the original drawing intact.
