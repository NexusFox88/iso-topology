package integration_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

func TestDesignEditMovePreservesSourceAndUnrelatedPositions(t *testing.T) {
	doc, err := iso.ParseYAML([]byte(designMicroservices))
	if err != nil {
		t.Fatal(err)
	}
	first, err := iso.DesignScene(doc, iso.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	stateBefore, _ := json.Marshal(first.State)
	source, moved, err := iso.ApplyDesignOpText("yaml", []byte(designMicroservices), iso.EditOp{Kind: "move", Target: "node", ID: "gateway", DWX: -80, DWY: -40}, iso.DesignOptions{Previous: &first.State})
	if err != nil {
		t.Fatal(err)
	}
	if string(source) != designMicroservices {
		t.Fatal("drag froze automatic coordinates into source")
	}
	for id, old := range first.State.Positions {
		p := moved.State.Positions[id]
		if id == "gateway" {
			if p.X != old.X-80 || p.Y != old.Y-40 || !p.Locked {
				t.Fatalf("drag differs from displayed position: %+v -> %+v", old, p)
			}
		} else if p.X != old.X || p.Y != old.Y {
			t.Errorf("drag moved unrelated %s", id)
		}
	}
	stateAfter, _ := json.Marshal(first.State)
	if string(stateBefore) != string(stateAfter) {
		t.Fatal("edit mutated the previous history entry")
	}
	reopened, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &moved.State})
	if err != nil || reopened.Scene.SVG != moved.Scene.SVG {
		t.Fatal("moved state did not replay", err)
	}
	rolledBack, _, err := iso.ApplyDesignOpText("yaml", source, iso.EditOp{Kind: "move-multi", IDs: []string{"gateway", "missing"}, DWX: 30}, iso.DesignOptions{Previous: &moved.State})
	if err == nil || string(rolledBack) != string(source) {
		t.Fatal("partial group move accepted")
	}
}

func TestDesignEditDuplicateAutoSizes(t *testing.T) {
	doc, _ := iso.ParseYAML([]byte(designMicroservices))
	first, err := iso.DesignScene(doc, iso.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	source, next, err := iso.ApplyDesignOpText("yaml", []byte(designMicroservices), iso.EditOp{Kind: "duplicate", Target: "node", ID: "orders"}, iso.DesignOptions{Previous: &first.State})
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := iso.ParseYAML(source)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Scene().Parts) != 7 {
		t.Fatal("duplicate lost or added extra nodes")
	}
	for _, p := range parsed.Scene().Parts {
		if p.Offset != nil {
			t.Fatal("duplicate baked cold-start positions")
		}
	}
	for id, old := range first.State.Positions {
		p := next.State.Positions[id]
		if p.X != old.X || p.Y != old.Y {
			t.Errorf("duplicate moved %s", id)
		}
	}
}

