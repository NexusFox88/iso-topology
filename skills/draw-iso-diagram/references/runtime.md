# Runtime and installation

## Reuse before installing

If iso-topology MCP tools are connected, call `iso_capabilities` with
`section: quickstart`. A successful call establishes that this transport works;
no local CLI installation is needed merely to draw. Studio may need a local
executable separately. Do not switch tools or reinstall a working environment
without a concrete incompatibility.

For a terminal, check `isotopo --version`, then `isotopo doctor`. Record the
actual version in evaluation evidence. `doctor` checks the local runtime and
MCP initialization; it does not prove a coding agent completed a drawing task.
For additional syntax help use `isotopo capabilities --section quickstart`
(available since 0.23.8). Prefer `automatic_yaml` when present. The original
`example_yaml` demonstrates explicit geometry. The default full report is a
large vocabulary catalog, not a source schema. On older engines that lack this
section, use the official MCP quickstart or upgrade when needed; do not guess
the document structure from an icon inventory. Use command help for the installed contract; do not
assume every MCP parameter has an identically named CLI flag.

## Missing runtime

The official npm package is `@nexusfox88/iso-topology`, maintained in
[NexusFox88/iso-topology](https://github.com/NexusFox88/iso-topology/tree/main/distribution/npm).
Before its first installation, inspect the package identity and resolved version:

```bash
npm view @nexusfox88/iso-topology@latest name version repository.url dist.integrity mcpName --json
```

Check that the repository is `NexusFox88/iso-topology` and the MCP name is
`io.github.NexusFox88/iso-topology`. Stop on an unexpected identity. The published
launcher verifies downloaded archives and extracted executables against the
SHA-256 manifest bundled with that exact package; never bypass an integrity
failure. This checks release integrity, not an independent security endorsement.
`@latest` resolves the current release on first use; record the resulting version
and reuse the working installation for the task rather than upgrading mid-edit.

With Node.js 20+ and system `tar`, install once into an isolated local tool
folder (shown here as `.isotopo-runtime`). Keep it outside version control; do
not replace an existing application's package manifest or lockfile:

```bash
npm install --prefix .isotopo-runtime --ignore-scripts --save-exact @nexusfox88/iso-topology@latest
```

Before executing it, read `.isotopo-runtime/node_modules/@nexusfox88/iso-topology/package.json`
and `package-lock.json`. Confirm the installed name, version and repository match
the metadata inspected above, and the lockfile integrity matches `dist.integrity`.
If `latest` changed between inspection and installation, stop and inspect the new
release before executing it. The package needs no npm lifecycle scripts.

Run the installed CLI directly for this task:

```bash
node .isotopo-runtime/node_modules/@nexusfox88/iso-topology/bin/isotopo.cjs doctor
```

Reuse this same local command prefix for `design`, `validate` and `studio`.
Do not resolve `latest` again on each edit. The lockfile records the concrete
release while the installation command continues to select the latest version.
Installation executes third-party code on first use; integrity establishes
consistency with the selected release, not that the publisher cannot be compromised.
Never disable integrity checks, sandbox restrictions or approval requirements.

If the user explicitly prefers a persistent global CLI:

```bash
npm install -g --ignore-scripts @nexusfox88/iso-topology@latest
isotopo doctor
```

Without the prerequisites, consult the native installation path in the
[official guide](https://iso-topology.beauty/getting-started/01-install).
Native releases do not require Go or Node. Do not install Go or tell a user they
need it just to use the product. Follow the environment's execution permissions;
report actual network, platform or authentication failures instead of fabricating
an install. Stop repeated retries when the cause has not changed.

The package's default command starts the **stdio MCP server**, not the CLI:

```text
command: npx
args: ["--yes", "@nexusfox88/iso-topology@latest"]
```

This is a launch specification, not a universal client configuration file. Only
configure a client when requested; use its documented setup format. A skill can
use the CLI without adding any MCP server. No separate model API key is needed
for the renderer; the coding agent uses its existing model account.

## Terminal equivalents

For a new source file authored by the agent:

```bash
isotopo validate diagrams/architecture.yaml
isotopo design --purpose overview diagrams/architecture.yaml diagrams/architecture
```

`validate` exits 0 for no issues, 2 for warnings, and 3 for errors. Inspect the
issues: warnings alone do not prohibit producing an SVG. `design` exit 0 means
artifacts were written, not that all diagnostics or visual defects are resolved.

`design` writes `topology.svg`, `source.<format>`, `layout-state.json`,
`report.json` and `project.isotopo.json`. Do not promise `topology.html` or a
node gallery for this command; those belong to lower-level `render`.

For replay or an edited project, use the editing reference. Use `render` for an
explicitly authored composition; preserve its source and avoid silently applying
a different design workflow. Consult `isotopo render --help` for supported flags.

## Optional visual export

View the returned SVG directly, or rasterize that exact file using an available
SVG rasterizer. For example, with resvg installed:

```bash
resvg --width 960 diagrams/architecture/topology.svg diagrams/architecture/review.png
```

Do not make a rasterizer, browser, full source checkout, style-library checkout,
or external icon-search package a prerequisite for an SVG. Prefer built-in icons;
if none fit, use a verified semantic icon or a label without an icon.

### Headless clients

If the client skips skill discovery in an isolated session, use the installed
`draw-iso-diagram/SKILL.md` as the system prompt file. Claude Code supports
`--bare --system-prompt-file /path/to/draw-iso-diagram/SKILL.md`. Run from
the project directory with the local CLI on PATH. Allow workspace file tools
and the CLI commands listed in the skill. Keep the normal permission checks.
