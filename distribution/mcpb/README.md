# Native MCP server bundle

The bundle wraps the existing Go stdio server with a small Node launcher that selects
macOS/Linux/Windows and amd64/arm64. MCPB hosts supply Node (18+); users do not need Go.
The launcher does not download executables or translate the MCP protocol.

The bundle's version is the exact stable Go source tag. The v0.19.0 bundle
includes `iso_design`, portable source/layout projects, quality/display reports,
content-aware panels, persistent reading purpose, and the concise `iso_capabilities` quickstart response. The bundle smoke test checks purpose, panel content and exact project replay. It includes the MIT
notice for the adapted open-diagram ring-layout mechanism.
From v0.17.0, the Go module uses `github.com/NexusFox88/iso-topology`.
Earlier bundles remain tied to their original source tags; v0.16.0 does not
contain these later features.

## Build and verify

Use a clean checkout at an existing stable tag and a fresh output directory outside
that checkout. This script refuses mismatched tags or dirty sources.

```sh
python3 distribution/mcpb/build.py \
  --source /path/to/clean-release-checkout --tag v0.19.0 \
  --output /path/to/staging/iso-topology-0.19.0
mcpb validate /path/to/staging/iso-topology-0.19.0/manifest.json
mcpb pack /path/to/staging/iso-topology-0.19.0 \
  /path/to/artifacts/iso-topology-mcp-0.19.0.mcpb
mcpb unpack /path/to/artifacts/iso-topology-mcp-0.19.0.mcpb /path/to/unpacked
```

The initial package was validated/packed with `@anthropic-ai/mcpb@2.1.2`.
`provenance.json` records the source commit, Go compiler and each binary SHA-256.
After unpacking, launch the command from `manifest.json`, initialize MCP, list tools,
validate a small source and render it. Check process termination and stdout purity.
Cross-compilation alone is not runtime validation on the other platforms.

## Registry metadata and release policy

The official registry accepts MCPB artifacts hosted on GitHub Releases. Generate
`server.json` only after the bundle exists, with its SHA-256 as `fileSha256` and the
exact immutable release-asset URL as `identifier`. Use the current official schema
and `mcp-publisher validate server.json` before publication.

- Namespace: `io.github.NexusFox88/iso-topology`.
- Repository: `https://github.com/NexusFox88/iso-topology`.
- Transport: `stdio`; package type: `mcpb`; license: Apache-2.0.
- Never replace an already published asset in place or reuse a registry version
  for changed bytes. Make a new stable release when code or packaging changes.
- Adding the initial MCPB asset to an existing release must leave its existing
  binary archives and `checksums.txt` untouched. Publish a separate MCPB checksum.
- Verify the public download hash, query the registry record and run the package
  from the returned metadata before calling the distribution complete.
- The native CLI/Claude Code/Codex configuration remains supported; MCPB is an
  additional distribution format. Desktop host installation is a separate test
  from direct execution of the unpacked manifest command.

The official registry is a discovery index, not a guarantee of inclusion in a
particular client's curated directory. This repository does not claim otherwise.

## Automated registry publication

The manually dispatched `mcp-registry.yml` workflow runs only on this repository's
`main` branch. It downloads the exact asset in the committed `server.json`, checks
its SHA-256, exercises the Linux binary through the manifest, validates metadata,
and authenticates with GitHub OIDC. No PAT or additional stored secret is needed.
The workflow publishes metadata only; it cannot upload or replace release assets.
