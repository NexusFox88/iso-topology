# Install iso-topology and draw the first diagram

For coding agents with local terminal and file access. The human describes the
architecture; you create and check the diagram source. Do not ask the human to
write YAML, configure a model for iso-topology, or learn its schema first.

For an installable drawing workflow, use the complete [draw-iso-diagram skill](https://github.com/NexusFox88/iso-topology/tree/main/skills/draw-iso-diagram). Follow the [skill installation guide](https://iso-topology.mintlify.site/agent/skill), preserve its references, and verify client discovery. Installing the skill and installing the renderer are separate steps; reuse a working engine.

1. Read the current [installation guide](https://iso-topology.mintlify.site/getting-started/01-install).
   Use its stable native installer, or its latest npm command if Node 20+
   and system tar are available. No npm account or Go toolchain is needed to use
   the published package. Respect the client's normal command approval settings.
   Prefer `npm install -g @nexusfox88/iso-topology@latest` when Node 20+ and
   system tar are available, or the native installer at the guide's latest URL.
   If global npm installation is unsuitable, use `npx --yes
   --package=@nexusfox88/iso-topology@latest isotopo <command>` throughout.
   npx does not put a standalone isotopo command on PATH. Verify which executable
   you are running; do not silently reuse an older native installation.
2. Run the installed CLI's `doctor`. It checks the native engine, MCP handshake
   and tool discovery; this alone is not a completed diagram task.
3. For MCP, follow the [client guide](https://iso-topology.mintlify.site/agent/clients)
   or merge the [portable stdio configuration](https://iso-topology.mintlify.site/agent/MCP)
   into the client's existing settings without replacing other servers. For
   Cline in VS Code, use MCP Servers → Configure → Configure MCP Servers. Cline
   CLI also supports `cline mcp install isotopo -- /absolute/path/to/isotopo-mcp`
   after native installation, or the latest npx command in the client
   guide. Start a new session after registration. On Windows use
   `npx.cmd` or the absolute executable path when the host needs it. Reload the
   connection and confirm the `iso_` tools are available. If this client cannot
   use local MCP, the installed CLI remains available; state which path you used.
4. Read `iso_capabilities` with `section="quickstart"`, then use the documented
   creation workflow to draw the human's architecture. If no architecture was
   supplied, ask for it instead of inventing their real system. Save output in
   the project folder, inspect the SVG and relevant diagnostics, and return
   links to both the SVG and the editable `.isotopo.json` project.
5. For a subsequent request, read the saved project and update it. Preserve
   existing IDs and deliberate manual placement. The human can open
   `isotopo studio path/to/project.isotopo.json` for visual refinement; wait for
   its save confirmation and reload that project before the next agent edit.
   For npx, open it with `npx --yes --package=@nexusfox88/iso-topology@latest
   isotopo studio path/to/project.isotopo.json`. Return the exact working command
   to the human, matching the installation route you actually used.

SVG rendering runs locally. The user's coding agent may have its own model
service and data policy. No additional model API key is required by the renderer.
Optional PNG snapshots need a supported rasterizer; SVG and Studio do not.

Source: [NexusFox88/iso-topology](https://github.com/NexusFox88/iso-topology).
License: Apache-2.0. Report reproducible installation issues through
[GitHub Issues](https://github.com/NexusFox88/iso-topology/issues).
