#!/usr/bin/env bash
# Verify a public revision without local replaces or the repository's module.
set -euo pipefail
revision="${1:-latest}"
module=github.com/NexusFox88/iso-topology
consumer_dir="$(mktemp -d)"
trap 'rm -rf "$consumer_dir"' EXIT
cd "$consumer_dir"
export GOWORK=off
export GOBIN="$consumer_dir/bin"
go mod init example.com/iso-topology-consumer
go get "$module@$revision"
cat > main.go <<'GO'
package main

import (
    "fmt"
    "strings"
    isotopo "github.com/NexusFox88/iso-topology"
    "github.com/NexusFox88/iso-topology/iso25d"
    "github.com/NexusFox88/iso-topology/yamledit"
)

func main() {
    svg, issues, err := isotopo.RenderSource("d2", []byte("api -> db\n"))
    if err != nil || !strings.Contains(svg, "<svg") {
        panic(fmt.Sprintf("render failed: %v %v", err, issues))
    }
    if got := yamledit.ReadPath(map[string]interface{}{"label": "API"}, "label"); got != "API" {
        panic(got)
    }
    var rect iso25d.ContentRect
    fmt.Printf("External consumer passed: SVG %d bytes, %T, YAML editing API\n", len(svg), rect)
}
GO
go mod tidy
go run .
go list -m -json "$module"
go install "$module/cmd/isotopo@$revision" "$module/cmd/isotopo-mcp@$revision"
go version -m "$GOBIN/isotopo"
go version -m "$GOBIN/isotopo-mcp"
printf 'api -> db\n' > scene.d2
"$GOBIN/isotopo" render scene.d2 out
test -s out/topology.svg
python3 - "$GOBIN/isotopo-mcp" <<'PY'
import json, select, subprocess, sys, time
p = subprocess.Popen([sys.argv[1]], stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True, bufsize=1)
def request(message):
    p.stdin.write(json.dumps(message) + '\n')
    p.stdin.flush()
    deadline = time.monotonic() + 20
    while time.monotonic() < deadline:
        if not select.select([p.stdout], [], [], max(0, deadline-time.monotonic()))[0]:
            break
        line = p.stdout.readline()
        if not line:
            raise RuntimeError('MCP server exited before responding')
        response = json.loads(line)
        if response.get('id') == message['id']:
            if 'error' in response:
                raise RuntimeError(response['error'])
            return response['result']
    raise TimeoutError(message['method'])
try:
    request({'jsonrpc':'2.0','id':1,'method':'initialize','params':{'protocolVersion':'2024-11-05','capabilities':{},'clientInfo':{'name':'module-smoke','version':'1'}}})
    p.stdin.write(json.dumps({'jsonrpc':'2.0','method':'notifications/initialized'})+'\n')
    p.stdin.flush()
    result = request({'jsonrpc':'2.0','id':2,'method':'tools/list','params':{}})
    names = {t['name'] for t in result['tools']}
    assert {'iso_capabilities','iso_render'} <= names, names
    print('Installed MCP handshake and tool discovery passed:', ', '.join(sorted(names)))
finally:
    p.terminate()
    try:
        p.wait(timeout=5)
    except subprocess.TimeoutExpired:
        p.kill()
        p.wait()
PY
