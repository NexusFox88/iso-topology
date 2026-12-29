# Release guide

Choose the artifact that changed. The core release and each integration have
independent versions. A merge to `main` runs checks. A maintainer starts the
[core release](#release-the-core) separately.

| Deliverable | Version source | How it reaches users |
| --- | --- | --- |
| CLI, Studio, MCP server, Go module | [release.json](release.json) | [Release](../.github/workflows/release.yml) creates the Git tag, GitHub release, installers, npm launcher and MCP bundle, then distributes to npm and the MCP Registry. |
| VS Code and compatible desktop editors | [Extension manifest](../integrations/vscode/package.json) | Platform-specific VSIX files. Submit to Visual Studio Marketplace and Open VSX separately. |
| JavaScript and TypeScript SDK | [SDK manifest](../integrations/sdk/package.json) | A separate npm package. Framework examples consume the SDK. |
| Obsidian desktop | [Plugin manifest](../integrations/obsidian/manifest.json) and [compatibility map](../integrations/obsidian/versions.json) | Plugin release assets and community directory review. |
| MkDocs | [Python project](../integrations/mkdocs/pyproject.toml) | Wheel and source distribution for PyPI. |
| NetBox importer | [Importer build](../integrations/netbox/build.mjs) and source commit | Versioned archive with an offline example. |

[Integration contracts](../.github/workflows/integrations.yml) builds and tests
previews. Store submissions and SDK or PyPI publication are separate steps.
Use the [public preview downloads](https://github.com/NexusFox88/iso-topology-diagrams-example/releases/tag/handoff-preview.1)
as an example of distributing archives with checksums.

## Release the core

### Prepare the candidate

1. Set the stable version in [release.json](release.json) to `X.Y.Z`. Run
   `python3 distribution/sync.py` from the repository root. Review the npm
   manifest, both installers and the English and Chinese installation pages.
2. Use the tool versions from [documentation CI](../.github/workflows/docs.yml),
   including PyYAML for the offline examples. Run the checks below and the [additional checks for the change](../CONTRIBUTING.md#before-submitting).
   Include regenerated files in the candidate. Inspect the examples named in
   the release notes.
3. After merge, check that the successful CI runs and the current `main` head
   refer to the same commit. Check again if another change lands. Confirm that
   the proposed `vX.Y.Z` tag and public package version are unused.

```sh
python3 distribution/sync.py --check
python3 distribution/test-local.py
scripts/check.sh core
scripts/check.sh docs
```

### Publish from main

Open [Release → Run workflow](https://github.com/NexusFox88/iso-topology/actions/workflows/release.yml).
Select `main`, enter the matching `vX.Y.Z` tag, leave `existing_release` off
and provide Markdown release notes. Include a runnable example, compatibility
changes and links to the relevant guides. The workflow creates the tag itself.

```text
main commit → tag → GitHub Release → native archives, installers, npm tarball, MCPB
                │                         │
                └─ Go module              └─ npm launcher ┬─ MCP Registry
                                                          └─ public install tests
```

The [npm job](../.github/workflows/npm.yml) verifies the release tarball
before publishing through trusted publishing. The [registry job](../.github/workflows/mcp-registry.yml)
checks the public npm package, MCPB hash and server metadata. The
[installation job](../.github/workflows/installation.yml) exercises Linux
and Windows by default. Record any native macOS test separately from a cross-build.

### Verify the public version

Use an empty directory outside the checkout and a fresh cache. Set `VERSION`
to the numeric release version. Select the CLI explicitly because the package's
default command starts the MCP server.

```sh
: "${VERSION:?Set VERSION to X.Y.Z}"
gh release view "v$VERSION" --repo NexusFox88/iso-topology
npm view "@nexusfox88/iso-topology@$VERSION" version dist.integrity
npm view @nexusfox88/iso-topology dist-tags.latest
npx --yes --package="@nexusfox88/iso-topology@$VERSION" isotopo version
npx --yes --package="@nexusfox88/iso-topology@$VERSION" isotopo doctor
```

- Match the tag, public npm version and installed version. Check `latest`
  when promoting the current stable build. Compare the [MCP Registry record](https://registry.modelcontextprotocol.io/v0.1/servers/io.github.NexusFox88%2Fiso-topology/versions/latest)
  with the release's `server.json`. In a local MCP client, list tools and render
  a sample. Open a copy in Studio, save a small edit and reopen it.
- Once the website has deployed, manually run [Verify published release and documentation](../.github/workflows/verify-release.yml)
  with the same tag. It tests an external Go consumer and selected production
  assets. For site changes, also run [Published documentation audit](../.github/workflows/seo-audit.yml)
  and follow the changed download links from both language versions.

## Publish an integration

Pick a successful [Integration contracts run](https://github.com/NexusFox88/iso-topology/actions/workflows/integrations.yml)
for the intended source commit. Check the package ID, version, target,
licenses, bundled engine or required bridge protocol, and checksum. Keep the
tested files and their hashes together. CI artifacts expire. For a public
preview, attach the tested archives and `SHA256SUMS` to a versioned GitHub
prerelease and link to that release.

For each public channel, install the exact version in a clean profile or
project. Record the public URL, version, platform and observed result in the
release or workflow summary. Label a download **preview** and a submission
**pending review** until users can actually install it through that channel.

### VS Code and Open VSX

Both registries use `NexusFox88.iso-topology`. Keep the [desktop manifest](../integrations/vscode/package.json)
and the [repository](https://github.com/NexusFox88/iso-topology) under the same publisher.
An engine release does not publish a desktop extension.

#### Publish from main

1. Set a new stable extension version in the desktop manifest. Merge the change
   after Integration contracts passes. In [Desktop extension release](../.github/workflows/publish-vscode.yml),
   select `main`, enter that exact version without a leading `v`, and run
   `rehearse`. Review the Linux editor screenshots, source SHA and three checksums.
2. Run `publish` on the same commit. Select `marketplace`, `open-vsx` or `both`.
   The run builds once on Linux for macOS arm64, Linux x64 and Windows x64.
   It installs the Linux VSIX in a fresh VS Code profile before either upload.
   Both registries receive the same tested files. The job checks all existing
   targets first. An exact match is skipped. A conflicting checksum stops publication.
3. Check the public download job for each registry. It checks the exact version,
   platform and SHA-256 for all three downloads, then installs the downloaded
   Linux VSIX, edits the Office project and exports both views. Keep the run URL,
   checksums and screenshots with the release. Linux tests do not establish native
   macOS or Windows behavior.
4. Once both channels are public, preserve the three checksum lines from the
   release artifact as `distribution/vscode/<version>.sha256` for future audits.
   Never replace an existing checksum to silence a mismatch. Use `audit` to
   recheck downloads without publishing. With no saved checksums the workflow
   builds comparison packages. Archive metadata can differ between builds.
   The 0.2.0 checksums identify the original three VSIX files submitted to both
   registries. They also block any automated re-upload of that version.

If a store is slow, check its dashboard before retrying. Re-run failed jobs
in the original run to reuse the exact artifacts. If a version is inactive,
resolve the registry review before trying to publish again. Never delete an
existing version as a recovery step. Use a new patch for a changed package.

#### Publisher access and recovery

| Registry | Account and recovery | Trusted publishing |
| --- | --- | --- |
| [Visual Studio Marketplace](https://marketplace.visualstudio.com/manage/publishers/NexusFox88) | A Microsoft account with publisher access. An owner manages membership and can revoke a workflow policy. | In Trusted Publishing, create a GitHub Actions policy for the release workflow below. [Microsoft guide](https://code.visualstudio.com/api/working-with-extensions/publishing-extension#secure-automated-publishing) |
| [Open VSX](https://open-vsx.org/user-settings/profile) | Sign in with GitHub, link the matching [Eclipse account](https://accounts.eclipse.org/user/edit) and sign the publisher agreement. Claim namespace ownership and confirm an active extension version. | Register the extension under [Trusted Publishers](https://open-vsx.org/user-settings/trusted-publishers). A contributor cannot set this up. [Open VSX guide](https://github.com/eclipse-openvsx/openvsx/wiki/Trusted-Publishing) |

Bind each policy to owner `NexusFox88`, repository `iso-topology`, workflow
`publish-vscode.yml` and environment `extension-production`. Restrict that
GitHub environment to the `main` branch and exclude tags. Only the publishing
job needs `id-token: write`. Never store personal account details, browser
sessions or access tokens in the repository. If a policy stops matching,
check the workflow filename and environment on both sides before changing it.
For a first publication, use the owner dashboards and the same verified VSIX
files. Open VSX can accept an upload before activating it.

#### Local checks and editor discovery

Run `npm ci --prefix integrations --ignore-scripts --no-audit --no-fund`
and `bash integrations/vscode/package.sh stable` on each target or set
`CGO_ENABLED=0`, `GOOS` and `GOARCH` for cross-compilation. Omitting
`stable` builds a preview. Run `python3 -m unittest discover -s integrations/vscode`.
To check public files, run `python3 integrations/vscode/registry.py audit 0.2.0 --store marketplace`
or substitute `open-vsx` and the current manifest version.

Search for `@id:NexusFox88.iso-topology` in each editor. In Cursor use a
Classic editor window (`cursor --classic`). Record discovery and installation
from a VSIX separately. In a trusted local folder follow the
[Office walkthrough](../integrations/vscode/README.md), undo a device edit,
save and reopen, and export both projections.

### SDK and documentation frameworks

- Confirm publish access for `@nexusfox88/iso-topology-sdk`. Configure
  [npm trusted publishing](https://docs.npmjs.com/trusted-publishers/) for the
  SDK's own publishing workflow when automating it. The CLI grant covers a
  different package.
- Download `sdk-preview` and [verify the kit](../integrations/distribution/README.md)
  against the run summary. Publish the verified SDK tarball with public access.
  Use an explicit preview tag such as `--tag next` for alpha builds. Reserve
  `latest` for stable SDK releases.
- Install by exact package version in a new Node project. Run the
  [Node and browser examples](../integrations/sdk/README.md) with the matching
  CLI and worker assets. Build the affected [framework examples](../integrations/examples/)
  against the registry package and check the built pages without workspace links.

### Obsidian, MkDocs and NetBox

| Channel | First publication and updates | Check after download |
| --- | --- | --- |
| [Obsidian](../integrations/obsidian/) | [Connect the repository owner](https://docs.obsidian.md/community-directory/set-up-and-claim). Use a plugin repository with a root manifest. Match the release tag to the manifest version without a `v` prefix. Attach built `main.js`, `manifest.json` and `styles.css` individually. [Submit the first version](https://docs.obsidian.md/plugins/releasing/submit-plugin) for review. | Install through Community plugins in a clean desktop vault. Edit a diagram, reopen the note and check the saved source. |
| [MkDocs](../integrations/mkdocs/) | For automation, bind [PyPI trusted publishing](https://docs.pypi.org/trusted-publishers/creating-a-project-through-oidc/) to the actual repository and publishing workflow. Publish the tested wheel and source archive for `mkdocs-iso-topology`. | Install the exact PyPI version in a fresh virtual environment with Node and the CLI available. Run `mkdocs build --strict` in the office example and trace C17 to B08 offline. |
| [NetBox](../integrations/netbox/) | Package the importer and fixture from the same commit. Publish a checksummed archive with the required CLI version. | Import the sample snapshot, apply the documented cable change and confirm only C17 changes while the logical view stays identical. |

## Automate a new channel

Use the [npm workflow](../.github/workflows/npm.yml) as a model for separating
a verified build from distribution. For each integration, keep its publish
job independent of the core tag and of other stores.

1. **Build once.** Select a trusted commit, package all advertised targets
   and save the source SHA, package ID, version, release channel and hashes.
   Run tests on the files that will ship. Keep publish credentials out of PR jobs.
2. **Publish by version.** Serialize uploads per package and channel. Enable
   the publisher only after account setup and first-party agreements are
   complete. Compare any existing version with the candidate before retrying.
3. **Install from the public channel.** Resolve the exact version in a clean
   environment. Exercise one real edit, export or import as described above.
   Keep the listing and installation results separate for each platform.
4. **Update the entry points.** Link the verified package from its integration
   README and the relevant English and Chinese guides. For generated install
   sections edit [sync.py](sync.py) and regenerate both pages. Retry those
   instructions from outside the source tree.

## Recover a partial release

| Observation | Next action |
| --- | --- |
| Tag exists but the GitHub release or required files are missing | Inspect the failed build and compare the tag with the intended commit. Stop distribution until the assets are complete and verified. Preserve the tag and use a new patch version for corrected bits. |
| GitHub assets are complete but npm or downstream distribution failed | Inspect the public version and integrity first. For matching assets, run **Release** again on `main` with the original tag and `existing_release` enabled. This skips tag creation and builds. |
| Only the MCP Registry or installation check failed | Dispatch the affected workflow on `main` with the original tag. Enable `npm_registry` for a public installation check. |
| A published package differs from the tested file | Stop promotion. Point users to the previous verified version, fix the package, bump its version and repeat the clean install. Preserve published tags and checksums. |
| A store is reviewing a submission or a page is still cached | Check the submission status and exact version URL before retrying. Keep the verified download available and recheck the public listing after propagation. |

Keep credentials in the publishing platform or scoped CI secrets. Prefer
short-lived identity grants where supported. Keep private account details,
sign-in challenges and tokens out of release notes, artifacts and logs.
