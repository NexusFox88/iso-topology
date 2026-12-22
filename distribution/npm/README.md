# iso-topology

**Create, edit and check 2.5D isometric architecture diagrams with your coding agent.**

iso-topology is an open-source architecture diagram tool with a local CLI, MCP
server and Studio editor. Describe a system to your agent, export an SVG, and keep
the editable project for the next change. Source and layout stay in local files.
Apache-2.0 licensed; no separate model API key is required by the renderer.

![A real 2.5D isometric architecture diagram showing a client, API, Redis, Postgres and background worker](https://raw.githubusercontent.com/NexusFox88/iso-topology/482d4e7941d0c9b4e346e88097964e2c8c69248e/docs/assets/articles/queue-edit/before.png)

A background-job system rendered by iso-topology. These services are the subject
of the drawing; you do not need to deploy them to create the diagram.

[View SVG](https://raw.githubusercontent.com/NexusFox88/iso-topology/482d4e7941d0c9b4e346e88097964e2c8c69248e/docs/assets/articles/queue-edit/before.svg) · [Download editable project](https://raw.githubusercontent.com/NexusFox88/iso-topology/482d4e7941d0c9b4e346e88097964e2c8c69248e/docs/assets/articles/queue-edit/before.isotopo.json) · [View source](https://github.com/NexusFox88/iso-topology/blob/482d4e7941d0c9b4e346e88097964e2c8c69248e/docs/assets/articles/queue-edit/before.yaml)

## Connect your agent

Already have a coding agent with terminal and file access? Install the official
`draw-iso-diagram` Skill from GitHub. Paste this into its chat:

```text
Install the complete draw-iso-diagram skill from:
https://github.com/NexusFox88/iso-topology-skills/tree/main/skills/draw-iso-diagram
Use it to draw my architecture in 2.5D, inspect it, and save an SVG and
an editable project in this folder. Ask me what system to draw if I
have not said. Show both files and the command to open local Studio.
```

Or install the Skill in your project folder yourself:

```bash
npx --yes skills@latest add NexusFox88/iso-topology-skills --skill draw-iso-diagram
```

Choose your agent and scope, then start a new session if needed. The Skill reuses
MCP or the CLI and guides renderer installation when required. You do not need to
create a Skill yourself or configure MCP before drawing with the CLI.
[Skill workflow and continued editing](https://iso-topology.beauty/agent/skill).

To configure local MCP yourself, use Node.js 20+ and system `tar`. First run this
in your terminal to download and check the engine before the client's startup timeout:

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo doctor
```

Merge the following entry into your client's **local stdio MCP server settings**,
preserving other servers. This is client configuration, not diagram source:

```json
{
  "mcpServers": {
    "isotopo": {
      "command": "npx",
      "args": ["--yes", "@nexusfox88/iso-topology@latest"]
    }
  }
}
```

On Windows, use `npx.cmd` if your client cannot resolve `npx`. Use its absolute
path if the client does not inherit your shell PATH. Restart the MCP connection
or start a new chat, then confirm the `iso_` tools are available. Clients with a
different configuration format can use the same command and arguments.

[Client-specific setup](https://iso-topology.beauty/agent/clients) · [Native installation without Node](https://iso-topology.beauty/getting-started/01-install) · [MCPB desktop bundle](https://github.com/NexusFox88/iso-topology/releases/latest)

## Draw a diagram

Describe the system in your agent's chat:

```text
Draw a 2.5D isometric architecture diagram with a client, API, Redis cache,
Postgres database and background worker. The API uses Redis and Postgres,
sends jobs to the worker, and the worker writes results to Postgres.
Save the SVG and editable .isotopo.json project in this folder.
Inspect the diagram and tell me about any remaining layout warnings.
```

Open the returned SVG. Keep the project: it contains diagram source and layout
state for the next edit. Your agent authors the source; you do not need to write
YAML. D2, YAML and JSON are supported, and diagrams can also use a top-down view.

## Edit the same project

Continue the conversation:

```text
Read the saved project. Add a queue between the API and worker, keeping
all existing node IDs and positions. Save a revised SVG and project,
check the result, and explain what changed.
```

![Before and after a queue is inserted between the API and worker, with the original five nodes in the same positions](https://raw.githubusercontent.com/NexusFox88/iso-topology/482d4e7941d0c9b4e346e88097964e2c8c69248e/docs/assets/articles/queue-edit/comparison.png)

This reproducible example reserves room in its starting layout. The edit adds one
node and replaces the API-to-worker connection with two connections:

```diff
- API → Worker
+ API → Queue
+ Queue → Worker
```

The relationship summary above is not the full YAML patch. The recorded checks
confirm that all **five existing node positions are unchanged** and reopening the
saved project produces identical SVG. The report records zero node overlaps and
connector crossings, with one unresolved route-clearance warning retained.

[Full source diff](https://github.com/NexusFox88/iso-topology/blob/482d4e7941d0c9b4e346e88097964e2c8c69248e/docs/assets/articles/queue-edit/change.diff) · [Revised SVG](https://raw.githubusercontent.com/NexusFox88/iso-topology/482d4e7941d0c9b4e346e88097964e2c8c69248e/docs/assets/articles/queue-edit/after.svg) · [Revised project](https://raw.githubusercontent.com/NexusFox88/iso-topology/482d4e7941d0c9b4e346e88097964e2c8c69248e/docs/assets/articles/queue-edit/after.isotopo.json) · [Verification results](https://github.com/NexusFox88/iso-topology/blob/482d4e7941d0c9b4e346e88097964e2c8c69248e/docs/assets/articles/queue-edit/verification.json) · [Reproduce the example](https://iso-topology.beauty/articles/edit-architecture-diagrams-with-ai)

## Adjust it in Studio

Open the project returned by your agent, replacing the path below with your file:

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio path/to/project.isotopo.json
```

Open the local URL printed in the terminal. Move and resize nodes, edit labels
and connections, and switch between isometric and top-down views. Wait for the
save confirmation, then ask your agent to read the saved project before the next
change. Export a fresh SVG to share the revised diagram.

Prefer a global install? It provides the bare `isotopo` and `isotopo-mcp` commands:

```bash
npm install -g @nexusfox88/iso-topology@latest
isotopo doctor
isotopo studio path/to/project.isotopo.json
```

Keep npm's global executable directory on PATH. With npx, keep the full
`npx --yes --package=@nexusfox88/iso-topology@latest isotopo` prefix for CLI commands.

### Use your own SVG logo

Double-click a service, open **Icon & Text → Icon**, choose **Browse…** or
**Replace…** and pick an SVG or PNG. Click **Update** and wait for Studio
to save. The image travels inside the editable `.isotopo.json` file.
A teammate with iso-topology installed can open it offline without your
original logo file.

[Try a project with an embedded logo](https://iso-topology.beauty/guides/studio#add-your-own-logo)
and check that the mark survives a queue insertion. A local file path in YAML
still needs the original file when you render the source again.

## Requirements and runtime details

- **Runtime:** Node.js 20+ and system `tar`; native installers are available without Node or Go.
- **Package type:** a launcher for the native CLI and MCP server, not a JavaScript rendering library. The package-name default starts MCP; the explicit `isotopo` executable runs CLI commands.
- **Local rendering:** SVG and Studio need no additional model API key. Your coding agent has its own model provider and data policy. Optional PNG export needs a supported rasterizer.
- **First launch:** downloads the matching GitHub release and verifies pinned archive and executable SHA-256 hashes. Later launches verify and reuse the native cache. There is no postinstall script; downloads and errors use stderr, leaving MCP stdout for protocol messages.
- **Offline use:** an already-installed native engine can render locally. npx may still need npm metadata; do not assume a fresh npx launch works offline.
- **Cache:** `~/.cache/iso-topology/<version>/<platform>`, overridable with `ISOTOPO_CACHE_DIR`. Removing it does not delete diagrams.
- **Upgrade:** use `@latest`, restart npx-based MCP connections, and rerun `isotopo setup <client>` after upgrading a global/native install if the client stores the engine's absolute path.
- **Uninstall:** `npm uninstall -g @nexusfox88/iso-topology` removes the global launcher. Remove the native cache separately if desired; keep your diagram projects.

[Website](https://iso-topology.beauty/) · [Installation guide](https://iso-topology.beauty/getting-started/01-install) · [GitHub](https://github.com/NexusFox88/iso-topology) · [Apache-2.0 license](https://github.com/NexusFox88/iso-topology/blob/main/LICENSE)

[Recorded Codex → Studio → Codex session: projects, checks and limits](https://iso-topology.beauty/agent/skill-session).
