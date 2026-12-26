package bridge

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

func sample(t *testing.T, ext string) string {
	t.Helper()
	b, err := os.ReadFile("../../../docs/assets/office-network/office-network" + ext)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
func run(t *testing.T, r Request) Response {
	b, e := json.Marshal(r)
	if e != nil {
		t.Fatal(e)
	}
	return Execute(b)
}
func TestPublishedViews(t *testing.T) {
	r := Request{Protocol: 1, Operation: "render", Format: "project", Source: sample(t, ".isotopo.json")}
	for projection, file := range map[string]string{"top": "-flat.svg", "iso": ".svg"} {
		r.Projection = projection
		x := run(t, r)
		if x.Error != nil {
			t.Fatal(x.Error)
		}
		if len(x.Connections) != 9 || x.Labels["build"] != "Build 02" || len(x.Model) != 9 || len(x.Nodes) != 9 || x.SVG != sample(t, file) || x.State != nil || x.Source != "" {
			t.Errorf("view %s changed or returned a write", projection)
		}
	}
	r.Operation = "edit"
	r.Edit = &iso.EditOp{Kind: "set-field", Target: "node", ID: "build", Fields: map[string]string{"label": "Runner 02"}}
	x := run(t, r)
	if x.Error != nil || !strings.Contains(x.Source, "Runner 02") || x.State == nil {
		t.Fatalf("failed edit %v", x.Error)
	}
}
func TestProtocol(t *testing.T) {
	for _, s := range []string{`{}`, `{"protocol":1,"operation":"delete"}`, `{"protocol":1,"operation":"render","projection":"flat"}`, `{"protocol":1,"operation":"render","format":"json","source":"{"}`, `{"protocol":1,"operation":"capabilities","extra":0}`, `{}{}`} {
		var b bytes.Buffer
		if Serve(strings.NewReader(s), &b) == nil || !json.Valid(b.Bytes()) || !strings.Contains(b.String(), `"error"`) {
			t.Error(s)
		}
	}
	if x := Execute([]byte(`{"protocol":1,"operation":"capabilities"}`)); x.Capabilities == nil || x.Capabilities.MaxNodes != 40 {
		t.Fatal(x)
	}
	if x := Execute(make([]byte, MaxRequest+1)); x.Error.Code != "limitExceeded" {
		t.Fatal(x)
	}
}
func TestSVGIsolation(t *testing.T) {
	for _, s := range []string{`<script/>`, `<g onclick="x"/>`, `<style data-isotopo-font="123">@import 'x'</style>`, `<image href="https://example.invalid/icon"/>`, `<path fill="url(//external)"/>`, `<foreignObject/>`} {
		if checkSVG("<svg>"+s+"</svg>") == nil {
			t.Error(s)
		}
	}
}

func TestEmbeddedAsset(t *testing.T) {
	for _, tc := range []struct {
		icon string
		ok   bool
	}{
		{`<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0h10v10z"/></svg>`, true},
		{`<svg><script>alert(1)</script></svg>`, false},
		{`<svg><image href="https://example.invalid/1.svg"/></svg>`, false},
	} {
		svg := `<svg><image href="data:image/svg+xml;base64,` + base64.StdEncoding.EncodeToString([]byte(tc.icon)) + `"/></svg>`
		if err := checkSVG(svg); (err == nil) != tc.ok {
			t.Fatalf("asset %v: %v", tc, err)
		}
	}
}

// Switching views and drafting edits must not mutate the cached baseline.
func TestSessionParity(t *testing.T) {
	var session Session
	source := sample(t, ".isotopo.json")
	r := Request{Protocol: 1, Operation: "render", Format: "project", Source: source}
	check := func() {
		t.Helper()
		b, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		got := session.Execute(b)
		want := Execute(b)
		a, _ := json.Marshal(got)
		z, _ := json.Marshal(want)
		if got.Error != nil || !bytes.Equal(a, z) {
			t.Fatalf("cached result diverged for %s %s: %v", r.Operation, r.Projection, got.Error)
		}
	}
	check()
	r.Projection = "top"
	check()
	r.Operation = "edit"
	r.Edit = &iso.EditOp{Kind: "set-field", Target: "node", ID: "build", Fields: map[string]string{"label": "Runner 02"}}
	check()
	r.Projection = "iso"
	check()
	r.Source = strings.Replace(source, "Build 02", "Build 03", 1)
	check()
	r.Source = source
	r.Operation = "render"
	r.Edit = nil
	check()
}

func TestPortEditMatchesPublicProject(t *testing.T) {
	b, err := os.ReadFile("../../../docs/assets/office-network/before.isotopo.json")
	if err != nil {
		t.Fatal(err)
	}
	r := Request{Protocol: 1, Operation: "render", Format: "project", Source: string(b)}
	x := run(t, r)
	if x.Error != nil || len(x.Connections) != 9 {
		t.Fatal(x.Error)
	}
	c := x.Connections[8]
	if c.FromRef != "sw_a.port-front" || c.ToRef != "build.port-back" || c.Index != 8 {
		t.Fatal(c)
	}
	r.Operation = "edit"
	r.Edit = &iso.EditOp{Kind: "set-field", Target: "edge", CI: c.Index, Fields: map[string]string{"from": "sw_b.port-right", "to": "build.port-left", "label": "C17 · B08"}}
	x = run(t, r)
	expected, err := iso.ParseDesignProject([]byte(sample(t, ".isotopo.json")))
	if err != nil || x.Error != nil || x.Source != expected.Source {
		t.Fatalf("unexpected patch: %v %v", err, x.Error)
	}
}
