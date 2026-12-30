---
title: "One diagram, four interfaces"
sidebarTitle: "Runnable examples"
description: "Render a two-node diagram with the CLI, preview it over HTTP, validate it through MCP and embed it with Go."
---

Open a new directory with `isotopo` on your PATH. Run the first two sections in order. The remaining examples are independent. The diagram uses two D2 nodes and one directed connection.

## Validate and render

```bash
printf 'api -> db\n' > scene.d2
isotopo validate scene.d2
isotopo render --projection top scene.d2 out
```

Expect an empty `issues` array. Open `out/topology.svg` to see the connection from api to db. Use `out/topology.html` to inspect the interactive drawing.

## Save an editable baseline

```bash
isotopo design scene.d2 plan
isotopo review plan/project.isotopo.json plan/project.isotopo.json --json
```

This compares a project with itself. Check `connections.preserved` equals 1. After your next edit, replace the second path with the new project to see what changed.

## Preview over HTTP

In the same directory, start a local Studio server. Keep this terminal open.

```bash
ISOTOPO_PORT=8731 isotopo serve scene.d2
```

In another terminal in that directory, send the file with curl. Open `preview.json` and check that `svg` contains the drawing. This call leaves the file unchanged. Stop the server with Ctrl+C.

```bash
curl -fsS --data-binary @scene.d2 \
  'http://127.0.0.1:8731/api/render?format=d2&projection=top' > preview.json
```

## Call an MCP tool

Put `isotopo-mcp` on PATH. Send one JSON-RPC request on stdin. The response should contain `isError: false`.

```bash
printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"iso_validate","arguments":{"format":"d2","dsl":"api -> db"}}}' | isotopo-mcp
```

## Render in Go

Save this as `main.go` in a fresh directory. The library returns SVG text, diagnostics and an error. Keep diagnostics on stderr to produce a clean file.

```go
package main

import (
    "fmt"
    "os"

    isotopo "github.com/NexusFox88/iso-topology"
)

func main() {
    svg, issues, err := isotopo.RenderSource("d2", []byte("api -> db"))
    for _, issue := range issues {
        fmt.Fprintln(os.Stderr, issue.Path, issue.Message)
    }
    if err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
    fmt.Print(svg)
}
```

```bash
go mod init example.org/diagram
go get github.com/NexusFox88/iso-topology@latest
go run . > diagram.svg
```

Open `diagram.svg`. The module command downloads the latest release. For a checkout, run the example against the local module instead.
