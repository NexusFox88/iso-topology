package layout

import (
	"encoding/json"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"testing"
)

func TestScopedGraphKeepsSemanticEndpoints(t *testing.T) {
	parts := []*model.CompositePart{
		{ID: "front", Shape: "group", Parts: []*model.CompositePart{{ID: "ingress"}}},
		{ID: "back", Shape: "group", Parts: []*model.CompositePart{{ID: "nested", Shape: "group", Parts: []*model.CompositePart{{ID: "api"}, {ID: "worker"}}}}},
	}
	edges := []*model.Connector{{From: "ingress.right", To: "api.left", Label: "request"}, {From: "api", To: "worker"}, {From: "missing", To: "worker"}}
	before, _ := json.Marshal(edges)
	got := scopeConnectors(parts, edges)
	if len(got) != 1 || got[0].From != "front" || got[0].To != "back" || got[0].Label != "request" {
		t.Fatalf("bad scope projection: %+v", got)
	}
	got[0].Label = "ranking only"
	after, _ := json.Marshal(edges)
	if string(before) != string(after) {
		t.Fatal("ranking changed original relationships")
	}
}

func TestNestedAutoRanksRelationshipsAndPreservesPins(t *testing.T) {
	for _, pinned := range []bool{false, true} {
		a := &model.CompositePart{ID: "a", Shape: "rectangle", Geom: &model.Geom{W: 80, D: 80, H: 16}}
		b := &model.CompositePart{ID: "b", Shape: "rectangle", Geom: &model.Geom{W: 80, D: 80, H: 16}}
		if pinned {
			a.Offset = &model.WorldPoint{WX: 600, WY: 300}
		}
		group := &model.CompositePart{ID: "g", Shape: "group", Layout: &model.Layout{Mode: "auto"}, Parts: []*model.CompositePart{b, a}}
		root := &model.Node{Shape: "composite", Parts: []*model.CompositePart{group}, Connectors: []*model.Connector{{From: "a", To: "b"}}}
		before, _ := json.Marshal(root)
		solved := ResolvedLayout(root, nil)
		x, y := solved.Parts[0].Parts[1].Offset, solved.Parts[0].Parts[0].Offset
		if pinned {
			if x.WX != 600 || x.WY != 300 {
				t.Fatalf("moved authored nested pin: %+v", x)
			}
		} else if x.WX >= y.WX {
			t.Fatal("nested auto ignored a→b rank")
		}
		after, _ := json.Marshal(root)
		if string(before) != string(after) {
			t.Fatal("preview changed source")
		}
	}
}

func TestCyclicAutoLayoutPreservesAuthoredPins(t *testing.T) {
	for _, nested := range []bool{false, true} {
		a := &model.CompositePart{ID: "a", Shape: "rectangle", Offset: &model.WorldPoint{WX: 24, WY: 40, WZ: 7}, Geom: &model.Geom{W: 128, D: 80, H: 16}}
		b := &model.CompositePart{ID: "b", Shape: "rectangle", Geom: &model.Geom{W: 128, D: 80, H: 16}}
		c := &model.CompositePart{ID: "c", Shape: "cylinder", Geom: &model.Geom{W: 100, D: 100, H: 30}}
		parts := []*model.CompositePart{a, b, c}
		root := &model.Node{Shape: "composite", Layout: &model.Layout{Mode: "auto"}, Parts: parts, Connectors: []*model.Connector{{From: "a", To: "b"}, {From: "b", To: "c"}, {From: "c", To: "b"}}}
		if nested {
			root.Parts = []*model.CompositePart{{ID: "group", Shape: "group", Layout: &model.Layout{Mode: "auto"}, Parts: parts}}
		}
		before, _ := json.Marshal(root)
		solved := ResolvedLayout(root, nil)
		got := solved.Parts
		if nested {
			got = got[0].Parts
		}
		if *got[0].Offset != *a.Offset {
			t.Fatalf("nested=%v: force moved authored pin: %+v", nested, got[0].Offset)
		}
		again := ResolvedLayout(root, nil)
		one, _ := json.Marshal(solved)
		two, _ := json.Marshal(again)
		if string(one) != string(two) {
			t.Fatal("force solve is not deterministic")
		}
		after, _ := json.Marshal(root)
		if string(before) != string(after) {
			t.Fatal("preview mutated authored coordinates")
		}
		for _, p := range got[1:] {
			if p.Offset == nil {
				t.Fatal("unfixed node was not laid out")
			}
		}
	}
}
