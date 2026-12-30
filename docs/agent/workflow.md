---
title: "Edit a diagram after a Studio handoff"
sidebarTitle: "Agent workflow"
description: "Create a diagram with MCP or the CLI, move a database in Studio, then verify that a new session changed only the gateway label."
---

A teammate moved the database in Studio. Now you need to rename the gateway. **Start from the last saved project** so the new session can see both the source and the placement.

[Try the saved project](/assets/agent-workflow/studio.isotopo.json) · [Skip to the edit](#resume) · [Plain text for agents](https://nexusfox88.github.io/iso-topology/files/fe319b92511f3e70c1fababe64ef4576a492c9773d0d43eeb3dc491904941cac/quick.txt)

> Open studio.isotopo.json. Rename API Gateway to Public API. Keep the database where I put it. Save a new project and SVG, then show me what changed.

<video data-caption-en="https://nexusfox88.github.io/iso-topology/files/9f0a0847bee3d638b638fb432d4773904d8da63648e2caa345a023bc22cb1dba/en.vtt" data-caption-zh="https://nexusfox88.github.io/iso-topology/files/10aef7ea96c3f9ad2052ff08ccc389133290db4e0fbacf0c125211bc50315f9f/zh.vtt" controls crossOrigin="anonymous" playsInline preload="metadata" width="100%" poster="/assets/first-diagram.svg">
  <source src="/assets/agent-workflow/workflow.mp4" type="video/mp4" />
  <track kind="captions" src="https://nexusfox88.github.io/iso-topology/files/9f0a0847bee3d638b638fb432d4773904d8da63648e2caa345a023bc22cb1dba/en.vtt" srcLang="en" label="English" />
  <track kind="captions" src="https://nexusfox88.github.io/iso-topology/files/10aef7ea96c3f9ad2052ff08ccc389133290db4e0fbacf0c125211bc50315f9f/zh.vtt" srcLang="zh" label="简体中文" />
</video>

[Watch the 21-second edit](/assets/agent-workflow/workflow.mp4) · [Starting project](/assets/agent-workflow/start.isotopo.json) · [Finished project](/assets/agent-workflow/final.isotopo.json)

## Create the first diagram

We need two connections at a reading width of 576 px. The user calls the gateway over HTTPS. The gateway queries the database. For a real repository, [trace the calls in code](/guides/architecture-diagrams-from-code) before adding connections.

New to MCP? [Connect your agent](/getting-started/00-onboarding) or look up [tool arguments](/reference/mcp-tools). If your project file and a separate YAML copy disagree, compare both with the last accepted version before choosing a source. A generated export may be older than the Studio save.

**MCP** — Check supported fields with `iso_capabilities` (`section=quickstart`). Read [the YAML](/assets/first-diagram.yaml) as text. Pass it as `dsl` to `iso_validate`, then `iso_design` with `format=yaml`, `purpose=overview`, `width=576` and a fresh absolute `output_dir`.

**CLI** — With the [CLI installed](/getting-started/01-install), run these commands in an empty folder. The continuation uses Python 3.

```bash
curl -fsSL https://iso-topology.beauty/assets/first-diagram.yaml -o input.yaml
isotopo validate input.yaml
isotopo design --purpose overview --width 576 input.yaml v1
```

![User calls API Gateway over HTTPS, then the gateway queries Database](/assets/first-diagram.svg)

Open `v1/topology.svg` at the target width. Can you see both arrowheads and read HTTPS and query? Compare with `display.targets` in `v1/report.json`. The font measurement cannot tell you whether a label obscures a line.

## Move the database in Studio

```bash
cp v1/project.isotopo.json studio.isotopo.json
isotopo serve studio.isotopo.json
```

Drag **Database** toward the top right. Switch to the plan view to check the query line. Wait for the save to finish, then stop the server with Ctrl+C. Reopen the file on disk. Check that `layout_state.positions.db.locked` is true. If you only have YAML, [recover the layout](/guides/preserve-diagram-layout) before continuing.

<a id="resume"></a>
## Rename the gateway in a fresh session

Download [studio.isotopo.json](/assets/agent-workflow/studio.isotopo.json) if you skipped the first steps. Keep the node ID `api`. Change its label in `source`. For `iso_design`, send the edited text as `dsl` and the **same saved project's** `layout_state` object as `previous`. Write to a new directory.

```bash
python3 - <<'PY'
import json
from pathlib import Path
saved = json.loads(Path("studio.isotopo.json").read_text())
source = saved["source"]
assert source.count("label: API Gateway") == 1
Path("updated.yaml").write_text(source.replace("label: API Gateway", "label: Public API"))
Path("state.json").write_text(json.dumps(saved["layout_state"]))
PY
isotopo validate updated.yaml
isotopo design --state state.json --purpose overview --width 576 updated.yaml v2
isotopo review studio.isotopo.json v2/project.isotopo.json --json
```

## Check the edit before handing it back

For `iso_review`, pass the two complete project objects as `before` and `after`. Compare against the Studio save. Using v1 would also count your teammate’s move.

In the [recorded review](/assets/agent-workflow/review.json), only `api.label` changed. Both connections survived and both routes stayed in place. If a node moved, compare the saved positions and locks before accepting the edit.

```bash
isotopo render --projection top --report v2/project.isotopo.json plan
isotopo render --projection iso --report v2/project.isotopo.json perspective
```

![Check endpoints in plan view](/assets/agent-workflow/plan.svg)

![Public API with the database still in its saved position](/assets/agent-workflow/final.svg)

If validation fails, fix the reported field and validate again. For a crowded route, inspect the named endpoints, try one spacing adjustment in a copy and compare both views again. If the issue persists, keep the last accepted project and flag the route. If you cannot see the SVG, say that visual inspection is still pending.

For an automatic repair, try `iso_repair` on a copy and validate the returned YAML. Keep every requested node and connection even when a warning remains.

Return `v2/project.isotopo.json`, the SVG and a short change summary. [CLI reference](/reference/cli) · [What stays local](/guides/local-rendering-and-data)
