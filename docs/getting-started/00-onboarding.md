---
title: "Your first diagram with an AI agent"
sidebarTitle: "AI quickstart"
description: "Connect an MCP client, generate an editable YAML diagram, and make your first change with structured feedback."
---

Use your coding agent to create **User → API Gateway → Database**, then add a cache. You will finish with a YAML source and an SVG on the machine running the tools.

<span id="set-up-the-toolchain" />

Want to try a small editable scene first? [Open the browser playground](https://nexusfox88.github.io/iso-topology/). It needs no installation or account, accepts YAML, and exports SVG/source. It does not run an AI model; use the steps below to connect your own agent.

For a no-Go installation, use the [native installer or npx package](/getting-started/01-install), then run `isotopo doctor`. For one-command client registration and Skill installation, see [MCP setup](/agent/MCP#install-and-check).

## 1. Install the local tools

Without Go, download and verify the [prebuilt CLI and MCP binaries](./01-install.md#prebuilt-cli-and-mcp-server-no-go-required), then add their directory to PATH.
For the current documented source version, use Go 1.25 or later:

```bash
go install github.com/NexusFox88/iso-topology/cmd/isotopo@latest
go install github.com/NexusFox88/iso-topology/cmd/isotopo-mcp@latest
isotopo capabilities
```

The final command prints JSON. If a command is missing, fix your Go binary directory's `PATH` using [Installation](./01-install.md). These docs follow `main`; use a tested revision for repeatable builds.

## 2. Connect your agent

For Claude Code, register the stdio server:

```bash
claude mcp add isotopo -- isotopo-mcp
```

For Codex CLI, use `codex mcp add isotopo -- /absolute/path/to/isotopo-mcp`.
Allow the local server's tool calls through the client's normal approval flow.

For a client that accepts `mcpServers` configuration:

```json
{
  "mcpServers": {
    "isotopo": {"command": "isotopo-mcp"}
  }
}
```

Use the executable's absolute path if the client does not inherit your shell PATH. Restart or reload the client as required, then ask it to list the isotopo tools. You should see `iso_capabilities`, `iso_validate`, `iso_evaluate`, `iso_repair`, `iso_render`, `iso_snapshot`, and `iso_preview`.

The engine runs locally. Your chosen AI client's handling of prompts and source files depends on that client. [MCP reference](../agent/MCP.md) describes tool arguments and failure behavior.

<span id="how-to-ask-for-a-diagram" />

## 3. Ask for your first diagram

Copy this request:

```text
Use isotopo to draw User → API Gateway → Database in a light theme.
Use YAML so the source supports repair and visual editing.
Read iso_capabilities with section=quickstart before choosing fields.
Validate the source and inspect any repairs before continuing. If layout
feedback is needed, evaluate once and make at most two focused corrections.
Render into ./diagrams/first-architecture. Keep the authored YAML
as ./diagrams/first-architecture/input.yaml and return its path.
If a snapshot rasterizer is available, inspect the PNG too.
Report unresolved issues and the SVG path; do not call it checked
unless you inspected the result.
```

The prompt above uses the compact capability response on current `main`. With the **v0.16.0 release or MCPB bundle**, omit `section=quickstart` and call `iso_capabilities` without arguments. Do not assume a tagged binary includes features described for `main`.

The agent needs file-writing access to save `input.yaml`; MCP rendering also writes a source copy as `topology.yaml`. Explicitly choose an output directory so the result does not disappear into a temporary folder.

If you want a known starting point, provide this [complete YAML](../assets/first-diagram.yaml). For a shell-only agent, the [CLI workflow](../agent/workflow.md) offers the same stages without MCP registration.

<span id="where-results-live-how-to-iterate" />

## 4. Make one change

Ask:

> Add a Cache node beside the API Gateway. Connect the gateway to it with a dashed line. Keep the existing node IDs and save the updated source in the same folder.

The agent should edit the existing YAML, repeat the checks, and return the updated files. After `iso_repair`, subsequent calls must use its returned `dsl` rather than the earlier source.

Warnings do not block SVG output. Keep requested components and relationships,
and report remaining warnings instead of repeatedly optimizing a score.

## 5. Inspect and continue in Studio

```bash
isotopo serve diagrams/first-architecture/input.yaml
```

Open the printed local URL. Change a label in the editor and confirm the canvas updates. **In serve mode, parseable nonempty source edits automatically save to the bound file.** Keep a copy or Git commit before experimenting. See [Studio](../guides/studio.md) for dragging, undo, and layout changes.

To hand control back, ask your agent to reread that same file from disk,
preserve your new label, existing IDs, relationships and comments, add one
component, and validate/render the saved result. Do not pass an older source
copy from before the Studio edit.

## 6. Publish the latest edit

Studio saves `input.yaml`, but it does not update the earlier exported SVG.
Stop the server with Ctrl+C, or open another terminal in the project directory,
and render the saved source again:

```bash
isotopo render diagrams/first-architecture/input.yaml ./diagrams/first-architecture
```

Open `diagrams/first-architecture/topology.svg` and confirm your last label change
appears. Keep `input.yaml` as the source you edit; `topology.yaml` is the copy
written by rendering. Do not alternate between these files as competing originals.

When returning to the agent, ask it to read `input.yaml` from disk before editing.
Its earlier conversation may contain a version from before your Studio changes.

You are done when the exported SVG reflects your latest change and you can locate
the source for the next edit. SVG is the static deliverable; YAML is the editable record.

<span id="give-your-agent-the-documentation" />

## Give the agent more context

- [Documentation index](https://iso-topology.mintlify.site/llms.txt) helps it find the right page; [full text](https://iso-topology.mintlify.site/llms-full.txt) is available when needed.
- [JSON Schema](../agent/schema/dsl.schema.json), [capabilities](../agent/CAPABILITIES.md), and [recipes](../agent/RECIPES.md) describe supported fields.
- [Prompt template](../agent/PROMPT_TEMPLATE.md) and the [drawing skill](https://github.com/NexusFox88/iso-topology/tree/main/skills) capture the longer workflow.

<span id="when-something-looks-wrong" />

## If setup stalls

| Symptom | Next check |
| --- | --- |
| Server not found | Configure the absolute `isotopo-mcp` executable path. |
| Tools missing | Reload the client and inspect its MCP server error log. |
| Repair rejects the input | Repair accepts YAML; D2 and JSON can still be rendered. |
| Snapshot fails | Install a supported rasterizer, or inspect the SVG manually. |
| Diagram is saved somewhere unexpected | Use an explicit `output_dir` on the server machine. |

Continue with [the agent workflow](../agent/workflow.md) or [a worked example](../gallery.mdx).

[简体中文](/zh/getting-started/00-onboarding)

<link rel="alternate" hrefLang="en" href="https://iso-topology.mintlify.site/getting-started/00-onboarding" />
<link rel="alternate" hrefLang="zh" href="https://iso-topology.mintlify.site/zh/getting-started/00-onboarding" />
