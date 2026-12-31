package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestImportTraceListUsesBundledAdapter(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("needs Node 22+")
	}
	if exec.Command("node", "-e", "process.exit(+process.versions.node.split('.')[0] < 22 ? 1 : 0)").Run() != nil {
		t.Skip("needs Node 22+")
	}
	tmp := t.TempDir()
	t.Chdir(tmp)
	const raw = `{"data":[{"resourceSpans":[{"scopeSpans":[{"spans":[{"traceId":"private","spanId":"hidden","status":{"code":2}}]}]}]}]}`
	if err := os.WriteFile("trace file.json", []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if err := importTrace([]string{"jaeger", "trace file.json", "--list"}, &out, &stderr); err != nil {
		t.Fatal(err, stderr.String())
	}
	if strings.TrimSpace(out.String()) != `[{"trace":1,"spans":1,"errors":1}]` {
		t.Fatal(out.String())
	}
}

func TestStudioOnlyServesTraceBrowserModules(t *testing.T) {
	mux := http.NewServeMux()
	traceModules(mux)
	for _, name := range []string{"input.js", "hops.js", "projection.js", "report.js", "trace-import.js", "trace-import.css", "cli.mjs", "share.js", "package.json", "example/incident.json"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/trace/"+name, nil))
		if strings.HasPrefix(name, "example/") || name == "cli.mjs" || name == "share.js" || name == "package.json" {
			if w.Code != 404 {
				t.Fatalf("unexpected access to %s", name)
			}
			continue
		}
		if w.Code != 200 || w.Body.Len() == 0 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/") {
			t.Fatalf("invalid module %s", name)
		}
	}
}

func TestTraceImportUsage(t *testing.T) {
	var out, stderr bytes.Buffer
	if err := importTrace([]string{"jaeger", "--help"}, &out, &stderr); err != nil || !strings.Contains(out.String(), "--list") {
		t.Fatal(err, out.String())
	}
	for _, args := range [][]string{
		{"unknown"}, {"jaeger"}, {"jaeger", "sample.json"}, {"jaeger", "--out", "result"},
		{"jaeger", "trace.json", "--list", "--trace", "1"}, {"jaeger", "trace.json", "--mode", "unsupported", "--out", "review"},
	} {
		if err := importTrace(args, &out, &stderr); err == nil || stderr.Len() > 0 {
			t.Errorf("expected argument error before launching Node for %v", args)
		}
	}
}
