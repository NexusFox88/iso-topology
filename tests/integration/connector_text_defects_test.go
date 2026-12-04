package integration_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/editing"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/quality"
)

func TestConnectorLabelDefectsPreserveEachConnection(t *testing.T) {
	for _, projection := range []string{"iso", "top"} {
		doc := connectorTextTestDoc(t, projection, "straight")
		doc.Scene().Parts[2].Offset.WY = 1500
		doc.Scene().Parts[3].Offset.WY = 1500
		long := strings.Repeat(strings.Repeat("W", 120)+"\n", 8)
		c := doc.Scene().Connectors
		c[0].Label = long
		c[0].LabelFontSize = 40
		before := diagnostics.ConnectorLabelPlacementDefects(doc.Scene(), doc.Theme, doc.Canvas)
		if before[quality.VisualDefect{Kind: "connector-label-blocked", Edge: 0}] != 1 || before[quality.VisualDefect{Kind: "connector-label-blocked", Edge: 1}] != 0 {
			t.Fatalf("fixture needs exactly one blocked label: %v", before)
		}
		c[0].Label = "AV office"
		c[0].LabelFontSize = 13
		c[1].Label = long
		c[1].LabelFontSize = 40
		after := diagnostics.ConnectorLabelPlacementDefects(doc.Scene(), doc.Theme, doc.Canvas)
		if after[quality.VisualDefect{Kind: "connector-label-blocked", Edge: 1}] != 1 || after[quality.VisualDefect{Kind: "connector-label-blocked", Edge: 0}] != 0 || after.NoWorseThan(before) {
			t.Fatalf("blockage transferred between semantic edges: %v %v", before, after)
		}
		c[0].To = "missing-node"
		missing := diagnostics.ConnectorLabelPlacementDefects(doc.Scene(), doc.Theme, doc.Canvas)
		if missing[quality.VisualDefect{Kind: "connector-label-missing", Edge: 0}] != 1 || missing.NoWorseThan(after) {
			t.Fatal("disappearing measured label passed candidate gate")
		}
		for _, c := range c {
			c.LabelFontFamily = "unknown"
		}
		if len(diagnostics.ConnectorLabelPlacementDefects(doc.Scene(), doc.Theme, doc.Canvas)) != 0 {
			t.Fatal("unknown font claimed as measured")
		}
	}
}

// Reproduced by the real routing actuator: lowering aggregate routing cost
// moved the existing label blockage from edge 1 onto the previously clear edge
// 2. Equal blockage counts do not make that substitution safe.
func TestRoutingRepairPreservesMeasuredLabelClearance(t *testing.T) {
	n := &model.Node{Shape: "composite"}
	doc := &model.Document{Nodes: map[string]*model.Node{"scene": n}}
	for i, p := range [][2]float64{{480, 480}, {0, 160}, {400, 320}, {160, 560}, {320, 560}, {0, 240}} {
		n.Parts = append(n.Parts, &model.CompositePart{ID: fmt.Sprintf("n%d", i), Shape: "rectangle", Geom: &model.Geom{W: 80, D: 60, H: 20}, Offset: &model.WorldPoint{WX: p[0], WY: p[1]}})
	}
	// Keep the unmeasured-font path covered: precise body refinement can
	// already resolve this fixture when all six bodies have no text.
	n.Parts[0].Label = "Unmeasured"
	for i := 0; i < 3; i++ {
		n.Connectors = append(n.Connectors, &model.Connector{From: fmt.Sprintf("n%d", i*2), To: fmt.Sprintf("n%d", i*2+1), Routing: "orthogonal", Arrow: "triangle", Label: "request", LabelFontSize: 13, LabelFontFamily: "Source Sans Pro"})
	}
	pinIsoFixtureFaces(doc)
	before := diagnostics.ConnectorLabelPlacementDefects(n, nil, nil)
	if before[quality.VisualDefect{Kind: "connector-label-blocked", Edge: 1}] != 1 || before[quality.VisualDefect{Kind: "connector-label-blocked", Edge: 0}] != 0 || before[quality.VisualDefect{Kind: "connector-label-blocked", Edge: 2}] != 0 {
		t.Fatalf("fixture changed: %v", before)
	}
	saved, _ := json.Marshal(doc)
	cost := diagnostics.Readability(doc).Cost
	changed := editing.RepairRouting(doc, n)
	after := diagnostics.ConnectorLabelPlacementDefects(n, nil, nil)
	if !after.NoWorseThan(before) {
		t.Fatalf("routing repair damages a clear measured label: before=%v after=%v", before, after)
	}
	if changed && diagnostics.Readability(doc).Cost >= cost {
		t.Fatal("repair without strict routing improvement")
	}
	if !changed {
		now, _ := json.Marshal(doc)
		if string(saved) != string(now) {
			t.Fatal("rejected routing candidate changed source")
		}
	}
}

func TestRoutingRepairPreservesDefectPairs(t *testing.T) {
	for _, family := range []string{"Source Sans Pro", ""} {
		t.Run("family="+family, func(t *testing.T) {
			n := &model.Node{Shape: "composite"}
			doc := &model.Document{Nodes: map[string]*model.Node{"scene": n}}
			for i, p := range [][2]float64{{480, 160}, {480, 480}, {160, 400}, {480, 320}, {640, 640}, {240, 240}} {
				n.Parts = append(n.Parts, &model.CompositePart{ID: fmt.Sprintf("n%d", i), Shape: "rectangle", Geom: &model.Geom{W: 80, D: 60, H: 20}, Offset: &model.WorldPoint{WX: p[0], WY: p[1]}})
			}
			for i := 0; i < 3; i++ {
				n.Connectors = append(n.Connectors, &model.Connector{From: fmt.Sprintf("n%d", i*2), To: fmt.Sprintf("n%d", i*2+1), Routing: "orthogonal", Arrow: "triangle", Label: "request", LabelFontSize: 13, LabelFontFamily: family})
			}
			pinIsoFixtureFaces(doc)
			before := diagnostics.SceneVisualDefects(n, nil, nil)
			if before[quality.VisualDefect{Kind: "crossing", Edge: 1, Peer: 2}] != 1 || before[quality.VisualDefect{Kind: "tunnel", Edge: 0, A: "n3"}] != 1 {
				t.Fatalf("fixture changed: %v", before)
			}
			editing.RepairRouting(doc, n)
			after := diagnostics.SceneVisualDefects(n, nil, nil)
			if !after.NoWorseThan(before) {
				t.Fatalf("routing repair bought a new defect pair: before=%v after=%v", before, after)
			}
		})
	}
}
