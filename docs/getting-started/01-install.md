---
title: "Installation"
description: "Install the CLI, build from source, or add the Go library to your project."
---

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

These docs track `main`. Install `@main` to use the current documented feature
set, or `@latest` for the newest tagged release. Releases can lag behind `main`.
Source code and releases are maintained in [NexusFox88/iso-topology](https://github.com/NexusFox88/iso-topology).

## Prebuilt CLI and MCP server (no Go required)

The [GitHub releases](https://github.com/NexusFox88/iso-topology/releases)
provide both `isotopo` and `isotopo-mcp` for macOS, Linux and Windows, on
amd64 and arm64. Download the archive matching your OS and architecture and
the same release's `checksums.txt`. Verify the archive before extracting it.

For example, for the verified `v0.16.0` macOS Apple Silicon release, download
`isotopo_0.16.0_darwin_arm64.tar.gz` and `checksums.txt` from that release:

```bash
# Run in the download directory; this checks only the archive you downloaded.
shasum -a 256 isotopo_0.16.0_darwin_arm64.tar.gz
# Compare the complete digest with its line in checksums.txt, then:
tar -xzf isotopo_0.16.0_darwin_arm64.tar.gz
./isotopo capabilities
printf 'a -> b -> c\n' > first.d2
./isotopo render first.d2 ./out
```

On Linux use `sha256sum`; on Windows use `Get-FileHash -Algorithm SHA256`
and extract the ZIP. Add the extracted directory to PATH, or use absolute
binary paths in your [MCP client configuration](/agent/MCP).
Do not use a macOS binary on Linux or an amd64 binary on arm64 without a
compatible emulation environment.

Release binaries implement the tagged version. These docs track `main`, so
newer documented features can require a source build. SVG rendering works
without a browser or rasterizer; optional PNG export needs one of the
supported [rasterizers](/agent/MCP#tools).

## Source and library install paths

### A. `go install` (recommended for CLI users)

```bash
go install github.com/NexusFox88/iso-topology/cmd/isotopo@main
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

For reproducible builds, replace `@main` with a verified commit or release tag.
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
go get github.com/NexusFox88/iso-topology@main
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
rm "$(go env GOBIN)/isotopo"   # or: rm $HOME/go/bin/isotopo
```

The Go module cache for d2 / dependencies lives under
`$GOPATH/pkg/mod/`; cleaning that is optional (`go clean -modcache`).

## Next step

→ [`02-first-scene.md`](./02-first-scene.md) — render your first
multi-element architecture diagram.

[简体中文](/zh/getting-started/01-install)

<link rel="alternate" hrefLang="en" href="https://iso-topology.mintlify.site/getting-started/01-install" />
<link rel="alternate" hrefLang="zh" href="https://iso-topology.mintlify.site/zh/getting-started/01-install" />
