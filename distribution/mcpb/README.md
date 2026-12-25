# Native MCP server bundle

The bundle wraps the existing Go stdio server with a small Node launcher that selects
macOS/Linux/Windows and amd64/arm64. MCPB hosts supply Node (18+); users do not need Go.
The launcher does not download executables or translate the MCP protocol.

Download the `.mcpb` bundle and `mcpb-checksums.txt` from the
[same release](https://github.com/NexusFox88/iso-topology/releases/latest).
Verify the bundle before opening it in a compatible desktop client.

```sh
shasum -a 256 -c mcpb-checksums.txt
```

For clients that start a local process, see the [stdio setup guide](https://iso-topology.beauty/agent/MCP).
