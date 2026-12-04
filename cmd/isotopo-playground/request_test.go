package main

import (
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"strings"
	"testing"
)

const example = `# keep the owner's comment
canvas: {background: "#fafbf7", projection: iso}
nodes:
  scene:
    shape: composite
    layout: {mode: auto, gap: 1.8}
    parts:
      - {id: api, shape: rectangle, label: API}
      - {id: db, shape: cylinder, label: Database}
    connectors:
      - {from: api, to: db, arrow: triangle}
`

func call(t *testing.T, src string, op *iso.EditOp) response {
	t.Helper()
	b, e := json.Marshal(request{Source: src, Op: op})
	if e != nil {
		t.Fatal(e)
	}
	return process(string(b))
}
func TestBrowserEditHandoffPreservesSource(t *testing.T) {
	first := call(t, example, &iso.EditOp{Kind: "set-field", Target: "node", ID: "api", Fields: map[string]string{"label": "Public API"}})
	if first.Error != "" || !strings.Contains(first.Source, "# keep the owner's comment") || !strings.Contains(first.SVG, "Public API") {
		t.Fatalf("rename: %+v", first.Error)
	}
	second := call(t, first.Source, &iso.EditOp{Kind: "add"})
	if second.Error != "" || len(second.Nodes) != 3 || !strings.Contains(second.Source, "Public API") {
		t.Fatal("source handoff lost a component or label", second.Error)
	}
	removed := call(t, second.Source, &iso.EditOp{Kind: "delete", Target: "node", ID: "db"})
	if removed.Error != "" || strings.Contains(removed.Source, "to: db") || len(removed.Nodes) != 2 {
		t.Fatal("node removal retained a dangling edge", removed.Error)
	}
}
func TestInvalidInputNeverReturnsExportableSVG(t *testing.T) {
	for _, src := range []string{"nodes: [", `nodes: {scene: {label: missing-shape}}`, strings.Repeat("a", maxSource+1), example + "\n# https://external.example/image.svg"} {
		r := call(t, src, nil)
		if r.Error == "" || r.SVG != "" {
			t.Fatal("invalid source returned a usable export")
		}
	}
	r := call(t, example, &iso.EditOp{Kind: "set-field", Target: "node", ID: "missing", Fields: map[string]string{"label": "lost"}})
	if r.Error == "" || r.Source != example || r.SVG != "" {
		t.Fatal("failed edit did not preserve the original source")
	}
}
func TestProjectionIsPersistedForExport(t *testing.T) {
	r := call(t, example, &iso.EditOp{Kind: "set-field", Target: "canvas", Fields: map[string]string{"projection": "top"}})
	if r.Error != "" {
		t.Fatal(r.Error)
	}
	doc, e := iso.ParseYAML([]byte(r.Source))
	if e != nil || doc.Canvas.Projection != "top" {
		t.Fatal("exported source lost projection")
	}
	designed, err := iso.DesignScene(doc, iso.DesignOptions{Previous: r.State})
	if err != nil || designed.Scene.SVG != r.SVG {
		t.Fatal("exported source does not reproduce the SVG")
	}
}

func TestBrowserDesignStateAndUndo(t *testing.T) {
	first := call(t, example, nil)
	if first.Error != "" || first.State == nil || first.Report == nil {
		t.Fatalf("missing design result: %s", first.Error)
	}
	apply := func(req request) response {
		t.Helper()
		b, _ := json.Marshal(req)
		r := process(string(b))
		if r.Error != "" {
			t.Fatal(r.Error)
		}
		return r
	}
	second := apply(request{Source: first.Source, Previous: first.State, Op: &iso.EditOp{Kind: "add"}})
	if strings.Contains(second.Source, "geom:") {
		t.Fatal("new browser node bypassed automatic family sizing")
	}
	for id, old := range first.State.Positions {
		p := second.State.Positions[id]
		if old.X != p.X || old.Y != p.Y {
			t.Fatalf("browser addition moved %s", id)
		}
	}
	reopen := apply(request{Source: second.Source, Previous: second.State})
	if reopen.SVG != second.SVG {
		t.Fatal("browser save/reopen changed drawing")
	}
	undo := apply(request{Source: first.Source, Previous: first.State})
	if undo.SVG != first.SVG {
		t.Fatal("browser undo changed drawing")
	}
}

func TestBrowserDesignPurposeAndContentHeader(t *testing.T) {
	source := `nodes:
  scene:
    shape: composite
    parts:
      - id: api
        shape: rectangle
        content:
          header: Orders
          rows: [Creates orders, Publishes events]
`
	raw, _ := json.Marshal(request{Source: source, Purpose: "explanation"})
	first := process(string(raw))
	if first.Error != "" || first.State == nil || first.State.Purpose != "explanation" || first.State.DisplayWidth != 1280 {
		t.Fatalf("purpose: %+v", first)
	}
	if len(first.Nodes) != 1 || first.Nodes[0].Label != "Orders" || first.Nodes[0].LabelField != "content.header" {
		t.Fatal("editor cannot find visible title")
	}
	raw, _ = json.Marshal(request{Source: first.Source, Previous: first.State, Op: &iso.EditOp{Kind: "set-field", Target: "node", ID: "api", Fields: map[string]string{first.Nodes[0].LabelField: "Regional orders"}}})
	next := process(string(raw))
	if next.Error != "" || next.State.Purpose != "explanation" || next.Nodes[0].Label != "Regional orders" || !strings.Contains(next.SVG, "Regional orders") {
		t.Fatal("body heading edit not preserved", next.Error)
	}
}
