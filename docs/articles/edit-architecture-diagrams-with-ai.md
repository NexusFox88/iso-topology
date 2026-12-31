---
title: "Can an AI add a queue without rearranging the diagram?"
sidebarTitle: "Add a queue, keep the drawing"
description: "A reproducible architecture-diagram edit: insert a queue between API and Worker, preserve existing positions, inspect the source diff, and reopen the editable project."
---

<div className="iso-post-meta"><a href="/blog">All posts</a><a href="/zh/articles/edit-architecture-diagrams-with-ai" hrefLang="zh">简体中文</a></div>

Already have a diagram in Git? [Try a one-cable change](https://nexusfox88.github.io/claude-code-architecture-diagrams/#office). Switch between plan and isometric views, then compare the [ticket](https://github.com/NexusFox88/claude-code-architecture-diagrams/blob/main/docs/office/ticket.json) with the two saved projects.

[Try the edit in your browser](https://nexusfox88.github.io/iso-topology/?example=queue). Choose **Insert queue**, compare the two routes, then undo and redo. Download the project and reopen it. Look for **API → Queue → Worker** and five services in their original positions.

To test your own edit, work on a copy of the [starting project](/assets/articles/queue-edit/before.isotopo.json) and [check the saved positions and ports offline](/evaluation).

## Which file do you have?

| Starting file | Make one change and check it |
| --- | --- |
| `.isotopo.json` | Open a copy in [Studio](/guides/studio). Keep its layout and locks. Save, reopen and compare the endpoints. |
| iso-topology YAML | Render the original first. Edit a copy, keep IDs and offsets, then render again and compare both drawings. |
| D2 | Edit the relationship in the [source pane](/guides/cli-quickstart) of a copy. Reopen it to check automatic layout. Rebuild in YAML for full canvas editing. |
| Mermaid | In your Mermaid editor, replace the direct edge with `API --> Queue --> Worker`. Save a copy and render it again. |
| draw.io | Split the connector in a copy in diagrams.net. Reopen it and check arrow direction. Keep the original file. The simplified draw.io export from iso-topology is one-way. |
| PNG or ordinary SVG | Ask for the source. If it's gone, redraw the affected path, confirm each endpoint and save a new project. |

If you only need to change where an arrow ends, try [moving a reporting query to a replica](/guides/open-source-architecture-diagram-tools#move-just-the-reporting-query).

## What can you tell from the pictures?

The replay below uses two saved projects. We also broke the proposal in two ways. One mistake produced a byte-identical SVG. The other kept the arrow count exactly right and sent jobs to the database.

![Before and after adding a queue, with matched scale, colors and existing node positions](/assets/articles/queue-edit/comparison.svg)

[Full-size comparison](/assets/articles/queue-edit/comparison.png) · [Before project](/assets/articles/queue-edit/before.isotopo.json) · [After project](/assets/articles/queue-edit/after.isotopo.json) · [Exact source diff](https://nexusfox88.github.io/iso-topology/files/1cda2e810feb95717c77e3f4aa6cc78cbfacf7345d7c94246eaa6db20f449fa0/change.diff)

  <div className="iso-workbench not-prose" id="diagram-workflow" lang="en">
    <div className="iso-workbench-heading"><h2>Add a queue between the API and the worker.</h2><p>Keep the five existing nodes where they are.</p></div>
  <section className="iso-workflow-section iso-edit-demo" data-workflow-panel="edit" id="iso-edit-panel" aria-labelledby="iso-edit-title">
    <div className="iso-feature-heading">
      <h3 id="iso-edit-title">Agent edit · replay from project files</h3>
    </div>
    <div className="iso-revision-pair">
      <div className="iso-revision-diff"><div className="iso-file-heading"><span>architecture.yaml</span><a href="https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/articles/queue-edit/change.diff">Full diff ↗</a></div><pre><code><span className="iso-diff-remove">− API → Worker</span><span className="iso-diff-add">+ API → Queue</span><span className="iso-diff-add">+ Queue → Worker</span></code></pre><p>Select a line to replay that change.</p></div>
      <div className="iso-revision-preview"><div className="iso-revision-toolbar"><div><button type="button" data-revision="before">Show original</button><button type="button" data-revision="after">Show result</button><span className="iso-editing-now">Editing…</span></div><a data-revision-project="true" href="https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/articles/queue-edit/after.isotopo.json">Get this project ↓</a></div><img src="/assets/articles/queue-edit/after.svg" alt="Revised diagram with API → Queue → Worker." width="1266" height="775" loading="lazy" /></div>
    </div>
    <div className="iso-verification" aria-label="Measured revision checks"><div><strong>5 / 5</strong><span>existing positions preserved</span></div><div><strong>0</strong><span>detected connector crossings</span></div><div><strong>SVG</strong><span>identical export after reopening</span></div></div>
    <div className="iso-review-warning"><strong className="iso-warning-label">1 routing warning to inspect</strong><div id="routing-note"><p><code>iso-route-clearance-unresolved</code> — The report flags “non-convex opaque body coverage”. Review non-convex body coverage in the rendered drawing.</p><a href="https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/articles/queue-edit/report.json">Renderer report ↗</a><a href="https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/articles/queue-edit/verification.json">Read the revision checks ↗</a></div></div>
  </section>
  <section className="iso-workflow-section iso-source-demo" data-workflow-panel="source" id="iso-source-panel" aria-labelledby="iso-source-title">
    <div className="iso-feature-heading">
      <h3 id="iso-source-title">Inspect the YAML.</h3>
      <a href="/guides/architecture-diagrams-from-code">Source guide ↗</a>
    </div>
    <div className="iso-source-pair">
      <div className="iso-source-editor">
        <div className="iso-file-heading"><span>architecture.yaml</span><span>YAML</span></div>
        <div className="iso-source-picker"><label>Node <select><option value="api">API</option><option value="queue" selected>Queue</option><option value="worker">Worker</option></select></label></div>
        <pre className="iso-source-excerpt"><code>- id: queue<br />  label: Queue<br />  shape: rectangle<br />  icon: iso://glyph/queue/DCEBF2<br />  geom:<br />    w: 120<br />    d: 100<br />    h: 25</code></pre>
        <p className="iso-source-note">Select API, Queue or Worker in the diagram.</p>
        <div className="iso-feature-links"><a href="https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/articles/queue-edit/after.yaml">Full source ↓</a><a href="https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/articles/queue-edit/after.isotopo.json">Editable project ↓</a></div>
      </div>
      <div className="iso-source-canvas" aria-label="Source-linked diagram preview"><img src="/assets/articles/queue-edit/after.svg" alt="API sends work through Queue to Worker, alongside Redis and Postgres." width="1266" height="775" loading="lazy" /></div>
    </div>
  </section>
  <section className="iso-workflow-section iso-studio-demo" data-workflow-panel="studio" id="iso-studio-panel" aria-labelledby="iso-studio-title">
    <div className="iso-feature-heading">
      <h3 id="iso-studio-title">Move and rename the queue in Studio.</h3>
      <a href="/guides/studio">Studio guide ↗</a>
    </div>
    <div className="iso-studio-recording" role="figure">
<video data-caption-en="https://nexusfox88.github.io/iso-topology/files/31bab94a00f7706d4784dbef396a5da429494b43ef54f5945c1b4d04b1c2d417/studio-en.vtt" data-caption-zh="https://nexusfox88.github.io/iso-topology/files/c3969f63ee0eccc2e96bd063f48e354e56bccdbcbf0ea5d16140eaa9a6d8e2e1/studio-zh.vtt" controls playsInline crossOrigin="anonymous" preload="none" poster="/assets/home-workflow/studio-poster.png" aria-label="Studio session: reposition Queue and rename it Job queue">
<source src="/assets/home-workflow/studio-edit.mp4" type="video/mp4" />
<track kind="captions" src="https://nexusfox88.github.io/iso-topology/files/31bab94a00f7706d4784dbef396a5da429494b43ef54f5945c1b4d04b1c2d417/studio-en.vtt" srcLang="en" label="English" />
<track kind="captions" src="https://nexusfox88.github.io/iso-topology/files/c3969f63ee0eccc2e96bd063f48e354e56bccdbcbf0ea5d16140eaa9a6d8e2e1/studio-zh.vtt" srcLang="zh" label="中文" />
</video>
<div className="iso-studio-caption"><span>Recorded in Studio</span><a href="https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/home-workflow/studio-project.isotopo.json">Download the saved project ↓</a></div>
</div>
  </section>
  </div>

## Can you spot a one-unit move?

[Download the queue exercise v3](https://nexusfox88.github.io/iso-topology/files/00c2d679f4a2d0e389437476425294032499a5529074c58b2811fab4e6f171e2/queue-v3.zip) and open a terminal in the extracted folder. You need Python 3.10+ and the [iso-topology CLI](/getting-started/01-install).

```sh
python3 check.py
```

Five existing nodes stay put. One direct connection becomes two, bringing the total from five to six. The script checks the saved coordinates first, then renders and reopens both projects with iso-topology. Each SVG must match its own reopened copy byte for byte.

Now change just the worker’s saved x coordinate. An explicit position in the diagram source can put it back during rendering, so even identical pictures can hide this mistake.

```sh
python3 - <<'PYTHON'
import json
from pathlib import Path
project = json.loads(Path("after.isotopo.json").read_text())
project["layout_state"]["positions"]["worker"]["x"] += 1
Path("moved.isotopo.json").write_text(json.dumps(project))
PYTHON
python3 check.py before.isotopo.json moved.isotopo.json
```

Expect `worker moved` and exit code 1 before rendering. Substitute your edited project for `moved.isotopo.json` to review it. Zoom in on the arrows too. The reference drawing still has a clearance warning.

## Did an existing arrow take a detour?

Look at Client → API. Inserting a queue downstream should leave that arrow alone.

Run these commands in the extracted folder with [v0.26.0 or later](/getting-started/01-install). To try all three faulty revisions without writing them yourself, download the [reviewer kit](/evaluation).

```sh
isotopo review before.isotopo.json after.isotopo.json
isotopo review before.isotopo.json moved.isotopo.json --json
```

The first comparison should show four unchanged routes. The two new connections appear separately under Connections. In the second comparison, look for Worker in `nodes.moved`.

Now add four bends to Client → API. This writes a separate project and leaves both originals intact.

```sh
python3 - <<'PYTHON'
import json
from pathlib import Path
p = json.loads(Path("after.isotopo.json").read_text())
target = "to: api.port-left"
assert p["source"].count(target) == 1
p["source"] = p["source"].replace(target, target + '''
      waypoints:
      - {wx: -210, wy: -19}
      - {wx: -210, wy: -115}
      - {wx: -175, wy: -115}
      - {wx: -175, wy: -19}''')
Path("detour.isotopo.json").write_text(json.dumps(p))
PYTHON
isotopo review before.isotopo.json detour.isotopo.json
```

```text
Routes: 3 unchanged, 1 changed, 0 unverified
  ~ client.port-right → api.port-left: length 127 → 319, bends 0 → 4
```

The same two ports are still connected, but the path is now 2.5 times as long. Length uses the pre-clip ground track in diagram units. The [CLI report](/reference/cli) also checks the final stroke and ignores viewport translation.

Keep the same projection, design purpose and display width. Check `routes.unverified` for mismatched settings, ambiguous parallel arrows or missing geometry. A detour may avoid an obstacle, so a successful comparison still exits 0. Bad arguments, unreadable files and unsupported projects exit 2.

## Six arrows, but does the worker get a job?

In the same folder, send the queue’s output to Postgres. Leave every node and position alone. Render the previous coordinate change too.

```sh
python3 - <<'PYTHON'
import json
from pathlib import Path

p = json.loads(Path("after.isotopo.json").read_text())
assert p["source"].count("to: worker.port-left") == 1
p["source"] = p["source"].replace("to: worker.port-left", "to: db.port-left")
Path("wrong.isotopo.json").write_text(json.dumps(p))
PYTHON
isotopo design after.isotopo.json approved
isotopo design moved.isotopo.json moved
cmp approved/topology.svg moved/topology.svg
python3 check.py before.isotopo.json wrong.isotopo.json
```

| Submitted revision | Exported SVG | Review |
| --- | --- | --- |
| Queue inserted | Six arrows, Queue → Worker | Passes and reopens identically |
| Saved Worker x increased by one | Byte-identical to the first row, `cmp` exits 0 | Fails with `worker moved` |
| Queue points to Postgres | Still six arrows, Queue → Postgres | Fails with `wrong edges` |

An image comparison misses the second row. Counting arrows misses the third. Read the saved coordinates before rendering, then check the start and end of each exported arrow.

For an exact match on ports and styles, [compare a proposed edit with an approved project in GitHub Actions](/articles/verify-architecture-diagram-changes).

## Try it with your agent

Open your coding agent in a local project folder with terminal and file access.
Paste this request; the agent can handle installation, the download and the edit:

```text
Install iso-topology if needed using the official guide:
https://iso-topology.beauty/getting-started/01-install

Download this editable project into the current folder as before.isotopo.json:
https://iso-topology.beauty/assets/articles/queue-edit/before.isotopo.json

Add a Queue between API and Worker in the available space. Replace the direct
API-to-Worker connection with API-to-Queue and Queue-to-Worker. Keep the other
components, connections, positions and colors. Save the revised project to a
new file, export an SVG, and reopen the project to check the saved result.
Show me the before and after images, links to the files, and any remaining warnings.
```

You should receive the revised SVG and an editable `.isotopo.json` project.
Ask for another change in the same chat, or open that project in [Studio](/guides/studio).
The walkthrough below explains how to inspect the change and run the commands yourself.

## What changes, and what stays the same?

The proposed change moves job dispatch from a direct API-to-Worker call to API → Queue → Worker. The worker consumes queued work and keeps its existing database connection.

| Property | Before | After |
| --- | --- | --- |
| Components | Client, API, Redis, Postgres, Worker | The same five, plus Queue |
| Job path | API → Worker | API → Queue → Worker |
| Directed connections | 5 | 6 |
| Existing component IDs and positions | Authored explicitly | Preserved |
| Existing colors, shapes and typography | Dark canvas, mint API, blue data stores | Preserved |
| Source and layout state | Saved together in a project | Saved together in the revised project |

The direct API-to-Worker edge is removed. Client-to-API, API-to-Redis, API-to-Postgres and Worker-to-Postgres remain unchanged. The new queue uses the same visual language as the worker, so the comparison emphasizes topology rather than a restyling.

**The starting layout reserves space for the queue and uses explicit positions.** In a crowded diagram, make room for the new component before routing its connections.

## 1. Open the existing editable project

[Install the CLI](/getting-started/01-install), then save the [before project](/assets/articles/queue-edit/before.isotopo.json) into your working folder as `before.isotopo.json`. If your browser displays JSON, use **Save As** and keep the `.isotopo.json` extension. Open a terminal in that folder and run:

```bash
isotopo serve before.isotopo.json
```

Open the local URL printed in your terminal. The `.isotopo.json` file carries both the architecture source and its layout state. Start from this file rather than asking an agent to reconstruct the architecture from the screenshot.

![The starting five-component service architecture](/assets/articles/queue-edit/before.svg)

Save any edits before the agent reads the file. Stop the local server while an external agent edits the project, then reopen the resulting file. That avoids two writers overwriting one another's revision.

## 2. Give the agent a bounded change

Use a request that names both the desired mutation and the invariants:

```text
Read before.isotopo.json from disk.

Add a Queue between API and Worker for asynchronous job dispatch.
Remove only the direct API-to-Worker connector.
Add API-to-Queue and Queue-to-Worker connectors.

Keep the IDs client, api, cache, db and worker unchanged.
Preserve their authored positions, styles, labels and unrelated fields.
Place the queue in the open space before the worker.
Use orthogonal routing along the isometric axes and the existing edge color.
Do not add retries, a dead-letter queue or other architecture I did not request.

Carry the current layout_state into the next design call.
Save to a new project file; preserve the original.
Inspect the graph diff, render report and SVG.
Reopen the exported project and check that it reproduces the revised SVG.
Report any residual warnings instead of claiming the result is warning-free.
```

To adapt this proposal to your service, [trace the existing job path in your code](/guides/architecture-diagrams-from-code) before changing the drawing.

For an [MCP client](/agent/MCP), pass the edited source as `dsl` and the current `layout_state` as `previous` to `iso_design`. Carry forward the newly returned source/state pair. Do not feed the original project back into a later turn after somebody has edited the saved revision.

## 3. Review the source change before the picture

Download the [before YAML](/assets/articles/queue-edit/before.yaml), [after YAML](/assets/articles/queue-edit/after.yaml) and [full diff](https://nexusfox88.github.io/iso-topology/files/1cda2e810feb95717c77e3f4aa6cc78cbfacf7345d7c94246eaa6db20f449fa0/change.diff).

The logical edge change is:

```diff
- API → Worker
+ API → Queue
+ Queue → Worker
```

The full source diff also contains the queue's geometry, icon, palette and position, plus route waypoints. Those fields are part of an editable drawing; a diagram diff will often be larger than a one-line architectural summary.

Review three things independently:

1. **Graph:** the direct edge disappeared and both replacement edges exist. There is exactly one new component.
2. **Unrelated content:** existing IDs, labels, styles and positions stayed intact. No invented infrastructure appeared.
3. **Drawing:** arrows reach the intended components; the queue label is readable; new routes do not hide behind unrelated objects.

## 4. Render and reopen the revised project

To inspect the checked result immediately, download the [after project](/assets/articles/queue-edit/after.isotopo.json):

```bash
isotopo design after.isotopo.json out/queue-edit
isotopo serve out/queue-edit/project.isotopo.json
```

![The revised service architecture with API to Queue to Worker](/assets/articles/queue-edit/after.svg)

The design output includes `topology.svg`, `report.json` and the editable `project.isotopo.json`. Inspect the report and the exported image from the same revision. Do not publish an old preview after a failed edit.

The project is the handoff artifact. The SVG is the published drawing. Keep both in Git if you want readers to see the result and reviewers to inspect the editable source. For a README workflow, see [publishing diagrams](/getting-started/05-publishing).

## 5. Make a second edit

In Studio, select Worker and change its display label to Jobs while keeping its ID `worker`. Wait for the save confirmation. Stop the server, then run:

```bash
isotopo design out/queue-edit/project.isotopo.json out/renamed
isotopo serve out/renamed/project.isotopo.json
```

Check that Jobs appears, the queue remains connected, and the other components retain their positions. Hand this latest project to the next participant so they continue from your saved changes.

For manually dragged diagrams and the distinction between source coordinates and saved layout state, read [preserving diagram layout](/guides/preserve-diagram-layout).

## What was actually verified?

The repository contains a runnable reproduction at `tools/queue-edit/build.py`. It builds the real CLI, starts from the before source, inserts the queue node and replaces the direct connector, then designs the edited project using the previous state.

The checks verify that:

- Every existing node definition remains byte-for-byte unchanged, including the source comment.
- The connector count changes from five to six.
- Existing saved positions are preserved.
- Both exported projects reproduce their SVG when reopened.
- A follow-up Worker-to-Jobs source edit updates the SVG, preserves positions and survives another reopen.
- The downloadable files and comparison frame match the reproducible output.

The checks run against this example with the real CLI. They do not invoke an LLM. Image reviews cover 320, 576 and 1600 pixels; inspect your own diagram at its intended display size as well.

## Common questions

### Will adding a node always leave everything else in place?

No. This example has explicit positions and enough open space. Dense diagrams may need local repositioning and rerouting. Review those changes deliberately rather than treating every layout change as a failure.

### Does drawing a queue make the system asynchronous?

No. It documents a proposed topology. Queue choice, acknowledgments, retries, idempotency, backpressure and failure handling still need application-level design and implementation.

### Is the comparison a test against Mermaid?

No. Both sides here are native iso-topology output. For a matched graph, color and font comparison across renderers, see [the Mermaid and isometric architecture examples](/articles/mermaid-to-isometric-architecture-diagrams).

### Where should I start with a coding agent?

Follow the [AI architecture diagram workflow](/guides/ai-architecture-diagram-workflow), then use this project for the first revision. For a design review with current and proposed states, continue to [current and target architecture](/guides/current-and-target-architecture).

Try the [leaf-spine maintenance ticket](/solutions/data-center-network) for another case where counting arrows misses a bad edit. Render a flat topology and a 2.5D rack diagram from one project, then check the ports your agent disconnected.

<div role="navigation" className="iso-next-post" aria-label="More from the blog"><a href="/articles/switch-migration-wiring-diagram"><small>Read next</small>The right switch, the wrong port →</a></div>