func TestDesignProjectRoundTrip(t *testing.T) {
	doc, _ := iso.ParseYAML([]byte(designMicroservices))
	first, err := iso.DesignScene(doc, iso.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(iso.DesignProject{Version: 1, Source: designMicroservices, State: first.State})
	project, err := iso.ParseDesignProject(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if project.Source != designMicroservices || project.Format != "yaml" {
		t.Fatal("project did not preserve source/default format")
	}
	for _, bad := range []string{`{"version":2}`, `{"version":1,"source":"test","format":"html","layout_state":{"version":1}}`, `{"version":1,"source":"test","layout_state":{"version":3}}`} {
		if _, err := iso.ParseDesignProject([]byte(bad)); err == nil {
			t.Fatal("accepted invalid project")
		}
	}
}

func TestDesignEditAuthoredAndNestedMoves(t *testing.T) {
	source := `# Keep this explanation.
nodes:
  scene:
    shape: composite
    parts:
      - id: group
        shape: group
        label: Services
        parts:
          - {id: api, shape: rectangle, label: API}
          - {id: worker, shape: rectangle, label: Worker}
      - {id: db, shape: cylinder, label: Database, offset: {wx: 700, wy: 40}}
`
	doc, _ := iso.ParseYAML([]byte(source))
	first, err := iso.DesignScene(doc, iso.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	out, moved, err := iso.ApplyDesignOpText("yaml", []byte(source), iso.EditOp{Kind: "move-multi", IDs: []string{"group", "api"}, DWX: 80, DWY: 40}, iso.DesignOptions{Previous: &first.State})
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != source {
		t.Fatal("group drag changed source")
	}
	if moved.State.Positions["group/api"] != first.State.Positions["group/api"] {
		t.Fatal("selected child moved twice with parent")
	}
	for _, format := range []string{"yaml", "json"} {
		t.Run(format, func(t *testing.T) {
			input := []byte(source)
			if format == "json" {
				input, _ = json.Marshal(doc)
			}
			out, result, err := iso.ApplyDesignOpText(format, input, iso.EditOp{Kind: "move", Target: "node", ID: "db", DWX: 40}, iso.DesignOptions{Previous: &first.State})
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := iso.ParseYAML(out)
			if err != nil {
				t.Fatal(err)
			}
			if parsed.Scene().Parts[1].Offset != nil {
				t.Fatal("old authored placement overrides drag")
			}
			if result.State.Positions["db"].X != first.State.Positions["db"].X+40 {
				t.Fatal("authored move didn't use visible position")
			}
			replay, err := iso.DesignScene(parsed, iso.DesignOptions{Previous: &result.State})
			if err != nil || replay.Scene.SVG != result.Scene.SVG {
				t.Fatal("moved authored node did not replay", err)
			}
		})
	}
}

func TestDesignEditReparentUsesDisplayedGeometry(t *testing.T) {
	source := `nodes:
  scene:
    shape: composite
    parts:
      - id: group
        shape: group
        label: Services
        parts:
          - {id: api, shape: rectangle, label: API}
          - {id: worker, shape: rectangle, label: Worker}
      - {id: db, shape: cylinder, label: Database}
`
	doc, _ := iso.ParseYAML([]byte(source))
	before, err := iso.DesignScene(doc, iso.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	noop, same, e := iso.ApplyDesignOpText("yaml", []byte(source), iso.EditOp{Kind: "reparent", ID: "api", Target: "group"}, iso.DesignOptions{Previous: &before.State})
	if e != nil || string(noop) != source || same.Scene.SVG != before.Scene.SVG {
		t.Fatal("same parent must not move or lock node", e)
	}
	out, after, err := iso.ApplyDesignOpText("yaml", []byte(source), iso.EditOp{Kind: "reparent", ID: "api", Target: ""}, iso.DesignOptions{Previous: &before.State})
	if err != nil {
		t.Fatal(err)
	}
	position := func(result iso.DesignResult, id string) iso.PartModel {
		for _, p := range result.Scene.Model {
			if p.ID == id {
				return p
			}
		}
		t.Fatalf("missing %s", id)
		return iso.PartModel{}
	}
	for _, id := range []string{"api", "worker", "db"} {
		a, b := position(before, id), position(after, id)
		if a.X != b.X || a.Y != b.Y {
			t.Errorf("reparent moved %s: (%v,%v) -> (%v,%v)", id, a.X, a.Y, b.X, b.Y)
		}
	}
	backSource, back, e := iso.ApplyDesignOpText("yaml", out, iso.EditOp{Kind: "reparent", ID: "api", Target: "group"}, iso.DesignOptions{Previous: &after.State})
	if e != nil {
		t.Fatal(e)
	}
	for _, id := range []string{"api", "worker", "db"} {
		a, b := position(after, id), position(back, id)
		if a.X != b.X || a.Y != b.Y {
			t.Errorf("reparent into group moved %s: (%v,%v) -> (%v,%v)", id, a.X, a.Y, b.X, b.Y)
		}
	}
	backDoc, _ := iso.ParseYAML(backSource)
	backReplay, e := iso.DesignScene(backDoc, iso.DesignOptions{Previous: &back.State})
	if e != nil || backReplay.Scene.SVG != back.Scene.SVG {
		t.Fatal("nested reparent replay differs", e)
	}
	if _, ok := after.State.Positions["group/api"]; ok {
		t.Fatal("stale path survived reparent")
	}
	if _, ok := after.State.Positions["api"]; !ok {
		t.Fatal("new path missing")
	}
	parsed, _ := iso.ParseYAML(out)
	reopen, err := iso.DesignScene(parsed, iso.DesignOptions{Previous: &after.State})
	if err != nil || reopen.Scene.SVG != after.Scene.SVG {
		t.Fatal("reparent replay changed geometry", err)
	}
}

func TestDesignEditSegmentFollowsDisplayedState(t *testing.T) {
	source := `nodes:
  scene:
    shape: composite
    parts:
      - {id: a, shape: rectangle, label: API}
      - {id: b, shape: rectangle, label: Worker}
    connectors: [{from: a, to: b, routing: orthogonal}]
`
	doc, _ := iso.ParseYAML([]byte(source))
	first, err := iso.DesignScene(doc, iso.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	_, shifted, err := iso.ApplyDesignOpText("yaml", []byte(source), iso.EditOp{Kind: "move-multi", IDs: []string{"a", "b"}, DWX: 400, DWY: 200}, iso.DesignOptions{Previous: &first.State})
	if err != nil {
		t.Fatal(err)
	}
	op := iso.EditOp{Kind: "move-segment", CI: 0, Segment: 0, DWX: 40, DWY: 40}
	original, _, err := iso.ApplyDesignOpText("yaml", []byte(source), op, iso.DesignOptions{Previous: &first.State})
	if err != nil {
		t.Fatal(err)
	}
	translated, _, err := iso.ApplyDesignOpText("yaml", []byte(source), op, iso.DesignOptions{Previous: &shifted.State})
	if err != nil {
		t.Fatal(err)
	}
	a, _ := iso.ParseYAML(original)
	b, _ := iso.ParseYAML(translated)
	aw, bw := a.Scene().Connectors[0].Waypoints3D, b.Scene().Connectors[0].Waypoints3D
	if len(aw) == 0 || len(aw) != len(bw) {
		t.Fatalf("segment edit did not produce corresponding waypoints: %v -> %v\noriginal %v\nshifted %v\n%s\n%s", aw, bw, first.Scene.Routes, shifted.Scene.Routes, original, translated)
	}
	for i, p := range aw {
		if math.Abs(bw[i].WX-p.WX-400) > .01 || math.Abs(bw[i].WY-p.WY-200) > .01 || bw[i].WZ != p.WZ {
			t.Fatalf("segment used cold layout rather than displayed state: %v -> %v", aw, bw)
		}
	}
}

func TestDesignEditResizePreservesDisplayedDimensions(t *testing.T) {
	src := []byte("# keep this comment\nnodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: api, shape: rectangle, label: API}\n")
	doc, err := iso.ParseYAML(src)
	if err != nil {
		t.Fatal(err)
	}
	first, err := iso.DesignScene(doc, iso.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	fields, err := first.Fields("yaml", src, "node", "api", 0)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, f := range fields {
		if f.Path == "geom.d" || f.Path == "geom.h" {
			want[f.Path] = f.Eff
		}
	}
	out, next, err := iso.ApplyDesignOpText("yaml", src, iso.EditOp{Kind: "set-field", Target: "node", ID: "api", Fields: map[string]string{"geom.w": "144"}}, iso.DesignOptions{Previous: &first.State})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "# keep this comment") {
		t.Fatal("lost source comment")
	}
	fields, err = next.Fields("yaml", out, "node", "api", 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fields {
		if v, ok := want[f.Path]; ok && f.Value != v {
			t.Fatalf("width resize changed %s: got %s want %s", f.Path, f.Value, v)
		}
	}
}
