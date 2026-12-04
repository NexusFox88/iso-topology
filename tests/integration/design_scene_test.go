package integration_test

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/engine"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
)

const designMicroservices = `nodes:
  scene:
    shape: composite
    parts:
      - {id: gateway, shape: hexprism, label: Gateway}
      - {id: orders, shape: rectangle, label: Orders}
      - {id: billing, shape: rectangle, label: Billing}
      - {id: store, shape: cylinder, label: Database}
      - {id: events, shape: queue, label: Events}
      - {id: worker, shape: rectangle, label: Fulfillment}
    connectors:
      - {from: gateway, to: orders, routing: orthogonal}
      - {from: gateway, to: billing, routing: orthogonal}
      - {from: orders, to: store, routing: orthogonal}
      - {from: billing, to: store, routing: orthogonal}
      - {from: orders, to: events, routing: orthogonal}
      - {from: events, to: worker, routing: orthogonal}
`

func TestDesignSceneDefaultQualityAndOwnership(t *testing.T) {
	doc, err := input.ParseYAML([]byte(designMicroservices))
	if err != nil {
		t.Fatal(err)
	}
	before, _ := json.Marshal(doc)
	result, err := engine.DesignScene(doc, engine.DesignOptions{Width: 960})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("candidate=%s count=%d readability=%+v display=%+v", result.Candidate, result.Candidates, result.Report.Readability, result.Report.Display)
	if len(result.Scene.Model) < 6 || len(result.Scene.Routes) != 6 {
		t.Fatal("design lost a node or relationship")
	}
	r := result.Report.Readability
	if r.Occlusions+r.BodyOcclusions+r.Tunnels+r.Overlaps != 0 {
		t.Fatalf("default graph has critical visual defects: %+v", r)
	}
	after, _ := json.Marshal(doc)
	if string(before) != string(after) {
		t.Fatal("design wrote defaults or coordinates into source")
	}
	second, err := engine.DesignScene(doc, engine.DesignOptions{Width: 960})
	if err != nil {
		t.Fatal(err)
	}
	if second.Scene.SVG != result.Scene.SVG || second.Candidate != result.Candidate {
		t.Fatal("cold design is nondeterministic")
	}
	os.MkdirAll("tmp/art-direction/design", 0755)
	os.WriteFile("tmp/art-direction/design/microservices.svg", []byte(result.Scene.SVG), 0644)
}

