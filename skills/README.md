# draw-iso-diagram — the iso-topology skill

[`draw-iso-diagram`](draw-iso-diagram/SKILL.md) teaches a coding agent to create,
inspect and continuously edit 2.5D isometric architecture diagrams. It covers
architecture descriptions, repository maps, visual corrections and local Studio
handoff. Users describe a system; the agent authors the source and returns an SVG
plus an editable project.

[Public guide and first edit](https://iso-topology.beauty/agent/skill) · [中文](https://iso-topology.beauty/zh/agent/skill)

## Install the skill

```bash
npx --yes skills@latest add NexusFox88/iso-topology-skills --skill draw-iso-diagram
```

Choose the client and project/global scope. Install the **whole skill directory**,
including `references/` and `agents/`; copying only `SKILL.md` loses the task
instructions it links to. Client discovery behavior varies. Verify that your
client lists the skill; start a fresh session if it has not refreshed its catalog.

The skill installer installs instructions, not the renderer. On first use the
agent reuses connected MCP tools or an installed CLI. If neither exists, it uses
the npm or native installation path in the bundled runtime reference. A coding
agent with terminal access can draw without configuring MCP.

Then ask:

> Use draw-iso-diagram to explain this project's architecture as a readable 2.5D
> diagram. Inspect it and save the editable project. Mark anything inferred from
> the code rather than established by it.

Continue with a concrete change, or ask to open the project in local Studio.
The agent must reread the saved project after your manual edits.

## Try a handoff in Claude Code

[Watch the 27-second recording](https://iso-topology.beauty/assets/claude-code/flow.mp4) or
[run the Python example](https://iso-topology.beauty/guides/claude-code-architecture-diagram).
Ask Claude Code to trace `render_label()` in [labels.py](../tools/claude-example/labels.py).
Both outgoing arrows should start at that function. A shipping label can exist on
disk even if the SQLite insert fails.

Already have a drawing? [Add SQS after renaming an ECS service](https://iso-topology.beauty/guides/agent-isometric-cloud-architecture).
Check that **Orders** survives the edit. To review the next change in a pull request,
[try the two broken queue revisions](https://iso-topology.beauty/articles/edit-architecture-diagrams-with-ai).

## Local development installation

From a source checkout, the existing installer supports a selected skill root:

```bash
# Codex: install the whole skill folder into the local skill catalog.
scripts/install-skill.sh --dest "$HOME/.codex/skills"

# Claude Code (the installer's default destination).
scripts/install-skill.sh
```

The installer replaces the target skill directory. Preserve any local changes
before reinstalling. Use `--link --dest <skill-root>` only for a development
checkout that will remain at that path; distributed copies must be self-contained.
Do not change the default destination to infer a user's preferred client.

Check the entire installed folder, including references, after an update:

```bash
diff -r skills/draw-iso-diagram "$HOME/.codex/skills/draw-iso-diagram"
```

A matching copy establishes installation integrity, not automatic activation in
an already running conversation. Test a fresh client session and inspect which
skill it loaded. Record the CLI version separately; a working MCP connection is
not a complete drawing/editing acceptance test.

## Maintainer acceptance

Use [the workflow cases](../development/skill-acceptance.md) when changing this
skill. Test from a consuming directory without this repository's samples or docs.
Check the actual source, SVG, saved project and state after each change. Keep raw
runs and screenshots under ignored `tmp/`, and distinguish automated/structural
checks from visual and client-model acceptance.

Capabilities and CLI help are the live grammar contract. The skill explains
workflow and decisions; it does not duplicate an exhaustive DSL or icon catalog.
