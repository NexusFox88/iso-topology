# iso-topology

Describe an architecture to your coding agent, see an SVG, then keep editing the
same project with the agent or in local Studio. This package starts the local
MCP server by default; it also provides the explicit CLI commands below.

## Connect your agent

Use the latest command and portable MCP configuration in the
[MCP guide](https://iso-topology.mintlify.site/agent/MCP). The runtime is `npx`
with arguments `--yes` and `@nexusfox88/iso-topology@latest`.

Ask your agent to draw your architecture, inspect the result, and return links
to the SVG and editable `.isotopo.json` project. For the next change, ask it to
read and edit that saved project. You do not need to write YAML.

## Open Studio or use the CLI

Without a global install, select the CLI explicitly:

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio
```

Or install globally, then use the bare commands below:

```bash
npm install -g @nexusfox88/iso-topology@latest
isotopo doctor
```

Keep npm's global executable directory on PATH. For npx, prefix each CLI command with `npx --yes --package=@nexusfox88/iso-topology@latest`.

The official Node launcher for the native iso-topology engine. Node 20+ and
`tar` (included in current macOS, Linux and Windows) are required. No Go toolchain
or model API key is needed. This is a CLI/MCP launcher, not a JavaScript renderer.

- `isotopo studio`: open a local editor; creates `architecture.yaml` only if absent.
- `isotopo studio existing.yaml`: edit your source with automatic file saving.
- `isotopo doctor`: check the local engine and MCP handshake/tool discovery.
- `isotopo render source.yaml out`: export SVG and editable source.
- `isotopo-mcp`: start the stdio MCP server for an agent client.
- `iso-topology`: the package-name alias for `isotopo-mcp`, used by directory-generated npx commands.

The first command downloads this package's exact GitHub release. Archive and
executable SHA-256 values are pinned inside the npm package. Later runs verify
and reuse the cache, including offline. Downloads and errors use stderr; MCP
stdout remains protocol-only. There is no postinstall script.

Cache: `~/.cache/iso-topology/<version>/<platform>`; override with
`ISOTOPO_CACHE_DIR`. Removing this cache does not delete diagrams. Install a new
package version to upgrade. Uninstall using `npm uninstall -g @nexusfox88/iso-topology`;
remove the cache separately if desired.

See https://iso-topology.mintlify.site/getting-started/01-install for native
installers, exact npx commands, Agent setup and release downloads.
