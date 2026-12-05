# iso-topology

The official Node launcher for the native iso-topology engine. Node 20+ and
`tar` (included in current macOS, Linux and Windows) are required. No Go toolchain
or model API key is needed. This is a CLI/MCP launcher, not a JavaScript renderer.

- `isotopo studio`: open a local editor; creates `architecture.yaml` only if absent.
- `isotopo studio existing.yaml`: edit your source with automatic file saving.
- `isotopo doctor`: check the local engine and MCP handshake/tool discovery.
- `isotopo render source.yaml out`: export SVG and editable source.
- `isotopo-mcp`: start the stdio MCP server for an agent client.

The first command downloads this package's exact GitHub release. Archive and
executable SHA-256 values are pinned inside the npm package. Later runs verify
and reuse the cache, including offline. Downloads and errors use stderr; MCP
stdout remains protocol-only. There is no postinstall script.

Cache: `~/.cache/iso-topology/<version>/<platform>`; override with
`ISOTOPO_CACHE_DIR`. Removing this cache does not delete diagrams. Install a new
package version to upgrade. Uninstall using `npm uninstall -g <package-name>`;
remove the cache separately if desired.

See https://iso-topology.mintlify.site/getting-started/01-install for native
installers, exact npx commands, Agent setup and release downloads.
