# Release and installation channels

`release.json` owns the stable release version and npm name. Before a release:

1. Update that configuration and run `python3 distribution/sync.py`.
2. Regenerate docs (`go run ./tools/gen-docs` and `go run ./tools/gen-discovery`).
3. Run `python3 distribution/test-local.py`, core/Studio/docs gates, and PR CI.
4. Dispatch Release with the matching tag. The workflow refuses version drift.

GoReleaser publishes six native archives. `build.py` reads and checks those exact
archives, embeds their hashes in the npm package, and bundles the same MCP binaries
in MCPB. The workflow uploads installers, distribution.json, npm tarball, MCPB,
checksums, portable mcp-config.json and Registry server.json. It then publishes
the exact npm tarball, checks that its public SHA-512 integrity matches the
release, and only then publishes Registry metadata with GitHub OIDC. Published
installer and npm registry tests run on Linux, macOS and Windows. Review every
downstream job before declaring success.

The version-pinned npm tarball can be used directly with npx even before npm registry
publication. To publish the registry package initially, an authorized maintainer
uses `npm login --registry=https://registry.npmjs.org` and
`npm publish <tested-release-tarball> --registry=https://registry.npmjs.org`.
The package also pins its publish registry so a local download mirror cannot
redirect publication. Then configure that
package's trusted publisher as GitHub repository NexusFox88/iso-topology with
workflow release.yml (the calling workflow for regular releases and recovery).
For recovery, dispatch Release with existing_release=true and the existing tag;
it skips the build and uses the exact published artifacts through the same trust. The workflows store
no npm token. On the initial release, npm publication may wait for this bootstrap;
after manually publishing the reviewed tarball, rerun failed jobs. A new trusted
publisher must complete a successful publish within two days or npm expires it;
verify its status after the next patch release. A skipped duplicate publish does
not validate a new trust connection. An existing
version is accepted only when its metadata and bytes match exactly. Registry
publication is a separate channel and must be verified explicitly. Never claim
npm registry availability solely because a GitHub tarball exists.

A failed channel can be retried for the same immutable bytes; do not overwrite
published package bytes. Code/packaging fixes require a new version.

Tests use disposable directories and actual native executables. The local npm
fixture replaces fetch only inside its test process; production always uses the
pinned GitHub release and embedded SHA-256. Published checks use real downloads.
No model API key is required; MCP protocol validation is separate from paid model
end-to-end evaluation or a desktop host's extension installation UI.

The directory icon is generated from the existing brand SVG with
`resvg docs/assets/favicon.svg docs/assets/mcp-icon.png --width 400 --height 400`.
Regenerate it if the source logo changes.
