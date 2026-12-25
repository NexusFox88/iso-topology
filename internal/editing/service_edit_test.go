package editing

import (
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

func TestCloudPlacement(t *testing.T) {
	src := []byte("canvas:\n  iconMode: face\nnodes:\n  scene:\n    shape: composite\n    parts: [] # our services\n")
	run := func(op EditOp) {
		t.Helper()
		out, err := ApplyOpText("yaml", src, op)
		if err != nil {
			t.Fatalf("%s: %v\n%s", op.Kind, err, src)
		}
		src = out
	}
	place := func(x, y, proj string) EditOp {
		return EditOp{Kind: "service", Fields: map[string]string{"centerX": x, "centerY": y, "view": proj, "ref": "cloud://aws@1/sqs"}}
	}
	run(place("1", "3", "iso"))
	if !strings.Contains(string(src), "parts: # our services\n      - id: sqs") {
		t.Fatal(string(src))
	}
	for _, op := range []EditOp{place("1", "3", "iso"), place("NaN", "0", "iso"), place("-Inf", "0", "iso"), place("900", "200", "bad"), place("1", "", "top")} {
		if out, err := ApplyOpText("yaml", src, op); err == nil || string(out) != string(src) {
			t.Fatalf("bad drop %+v: %v", op, err)
		}
	}
	run(EditOp{Kind: "set-field", Target: "node", ID: "sqs", Fields: map[string]string{"label": "Orders"}})
	run(place("301", "3", "top"))
	run(EditOp{Kind: "add-edge", Fields: map[string]string{"from": "sqs", "to": "sqs-2"}})
	doc, err := input.ParseYAML(src)
	if err != nil {
		t.Fatal(err)
	}
	a, b := scene.FindPart(doc, "sqs"), scene.FindPart(doc, "sqs-2")
	if a == nil || b == nil || a.Label != "Orders" || a.Offset.WX != -55.5 || a.Offset.WY != -39 || b.Offset.WX != 218.5 || b.Offset.WY != -65 || len(doc.Scene().Connectors) != 1 {
		t.Fatalf("unexpected result\n%s", src)
	}
	run(EditOp{Kind: "add-edge", Fields: map[string]string{"from": "sqs-2", "to": "sqs", "arrow": "triangle", "fromAnchor": "port-right", "toAnchor": "port-left"}})
	if !strings.Contains(string(src), "# our services") || strings.Count(string(src), "arrow: triangle") != 1 {
		t.Fatal(string(src))
	}
	doc, err = input.ParseYAML(src)
	if err != nil || len(doc.Scene().Connectors) != 2 || doc.Scene().Connectors[1].Arrow != "triangle" || doc.Scene().Connectors[1].From != "sqs-2.port-right" {
		t.Fatalf("%s: %v", src, err)
	}
}

func TestCloudPlacementInsideGroup(t *testing.T) {
	src := []byte(`canvas:
  iconMode: face
nodes:
  scene:
    shape: composite
    parts:
      - id: outer
        shape: group
        geom: {w: 800, d: 800, h: 10}
        offset: {wx: -300, wy: 80}
        parts:
          - id: inner
            shape: group
            geom: {w: 450, d: 450, h: 12}
            offset: {wx: 100, wy: 120}
            parts: []
`)
	op := EditOp{Kind: "service", Fields: map[string]string{"ref": "cloud://gcp@1/run", "parent": "inner", "view": "top", "centerX": "50", "centerY": "420"}}
	out, err := ApplyOpText("yaml", src, op)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := input.ParseYAML(out)
	if err != nil {
		t.Fatal(err)
	}
	p := scene.FindPart(doc, "run")
	if p == nil || scene.ParentOf(doc, "run") != "inner" || p.Offset.WX != 167.5 || p.Offset.WY != 152 {
		t.Fatal(string(out))
	}
	op.Fields["centerX"] = "-200"
	if bad, err := ApplyOpText("yaml", src, op); err == nil || string(bad) != string(src) {
		t.Fatal("outside group")
	}
}
