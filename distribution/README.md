# Release and installation channels

`release.json` owns the stable release version and npm name. Before a release:

1. Update that configuration and run `python3 distribution/sync.py`.
2. Regenerate docs (`go run ./tools/gen-docs` and `go run ./tools/gen-discovery`).
3. Run `python3 distribution/test-local.py`, core/Studio/docs gates, and PR CI.
4. Dispatch Release with the matching tag. The workflow refuses version drift.

GoReleaser publishes six native archives. `build.py` reads and checks those exact
archives, embeds their hashes in the npm package, and bundles the same MCP binaries
in MCPB. The workflow uploads installers, distribution.json, npm tarball, MCPB,
MCPB checksum and Registry server.json. It automatically runs published installer
and npm-download tests on Linux, macOS and Windows, and publishes Registry metadata
with GitHub OIDC. Review every downstream job before declaring success.

The version-pinned npm tarball can be used directly with npx even before npm registry
publication. To publish the registry package initially, an authorized maintainer
uses npm login and npm publish on the tested release tarball. Then configure that
package's trusted publisher as GitHub repository NexusFox88/iso-topology and
workflow npm.yml. The Publish verified npm launcher workflow requires that setup;
it stores no npm token. Registry publication is a separate channel and must be
verified explicitly. Never claim npm registry availability solely because a
GitHub tarball exists.

A failed channel can be retried for the same immutable bytes; do not overwrite
published package bytes. Code/packaging fixes require a new version.

Tests use disposable directories and actual native executables. The local npm
fixture replaces fetch only inside its test process; production always uses the
pinned GitHub release and embedded SHA-256. Published checks use real downloads.
No model API key is required; MCP protocol validation is separate from paid model
end-to-end evaluation or a desktop host's extension installation UI.
