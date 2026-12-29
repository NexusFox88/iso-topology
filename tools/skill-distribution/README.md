# draw-iso-diagram

**Beautiful, editable 2.5D isometric architecture diagrams with your coding agent.**

The official open-source Skill for [iso-topology](https://github.com/NexusFox88/iso-topology).
Describe a cloud architecture, Data + AI pipeline or repository; your agent creates
and checks the diagram, then saves an SVG and an editable project. Continue in chat
or refine nodes, labels and connections in the local Studio editor.

![Document ingestion and retrieval rendered as a 2.5D architecture diagram](https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/articles/mermaid-isometric/02-rag-hero.svg)

[Follow the Codex and Studio edits](https://iso-topology.beauty/agent/skill-session).

## Claude Code plugin

Run these in Claude Code to install the drawing Skill and local MCP server together.
Use Node 20+ and system `tar`. The first launch downloads the pinned npm package and platform binaries.
If you already configured `isotopo` in `/mcp`, use the Skill alone below to avoid duplicate tools.

```text
/plugin marketplace add NexusFox88/iso-topology-skills
/plugin install iso-topology@iso-topology
```

Restart Claude Code and check `/mcp`. Try this in a folder you can write to.

```text
Draw an AWS load balancer, two API instances and a primary database.
Save an editable project and show the plan and isometric views.
```

After a manual edit, [resume from the saved project](https://iso-topology.beauty/guides/claude-code-architecture-diagram#continue-from-a-saved-cloud-diagram).
Use `/plugin uninstall iso-topology@iso-topology` to remove the plugin.

## Install the Skill

In your project folder:

```bash
npx --yes skills@latest add NexusFox88/iso-topology-skills --skill draw-iso-diagram
```

Choose your agent and scope. Start a new session if your client requires it, then ask:

```text
Use draw-iso-diagram to draw my document Q&A system in 2.5D:
import documents, chunk and index them, retrieve passages and generate answers
with citations. Inspect the result. Save an SVG and an editable project here.
Show me both files and the command to open the project in Studio.
```

No npm? Ask your agent to install the complete
[Skill directory](skills/draw-iso-diagram), including `references/` and `agents/`,
into its supported skill location. The Skill guides renderer installation if needed.
No manual YAML authoring or MCP configuration is required for the CLI workflow.

## Start from a saved drawing

| Ask your agent | Open a copy | Check the result |
| --- | --- | --- |
| Which write crosses an Availability Zone? | [AWS project](https://iso-topology.beauty/assets/plates/aws-dual-az.isotopo.json) | [Trace API B in both views](https://iso-topology.beauty/guides/agent-isometric-cloud-architecture) |
| Can the dashboard read from a replica? | [Studio save](https://iso-topology.beauty/assets/read-routing/studio.isotopo.json) | [Resume in a fresh session](https://iso-topology.beauty/guides/claude-code-architecture-diagram#continue-from-a-saved-cloud-diagram). Keep order writes on the primary. |
| Can we queue work without moving the worker? | [Five services](https://iso-topology.beauty/assets/articles/queue-edit/before.isotopo.json) | [Compare the saved positions](https://iso-topology.beauty/articles/edit-architecture-diagrams-with-ai) |

## Continue from the result

Ask: “Read the saved project. Add an answer cache and show the cache-hit path.
Keep the existing components, check the revised drawing and explain any movement.”

Open the returned project for manual refinement:

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio path/to/project.isotopo.json
```

Wait for the save confirmation, then ask your agent to reread the project before
its next edit. The SVG is an export; the project retains source and layout state.

## What runs locally

- **Skill:** instructions and references for an existing coding agent.
- **Renderer:** the iso-topology CLI / MCP server; SVG rendering does not call a model API.
- **Studio:** a local browser editor, not a hosted SaaS account.
- **License:** Apache-2.0 for both Skill and renderer.
- **Limits:** fixed 2.5D projection, not a freely rotating 3D scene. PNG needs an optional rasterizer.

Initial installation needs network access. An installed native engine can render
offline; your coding agent has its own model-provider and data policies.

[Gallery](https://iso-topology.beauty/gallery) ·
[Quickstart](https://iso-topology.beauty/quickstart) ·
[Installation](https://iso-topology.beauty/getting-started/01-install)

## Source and updates

This small repository distributes the Skill without downloading the renderer's
source and image history. The maintained source is
[`NexusFox88/iso-topology/skills/draw-iso-diagram`](https://github.com/NexusFox88/iso-topology/tree/main/skills/draw-iso-diagram).
`provenance.json` records the source commit and SHA-256 of every Skill file.
A scheduled workflow copies the merged source; changes belong in the product repository.
The original `skills add NexusFox88/iso-topology --skill draw-iso-diagram` path remains valid.