func TestDesignSceneKeepsAuthoredPlacement(t *testing.T) {
	doc, err := input.ParseYAML([]byte(`theme: {use: technical}
canvas: {aspectRatio: 2}
nodes:
  scene:
    shape: composite
    layout: {mode: row, gap: 3}
    parts:
      - {id: pinned, shape: rectangle, geom: {w: 100, d: 80, h: 30}, offset: {wx: 50, wy: 60}, label: Pinned}
      - {id: other, shape: rectangle, label: Other}
`))
	if err != nil {
		t.Fatal(err)
	}
	before, _ := json.Marshal(doc)
	result, err := engine.DesignScene(doc, engine.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.Candidate != "authored" || result.Candidates != 1 {
		t.Fatal("authored layout was replaced")
	}
	after, _ := json.Marshal(doc)
	if string(before) != string(after) {
		t.Fatal("authored fields mutated")
	}
}

func TestDesignSceneSixToTwelveKeepsExistingPositions(t *testing.T) {
	doc, err := input.ParseYAML([]byte(designMicroservices))
	if err != nil {
		t.Fatal(err)
	}
	first, err := engine.DesignScene(doc, engine.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	previous := first.State
	lastSVG := first.Scene.SVG
	for i, addition := range []struct{ id, from, shape string }{{"notifications", "events", "rectangle"}, {"inventory", "orders", "rectangle"}, {"cache", "worker", "cylinder"}, {"shipping", "worker", "rectangle"}, {"analytics", "events", "rectangle"}, {"telemetry", "gateway", "rectangle"}} {
		doc.Scene().Parts = append(doc.Scene().Parts, &model.CompositePart{ID: addition.id, Shape: addition.shape, Label: addition.id})
		doc.Scene().Connectors = append(doc.Scene().Connectors, &model.Connector{From: addition.from, To: addition.id, Routing: "orthogonal"})
		encoded, _ := json.Marshal(previous)
		var restored layout.LayoutState
		if err := json.Unmarshal(encoded, &restored); err != nil {
			t.Fatal(err)
		}
		result, err := engine.DesignScene(doc, engine.DesignOptions{Previous: &restored})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("nodes=%d candidate=%s movement=%.2f readability=%+v", i+7, result.Candidate, result.Movement, result.Report.Readability)
		for id, old := range previous.Positions {
			p := result.State.Positions[id]
			if p.X != old.X || p.Y != old.Y || p.Z != old.Z {
				t.Errorf("adding %s moved existing %s: %+v -> %+v", addition.id, id, old, p)
			}
		}
		r := result.Report.Readability
		if r.Occlusions+r.BodyOcclusions+r.Tunnels+r.Overlaps != 0 {
			t.Errorf("adding %s created a critical visual defect: %+v", addition.id, r)
		}
		previous = result.State
		lastSVG = result.Scene.SVG
		os.MkdirAll("tmp/art-direction/design", 0755)
		os.WriteFile(fmt.Sprintf("tmp/art-direction/design/microservices-%d.svg", i+7), []byte(result.Scene.SVG), 0644)
	}
	// Save/reopen the exact state and source must reproduce the selected diagram.
	reopened, err := engine.DesignScene(doc, engine.DesignOptions{Previous: &previous})
	if err != nil {
		t.Fatal(err)
	}
	if reopened.Movement != 0 {
		t.Fatal("reopening moved nodes")
	}
	if reopened.Scene.SVG != lastSVG {
		t.Fatal("saving and reopening changed the drawing")
	}
}

func TestDesignSceneLocksAndSourceOverride(t *testing.T) {
	doc, _ := input.ParseYAML([]byte(designMicroservices))
	first, err := engine.DesignScene(doc, engine.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	p := first.State.Positions["gateway"]
	p.X, p.Y, p.Locked = -180, -80, true
	first.State.Positions["gateway"] = p
	for _, reflow := range []bool{false, true} {
		result, err := engine.DesignScene(doc, engine.DesignOptions{Previous: &first.State, Reflow: reflow})
		if err != nil {
			t.Fatal(err)
		}
		got := result.State.Positions["gateway"]
		if got.X != p.X || got.Y != p.Y || !got.Locked {
			t.Fatalf("reflow=%v lost lock: %+v", reflow, got)
		}
	}
	doc.Scene().Parts[0].Offset = &model.WorldPoint{WX: -300, WY: -120}
	result, err := engine.DesignScene(doc, engine.DesignOptions{Previous: &first.State})
	if err != nil {
		t.Fatal(err)
	}
	if result.State.Positions["gateway"].X != -300 {
		t.Fatal("saved lock overrode new author placement")
	}
}

func TestDesignSceneRenameDeleteUndo(t *testing.T) {
	doc, _ := input.ParseYAML([]byte(designMicroservices))
	first, err := engine.DesignScene(doc, engine.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	doc.Scene().Parts[2].Label = "Billing reconciliation service"
	renamed, err := engine.DesignScene(doc, engine.DesignOptions{Previous: &first.State})
	if err != nil {
		t.Fatal(err)
	}
	for id, old := range first.State.Positions {
		if id == "billing" {
			continue
		}
		got := renamed.State.Positions[id]
		if got.X != old.X || got.Y != old.Y {
			t.Errorf("rename moved unrelated %s", id)
		}
	}
	r := renamed.Report.Readability
	if r.Occlusions+r.BodyOcclusions+r.Tunnels+r.Overlaps != 0 {
		t.Errorf("rename defects: %+v", r)
	}
	saved, _ := json.Marshal(doc)
	doc.Scene().Parts = doc.Scene().Parts[:5]
	doc.Scene().Connectors = doc.Scene().Connectors[:5]
	deleted, err := engine.DesignScene(doc, engine.DesignOptions{Previous: &renamed.State})
	if err != nil {
		t.Fatal(err)
	}
	if deleted.Movement != 0 || len(deleted.State.Positions) != 5 {
		t.Errorf("deletion disturbed survivors: %+v", deleted.State)
	}
	var restored model.Document
	if err := json.Unmarshal(saved, &restored); err != nil {
		t.Fatal(err)
	}
	undo, err := engine.DesignScene(&restored, engine.DesignOptions{Previous: &renamed.State})
	if err != nil {
		t.Fatal(err)
	}
	if undo.Scene.SVG != renamed.Scene.SVG {
		t.Fatal("undo source + state did not restore drawing")
	}
}

func TestDesignSceneInvalidState(t *testing.T) {
	doc, _ := input.ParseYAML([]byte(designMicroservices))
	for name, state := range map[string]layout.LayoutState{
		"version":           {Version: 2},
		"nan":               {Version: 1, Positions: map[string]layout.LayoutPosition{"a": {X: math.NaN()}}},
		"negative geometry": {Version: 1, Positions: map[string]layout.LayoutPosition{"a": {W: -1}}},
		"invalid path":      {Version: 1, Positions: map[string]layout.LayoutPosition{"a%ZZ": {}}},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := engine.DesignScene(doc, engine.DesignOptions{Previous: &state}); err == nil {
				t.Fatal("accepted corrupt state")
			}
		})
	}
	doc.Scene().Parts[1].ID = doc.Scene().Parts[0].ID
	if _, err := engine.DesignScene(doc, engine.DesignOptions{}); err == nil {
		t.Fatal("accepted ambiguous IDs")
	}
}

func TestDesignSceneNestedHistory(t *testing.T) {
	doc, err := input.ParseYAML([]byte(`nodes:
  scene:
    shape: composite
    parts:
      - id: group/one
        shape: group
        label: Application
        layout: {mode: auto}
        parts:
          - {id: a, shape: rectangle, label: API}
          - {id: b, shape: cylinder, label: Database}
      - {id: edge, shape: hexprism, label: Edge}
    connectors:
      - {from: edge, to: a, routing: orthogonal}
      - {from: a, to: b, routing: orthogonal}
`))
	if err != nil {
		t.Fatal(err)
	}
	first, err := engine.DesignScene(doc, engine.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := first.State.Positions["group%2Fone/a"]; !ok {
		t.Fatal("state did not escape ID path")
	}
	doc.Scene().Parts[0].Parts = append(doc.Scene().Parts[0].Parts, &model.CompositePart{ID: "c", Shape: "rectangle", Label: "Worker"})
	added, err := engine.DesignScene(doc, engine.DesignOptions{Previous: &first.State})
	if err != nil {
		t.Fatal(err)
	}
	for id, old := range first.State.Positions {
		got := added.State.Positions[id]
		if id == "group%2Fone" { // The edited boundary grows; moving it must remain local.
			if math.Hypot(got.X-old.X, got.Y-old.Y) > math.Max(old.W, old.D) {
				t.Error("group growth caused excessive relocation")
			}
			continue
		}
		if got.X != old.X || got.Y != old.Y {
			t.Errorf("nested addition moved %s: %+v -> %+v", id, old, got)
		}
	}
	r := added.Report.Readability
	if r.Occlusions+r.BodyOcclusions+r.Tunnels+r.Overlaps != 0 {
		t.Errorf("nested insertion lost quality: %+v", r)
	}
	reopened, err := engine.DesignScene(doc, engine.DesignOptions{Previous: &added.State})
	if err != nil {
		t.Fatal(err)
	}
	if reopened.Scene.SVG != added.Scene.SVG {
		t.Fatal("nested reopen changed geometry")
	}
}
