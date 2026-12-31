package bridge

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"reflect"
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

func TestWorkerEditPreview(t *testing.T) {
	initial := sample(t, ".isotopo.json")
	request := func(r Request) []byte {
		t.Helper()
		b, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	render := func(source, view string) []byte {
		return request(Request{Protocol: 1, Operation: "render", Format: "project", Source: source, Projection: view})
	}
	edit := request(Request{Protocol: 1, Operation: "edit", Format: "project", Source: initial,
		Edit: &iso.EditOp{Kind: "set-field", Target: "node", ID: "build", Fields: map[string]string{"label": "Runner 02"}}})
	prepare := func(s *Session) (iso.DesignProject, Response) {
		t.Helper()
		if x := s.Execute(render(initial, "top")); x.Error != nil {
			t.Fatal(x.Error)
		}
		x := s.EditSource(edit)
		if x.Error != nil || x.State == nil || x.SVG != "" || !strings.Contains(x.Source, "Runner 02") || s.prepared == nil || s.source != initial {
			t.Fatalf("edit should prepare a projection without replacing the baseline: %v", x.Error)
		}
		p, err := iso.ParseDesignProject([]byte(initial))
		if err != nil {
			t.Fatal(err)
		}
		p.Source, p.State = x.Source, *x.State
		return p, x
	}
	parity := func(s *Session, input []byte) {
		t.Helper()
		a, _ := json.Marshal(s.Execute(input))
		b, _ := json.Marshal(Execute(input))
		if !bytes.Equal(a, b) || s.prepared != nil {
			t.Fatal("preview and independent render disagree or stale preparation survived")
		}
	}
	t.Run("warnings survive projection switches and edits", func(t *testing.T) {
		p, err := iso.ParseDesignProject([]byte(initial))
		if err != nil {
			t.Fatal(err)
		}
		p.Source += "\nextraKeyForTest: true\n"
		raw, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		var s Session
		first := s.Execute(render(string(raw), "iso"))
		if first.Error != nil || len(first.Nodes) == 0 || len(first.Issues) == 0 || !strings.Contains(first.Issues[len(first.Issues)-1].Message, "extraKeyForTest") {
			t.Fatalf("missing source warning: %v %v", first.Error, first.Issues)
		}
		first.Nodes[0] = "changed"
		first.Issues[len(first.Issues)-1].Message = "changed"
		parity(&s, render(string(raw), "top"))
		x := s.EditSource(request(Request{Protocol: 1, Operation: "edit", Format: "project", Source: string(raw),
			Edit: &iso.EditOp{Kind: "set-field", Target: "node", ID: "build", Fields: map[string]string{"label": "Runner 02"}}}))
		if x.Error != nil || x.State == nil || !strings.Contains(x.Source, "extraKeyForTest") {
			t.Fatalf("warning source lost on edit: %v", x.Error)
		}
		p.Source, p.State = x.Source, *x.State
		raw, err = json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		parity(&s, render(string(raw), "iso"))
		parity(&s, render(string(raw), "top"))
	})
	for _, view := range []string{"iso", "top"} {
		t.Run(view, func(t *testing.T) {
			var s Session
			p, x := prepare(&s)
			want := Execute(edit)
			if want.Error != nil || want.SVG == "" || want.Source != x.Source || !reflect.DeepEqual(want.State, x.State) {
				t.Fatal("worker edit diverged from native edit")
			}
			b, _ := json.Marshal(p)
			parity(&s, render(string(b), view))
			if s.source != string(b) {
				t.Fatal("accepted preview not reusable")
			}
			parity(&s, render(initial, view))
		})
	}
	t.Run("label source and diagnostic parity", func(t *testing.T) {
		p, err := iso.ParseDesignProject([]byte(initial))
		if err != nil {
			t.Fatal(err)
		}
		p.Source = strings.ReplaceAll(strings.Replace(p.Source, "label: Build 02", "label: 'Build 02' # keep", 1), "\n", "\r\n")
		b, _ := json.Marshal(p)
		var s Session
		if x := s.Execute(render(string(b), "top")); x.Error != nil {
			t.Fatal(x.Error)
		}
		for _, tc := range []struct{ id, key, value string }{
			{"build", "label", "Runner: #2"},
			{"build", "label", "构建 · 02"},
			{"build", "label", "line\nbreak"},
			{"build", "label", ""},
			{"missing", "label", "Runner"},
			{"build", "unknown", "Runner"},
		} {
			r := request(Request{Protocol: 1, Operation: "edit", Format: "project", Source: string(b),
				Edit: &iso.EditOp{Kind: "set-field", Target: "node", ID: tc.id, Fields: map[string]string{tc.key: tc.value}}})
			got, want := s.EditSource(r), Execute(r)
			if !reflect.DeepEqual(got.Error, want.Error) || got.Source != want.Source || !reflect.DeepEqual(got.State, want.State) {
				t.Errorf("different worker edit for %q: got %v, want %v", tc, got.Error, want.Error)
			}
			if s.source != string(b) {
				t.Fatal("draft changed accepted source")
			}
		}
	})
	t.Run("layout changed by host", func(t *testing.T) {
		var s Session
		p, x := prepare(&s)
		for k := range x.State.Positions {
			delete(x.State.Positions, k)
			break
		}
		if s.prepared.matches(Request{Operation: "render", Source: p.Source, Format: p.Format}, &p.State) {
			t.Fatal("aliased layout state")
		}
		b, _ := json.Marshal(p)
		parity(&s, render(string(b), "iso"))
	})
	t.Run("different text and format", func(t *testing.T) {
		var s Session
		p, _ := prepare(&s)
		p.Source = strings.Replace(p.Source, "Runner 02", "Other 02", 1)
		b, _ := json.Marshal(p)
		parity(&s, render(string(b), "iso"))
		p, _ = prepare(&s)
		p.Format = "json"
		b, _ = json.Marshal(p)
		parity(&s, render(string(b), "top"))
	})
	t.Run("rejected request and undo", func(t *testing.T) {
		var s Session
		prepare(&s)
		parity(&s, []byte("{"))
		if s.source != initial {
			t.Fatal("invalid request changed the baseline")
		}
		prepare(&s)
		parity(&s, render(initial, "iso"))
	})
	t.Run("endpoint and error parity", func(t *testing.T) {
		var s Session
		if x := s.Execute(render(initial, "iso")); x.Error != nil {
			t.Fatal(x.Error)
		}
		for _, fields := range []map[string]string{
			{"from": "sw_a.port-front", "to": "build.port-back", "label": "C17 · A08"},
			{"to": "build.port-right"},
			{"label": "C17: route #2"},
			{"from": "missing.port-right"},
			{"from": "sw_a.port-front", "to": "build.port-invalid"},
		} {
			r := request(Request{Protocol: 1, Operation: "edit", Format: "project", Source: initial,
				Edit: &iso.EditOp{Kind: "set-field", Target: "edge", CI: 8, Fields: fields}})
			got, want := s.EditSource(r), Execute(r)
			if !reflect.DeepEqual(got.Error, want.Error) || got.Source != want.Source || !reflect.DeepEqual(got.State, want.State) || s.source != initial {
				t.Errorf("worker and native disagree for %v: got %v, want %v", fields, got.Error, want.Error)
			}
			if want.Error != nil && s.prepared != nil {
				t.Fatal("invalid port left a prepared preview")
			}
		}
	})
	t.Run("edited endpoints", func(t *testing.T) {
		var s Session
		prepare(&s)
		x := s.EditSource(request(Request{Protocol: 1, Operation: "edit", Format: "project", Source: initial,
			Edit: &iso.EditOp{Kind: "set-field", Target: "edge", CI: 8, Fields: map[string]string{"label": "C17 · A08", "from": "sw_a.port-front", "to": "build.port-back"}}}))
		if x.Error != nil || x.State == nil {
			t.Fatal(x.Error)
		}
		p, _ := iso.ParseDesignProject([]byte(initial))
		p.Source, p.State = x.Source, *x.State
		b, _ := json.Marshal(p)
		parity(&s, render(string(b), "top"))
	})
}

func TestReadingProjectKeepsPlanPorts(t *testing.T) {
	const src = `nodes:
  scene:
    shape: composite
    parts:
    - {id: ui, shape: rectangle, label: Editor}
    - {id: env, shape: rectangle, label: Runtime}
    connectors:
    - {from: ui, to: env, label: submit, arrow: triangle}
    - {from: env, to: ui, label: receive, arrow: triangle}
`
	doc, e := iso.ParseYAML([]byte(src))
	if e != nil {
		t.Fatal(e)
	}
	d, e := iso.DesignScene(doc, iso.DesignOptions{Previous: &iso.LayoutState{Version: 1, Presentation: "reading-v2"}})
	if e != nil {
		t.Fatal(e)
	}
	project, e := json.Marshal(iso.DesignProject{Version: 1, Format: "yaml", Source: src, State: d.State})
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range []string{"top", "iso"} {
		x := run(t, Request{Protocol: 1, Operation: "render", Format: "project", Source: string(project), Projection: v})
		if x.Error != nil || len(x.Connections) != 2 || x.SVG != d.Preview(v).SVG || strings.Count(x.SVG, `data-connector="`) != 2 {
			t.Fatalf("reading view %s: %v", v, x.Error)
		}
	}
}
