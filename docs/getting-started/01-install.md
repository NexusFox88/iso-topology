---
title: "Installation"
description: "Install the CLI, build from source, or add the Go library to your project."
---

New configurations share usage statistics by default. Set `ISOTOPO_TELEMETRY=0` before first use or run `isotopo telemetry disable` to keep reporting off. [Privacy settings](/privacy)

To draw in your editor, [install the VS Code extension](https://marketplace.visualstudio.com/items?itemName=NexusFox88.iso-topology) and [make your first connection](/integrations/vscode), or [open a project in Cursor](/integrations/cursor). The extension includes its renderer. The steps below set up terminal and agent workflows.

{/* distribution:start */}
## Install the stable release — v0.36.0

No Go toolchain or model API key is required. Choose the entry point for your workflow.

| Entry point | Method |
| --- | --- |
| Local Studio / CLI | Use the native installer below |
| Node / npx | Use the latest npm package below |
| Agent | [MCP + Skill](/agent/MCP) |
| Application integration | Go library below and [SDK preview for Node.js, React and Vue](https://github.com/NexusFox88/iso-topology/tree/main/integrations/sdk) |

### macOS / Linux

```bash
curl -fsSL https://github.com/NexusFox88/iso-topology/releases/latest/download/install.sh -o install-isotopo.sh
sh install-isotopo.sh
export PATH="$HOME/.local/bin:$PATH"
isotopo doctor
isotopo studio
```

The installer detects your CPU, verifies the archive SHA-256, and installs both executables into your user directory. It does not use sudo or edit your shell profile. Use `--dir` for a different directory or `--version` for another stable release.

### Windows PowerShell

```powershell
Invoke-WebRequest https://github.com/NexusFox88/iso-topology/releases/latest/download/install.ps1 -OutFile install-isotopo.ps1
./install-isotopo.ps1
$env:Path = "$env:LOCALAPPDATA\iso-topology\bin;$env:Path"
isotopo doctor
isotopo studio
```

Use `-InstallDir` and `-Version` to customize. If your local policy blocks downloaded scripts, use the manual release archive below.

### Node / npm

With Node 20+ and system tar already available, install in your terminal. Otherwise use the native installer above.

```bash
npm install -g @nexusfox88/iso-topology@latest
isotopo doctor
isotopo studio
```

This provides isotopo and isotopo-mcp commands. If they are not found, add the npm global executable directory to PATH, or use npx below without global installation permissions.

### Node / npx

Requires Node 20+ and system tar. This npm package is a CLI/MCP launcher, not a frontend rendering SDK.

```bash
npx --yes --package=@nexusfox88/iso-topology@latest isotopo studio
```

The first run downloads the matching native engine and verifies SHA-256 values pinned in the package. Later runs reuse the verified cache, including offline. There is no postinstall script.

Replace `studio` with `doctor` to check the setup, or with `render input.yaml out` to render a diagram.

MCP clients use `npx --yes @nexusfox88/iso-topology@latest`; the package default starts MCP. Studio/CLI use the explicit `isotopo` entry above.

If the npm registry is unavailable, the same versioned release package remains available:

[Open the latest release to download the npm tarball or native installer](https://github.com/NexusFox88/iso-topology/releases/latest).

### Edit, upgrade and uninstall

`isotopo studio` creates a starter only when architecture.yaml does not exist in the current directory. Existing files are preserved. Use `isotopo studio existing.yaml` for your file. Open the URL printed in the terminal; accepted edits auto-save to source. Stop with Ctrl+C.

Upgrade: stop Studio and rerun the installer for the desired version; rerun `npm install -g @nexusfox88/iso-topology@latest` for a global npm install, or use `@latest` with npx; rerun `isotopo setup <client>` for native-path configurations, or restart npx-based MCP connections to load the update. Uninstall: for global npm run `npm uninstall -g @nexusfox88/iso-topology`; for native installation remove isotopo and isotopo-mcp from the install directory (.exe on Windows). The npm engine cache is ~/.cache/iso-topology and can be removed separately. Your diagram files are kept.

### Manual download

[Download v0.36.0 native archives, checksums and MCPB](https://github.com/NexusFox88/iso-topology/releases/tag/v0.36.0).

macOS, Linux and Windows each have amd64 and arm64 builds. SVG needs no extra renderer; PNG needs an optional rasterizer.
{/* distribution:end */}


This is step 1 of 5. By the end of the series you'll have a real
iso architecture diagram in your repo.

iso-topology is a single Go binary plus an importable Go library. No
runtime dependencies beyond what the Go toolchain provides — all
external libraries (yaml, d2, freetype, …) are pure Go and statically
linked into the binary.

## Upgrading to v0.17.0

v0.17.0 is the first release using `github.com/NexusFox88/iso-topology` as the
Go module path. For an existing Go application, update the module prefix in
imports and `go.mod`, including `/iso25d` and `/yamledit` imports, then run
`go mod tidy` and your application tests. Reinstall the CLI and MCP server using
the commands below. Package names, exported APIs, command names and diagram
formats are unchanged. Earlier release tags keep their original module identity.

## Requirements

- **Go 1.25 or later** when building from source or using the Go library. Prebuilt binaries do not require Go.
- macOS, Linux, or Windows
- No CGO, no C compiler, no system fonts required

## Which version to install

Use the stable release above for ordinary use. Go users can use `@latest` for
the newest tag; use `@main` only when deliberately testing unreleased source.
Source code and releases are maintained in [NexusFox88/iso-topology](https://github.com/NexusFox88/iso-topology).

## Prebuilt CLI and MCP server (no Go required)

Use the stable installer above, or download your platform archive and `checksums.txt` from the same release. Verify the complete SHA-256 before extracting. Add both executables to PATH; use absolute paths in MCP clients that do not inherit shell PATH.

## Source and library install paths

### A. `go install` (for Go users)

```bash
go install github.com/NexusFox88/iso-topology/cmd/isotopo@latest
```

Go installs into `go env GOBIN` when set; otherwise it uses the `bin` directory
under `go env GOPATH`. The usual default is `$HOME/go/bin`, but custom Go
configurations can use a different path.

For the default path, enable it in your current macOS/Linux shell:

```bash
export PATH="$HOME/go/bin:$PATH"
isotopo capabilities
```

Add that `export` line to your shell profile to keep it in future sessions.
For Windows PowerShell with the default path:

```powershell
$env:Path += ";$HOME\go\bin"
isotopo capabilities
```

Add the same directory to your user PATH in Windows settings for future sessions.
The verification command should print a JSON capability description. If it is
not found, check `go env GOBIN GOPATH` and add the actual binary directory.

For reproducible builds, replace `@latest` with a verified commit or release tag.
Keep the source and documentation version together; a tag may predate these docs.

### B. Clone & build (for hacking on the renderer)

```bash
git clone https://github.com/NexusFox88/iso-topology
cd iso-topology
go build -o isotopo ./cmd/isotopo
./isotopo render samples/topology/microservice/input.d2 ./out
```

Run the test suite:

```bash
go test ./...
```

The suite checks sample SVG fixtures, layout, routing, editing, and export behavior.
Runtime depends on the machine and available cache.

### C. Library import (use as a Go module)

In another Go project:

```bash
go get github.com/NexusFox88/iso-topology@latest
```

```go
import isotopo "github.com/NexusFox88/iso-topology"

func renderScene(yamlBytes []byte) (string, error) {
    doc, err := isotopo.Parse(yamlBytes)
    if err != nil {
        return "", err
    }
    return isotopo.RenderWithCanvas(
        doc.Scene(),
        doc.Theme,
        doc.Canvas,
        doc.Annotations,
    ), nil
}
```

See the [API reference](../reference/api.md) for the full library API surface.

## Dependency note: d2

`.d2` input support pulls in `oss.terrastruct.com/d2 v0.7.1` (pinned).
The d2 module is pure Go too — `go install` or `go build` will fetch
it transparently from the public module proxy. Nothing else to do.

If you need to track d2 HEAD for local development:

```go.mod
// uncomment in go.mod
replace oss.terrastruct.com/d2 => ../path/to/d2/repo
```

## Verifying the install

```bash
# Quick "everything is wired" check
isotopo capabilities | jq '{version, shapes: (.shapes | length)}'

# Round-trip render
echo 'a -> b -> c' > /tmp/test.d2
isotopo render /tmp/test.d2 /tmp/test-out
ls /tmp/test-out
# topology.svg, topology.html, topology.d2, nodes/
```

## Uninstall

```bash
bin="$(go env GOBIN)"
if [ -z "$bin" ]; then bin="$(go env GOPATH)/bin"; fi
ls -l "$bin/isotopo"
rm -i "$bin/isotopo"
```

The Go module cache for d2 / dependencies lives under
`$GOPATH/pkg/mod/`; cleaning that is optional (`go clean -modcache`).

## Next step

→ [`02-first-scene.md`](./02-first-scene.md) — render your first
multi-element architecture diagram.

[简体中文](/zh/getting-started/01-install)

<link rel="alternate" hrefLang="en" href="https://iso-topology.beauty/getting-started/01-install" />
<link rel="alternate" hrefLang="zh" href="https://iso-topology.beauty/zh/getting-started/01-install" />
