package integration_test

import (
	"encoding/json"
	"os"
	"testing"

	isotopo "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/iso25d"
	"github.com/NexusFox88/iso-topology/meshasset"
)

func TestModelSpatialCollisionUsesHolesNotBounds(t *testing.T) {
	data, e := os.ReadFile("meshasset/testdata/device.glb")
	if e != nil {
		t.Fatal(e)
	}
	m, e := meshasset.DecodeGLB(data, meshasset.Limits{})
	if e != nil {
		t.Fatal(e)
	}
	s := routing.PrepareConnectorSpatial([]iso25d.CompositePart{{ID: "device", Shape: "model", Opts: iso25d.ConvertOpts{Model: m, Width: 4}, OffWX: 10, OffWY: 20, OffWZ: 30}})
	if s.Reason != "" || len(s.Boxes) != 1 || !s.Boxes[0].HasModelVolume() {
		t.Fatalf("model not prepared: %s", s.Reason)
	}
	for _, tc := range []struct {
		name  string
		x     float64
		count int
	}{{"hole", 12, 0}, {"solid", 13, 1}} {
		t.Run(tc.name, func(t *testing.T) {
			route := [][3]float64{{tc.x, 21.2, 29}, {tc.x, 21.2, 32}}
			intervals, e := routing.SpatialPenetrationsChecked(route, s.Boxes)
			if e != nil || len(intervals) != tc.count {
				t.Fatalf("wrong physical occupancy: %v %v", intervals, e)
			}
			collision := routing.SubmittedConnectorCollisions(collisionDrawing(route), s.Boxes)
			if collision.Status != "complete" || len(collision.Intervals) != tc.count {
				t.Fatalf("submitted path used box envelope: %+v", collision)
			}
		})
	}
}
func TestModelSpatialCandidateProvidesDepthAndNoPenetration(t *testing.T) {
	doc := portableModelDocument(t)
	doc.Canvas = &isotopo.Canvas{DepthSort: true, Background: "#ffffff"}
	if e := isotopo.ResolveModelAssets(doc); e != nil {
		t.Fatal(e)
	}
	result := &render.RouteCollector{}
	render.RenderCompositeWithVisibility(doc.Scene(), doc.Theme, doc.Canvas, nil, result, true)
	if len(result.Routes) != 1 || result.Routes[0].Drawing == nil {
		t.Fatal("missing model route")
	}
	s := result.Routes[0].Drawing.Spatial
	if s == nil || s.Mode != "depth" {
		t.Fatalf("model scene fell back: %+v", s)
	}
	if s.SubmittedCollision == nil || s.SubmittedCollision.Status != "complete" || len(s.SubmittedCollision.Intervals) > 0 {
		t.Fatalf("default route enters model: %+v", s.SubmittedCollision)
	}
}

func TestModelDesignKeepsReadableLabelsAndSource(t *testing.T) {
	doc := portableModelDocument(t)
	root := doc.Scene()
	root.Parts = append(root.Parts, &isotopo.CompositePart{ID: "storage", Shape: "rectangle", Label: "Storage"})
	for _, p := range root.Parts {
		p.Offset = nil
		p.Position = nil
		p.Place = nil
		p.Geom = nil
	}
	root.Parts[0].Label = "API gateway"
	root.Parts[1].Label = "Application service"
	root.Parts[1].Appearance = &isotopo.Appearance{Asset: root.Parts[0].Appearance.Asset}
	if e := isotopo.ResolveModelAssets(doc); e != nil {
		t.Fatal(e)
	}
	root.Connectors = []*isotopo.Connector{{From: root.Parts[0].ID, To: root.Parts[1].ID, Label: "request"}, {From: root.Parts[1].ID, To: "storage", Label: "write"}}
	before, _ := json.Marshal(doc)
	result, e := isotopo.DesignScene(doc, isotopo.DesignOptions{})
	if e != nil {
		t.Fatal(e)
	}
	after, _ := json.Marshal(doc)
	if string(before) != string(after) {
		t.Fatal("design mutated authored model or source")
	}
	if len(result.Scene.ConnectorLabels) != 2 {
		t.Fatalf("missing measured labels: %+v", result.Scene.ConnectorLabels)
	}
	for _, l := range result.Scene.ConnectorLabels {
		if l.Label.Typography == nil || l.Label.Typography.Placement != "clear-within-scope" {
			t.Fatalf("selected unreadable default: %+v", l)
		}
	}
	for _, r := range result.Scene.Routes {
		if r.Drawing == nil || r.Drawing.Label == nil {
			t.Fatal("missing actual route")
		}
		if len(r.Drawing.Points) < 2 {
			t.Fatal("route disappeared")
		}
	}
	for _, f := range result.Report.ContentFits {
		if f.Composition != nil && f.Composition.Shape == "model" && len(f.Fit.Items) > 0 {
			t.Fatal("invented top-face text on model")
		}
	}
	reopened, e := isotopo.DesignScene(doc, isotopo.DesignOptions{Previous: &result.State})
	if e != nil {
		t.Fatal(e)
	}
	if reopened.Movement > .01 {
		t.Fatalf("reopen moved nodes: %f", reopened.Movement)
	}
}
