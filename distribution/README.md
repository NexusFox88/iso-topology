# Release and installation channels

`release.json` owns the stable release version and npm name. Before a release:

1. Update that configuration and run `python3 distribution/sync.py`.
2. Rebuild the walkthrough ZIPs with `python3 tools/motion/pack.py` so each manifest records the release version. Commit the rebuilt ZIPs, then run `python3 tools/motion/pack.py --pin-downloads` to point the guides and redirects at that commit. Regenerate docs (`go run ./tools/gen-docs` and `go run ./tools/gen-discovery`).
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

## Normal publishing and recovery

The public npm package is live and the GitHub trusted publisher for
NexusFox88/iso-topology's `release.yml` is validated. Normal releases use OIDC;
maintainers do not need npm login or an npm token for each release. Check npm,
Registry and all three platform jobs before declaring completion. npm processing
can delay public visibility; verification waits up to fifteen minutes and still
rejects mismatched bytes.

For recovery, dispatch Release with `existing_release=true` and the existing tag.
It skips rebuilding and uses the immutable published artifacts. Identical npm
and Registry versions are retained; differing metadata or hashes fail closed.

## First-time setup for a new package

Only a new package or replacement trust needs bootstrap: authenticate its owner,
publish the reviewed release tarball, then configure the GitHub trusted publisher
for the calling workflow `release.yml`. Complete npm-required 2FA manually.
Verify the first actual OIDC publication and the trust's Valid status; skipping
an already-published version does not validate a new connection.

## User-facing installation documentation

Installation commands use `@latest` and native `/releases/latest/download/`
installer URLs. `distribution/sync.py` generates the shared onboarding blocks.
Release archives, checksums and official Registry metadata retain exact versions
for integrity and reproducibility. Never replace those records with `latest`.
Global npm and native installation expose bare CLI commands; npx instructions
must retain the explicit package/CLI prefix through doctor, render and Studio.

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
