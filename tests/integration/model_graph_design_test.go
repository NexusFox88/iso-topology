package integration_test

import (
	"encoding/json"
	"os"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/engine"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/quality"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/meshasset"
)

// Real mixed-model graphs exposed regressions when graph-aware root ranking
// unconditionally replaced the normal layout. Candidate adoption must retain
// every per-object constraint, even if aggregate crossings or bounds improve.
func TestModelGraphDesignKeepsPerObjectSafetyGate(t *testing.T) {
	glb, err := os.ReadFile("meshasset/testdata/prefill-blades.glb")
	if err != nil {
		t.Fatal(err)
	}
	asset, err := meshasset.NewAsset(glb, "Prefill blades", meshasset.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(asset)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, id string }{{"multimodal-video", "vision"}, {"disaggregated-inference", "prefill_a"}} {
		t.Run(tc.name, func(t *testing.T) {
			source, err := os.ReadFile("development/visual-benchmarks/data-ai/" + tc.name + ".yaml")
			if err != nil {
				t.Fatal(err)
			}
			source, err = iso.ApplyOpText("yaml", source, iso.EditOp{Kind: "set-appearance", ID: tc.id, Fields: map[string]string{"asset": string(encoded)}})
			if err != nil {
				t.Fatal(err)
			}
			doc, err := iso.ParseYAML(source)
			if err != nil {
				t.Fatal(err)
			}
			before, _ := json.Marshal(doc)
			var baseline quality.VisualDefects
			observed := map[string]quality.VisualDefects{}
			calls := 0
			result, err := editing.DesignScene(doc, editing.DesignOptions{Width: 1600}, func(d *model.Document) (render.SceneResult, diagnostics.RenderReport) {
				s, r := engine.RenderSceneWithReport(d)
				defects := diagnostics.SceneVisualDefects(d.Scene(), d.Theme, d.Canvas)
				if calls == 0 {
					baseline = defects
				}
				calls++
				observed[s.SVG] = defects
				return s, r
			})
			if err != nil {
				t.Fatal(err)
			}
			if result.Candidates < 11 {
				t.Fatal("model graph candidates were not evaluated")
			}
			accepted, ok := observed[result.Scene.SVG]
			if !ok {
				t.Fatal("selected unobserved drawing")
			}
			if !accepted.NoWorseThan(baseline) {
				t.Fatal("aggregate improvement bought a new object defect")
			}
			if len(result.Scene.Routes) != len(doc.Scene().Connectors) {
				t.Fatal("lost a connection")
			}
			after, _ := json.Marshal(doc)
			if string(before) != string(after) {
				t.Fatal("candidate evaluation mutated authored source")
			}
		})
	}
}

func TestModelGraphDesignCanAcceptClearerCrossGroupFlow(t *testing.T) {
	glb, err := os.ReadFile("meshasset/testdata/device.glb")
	if err != nil {
		t.Fatal(err)
	}
	asset, err := meshasset.NewAsset(glb, "device", meshasset.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	mesh, err := asset.Decode(meshasset.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	n := &model.Node{Shape: "composite", Layout: &model.Layout{Mode: "auto"}, Connectors: []*model.Connector{{From: "a", To: "b"}, {From: "b", To: "c"}}}
	// Declaration order differs from dependency order; no authored coordinates.
	for _, id := range []string{"c", "a", "b"} {
		p := &model.CompositePart{ID: id, Shape: "rectangle", Label: id, Geom: &model.Geom{W: 120, D: 80, H: 40}}
		if id == "a" {
			p.Appearance = model.WithAppearanceMesh(&model.Appearance{Asset: asset.ID()}, mesh)
		}
		n.Parts = append(n.Parts, &model.CompositePart{ID: "g" + id, Shape: "group", Layout: &model.Layout{Mode: "auto"}, Parts: []*model.CompositePart{p}})
	}
	doc := &model.Document{Nodes: map[string]*model.Node{"scene": n}, Assets: meshasset.Library{asset.ID(): asset}}
	result, err := editing.DesignScene(doc, editing.DesignOptions{Width: 1600}, engine.RenderSceneWithReport)
	if err != nil {
		t.Fatal(err)
	}
	p := result.State.Positions
	if !(p["ga"].X < p["gb"].X && p["gb"].X < p["gc"].X) {
		t.Fatalf("did not adopt clear cross-group flow: %s %+v", result.Candidate, p)
	}
	r := result.Report.Readability
	if r.Occlusions+r.BodyOcclusions+r.Tunnels+r.Overlaps+r.Crossings != 0 || len(result.Scene.Routes) != 2 {
		t.Fatalf("flow lost clarity or connections: %+v", r)
	}
}

func TestModelDesignLocalEditKeepsEstablishedComposition(t *testing.T) {
	doc := portableModelDocument(t)
	if err := iso.ResolveModelAssets(doc); err != nil {
		t.Fatal(err)
	}
	doc.Scene().Parts[1].Offset = nil
	doc.Scene().Layout = &model.Layout{Mode: "auto"}
	first, err := iso.DesignScene(doc, iso.DesignOptions{Width: 1600})
	if err != nil {
		t.Fatal(err)
	}
	source, _ := json.Marshal(doc)
	again, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &first.State})
	if err != nil {
		t.Fatal(err)
	}
	if again.Candidates != 1 || again.Candidate != "stable" || again.Movement != 0 || len(again.Scene.Routes) != 1 {
		t.Fatalf("reopen ran global search or lost topology: %s %d %g", again.Candidate, again.Candidates, again.Movement)
	}
	after, _ := json.Marshal(doc)
	if string(after) != string(source) {
		t.Fatal("stable preview wrote resolved positions to source")
	}
	// A local relationship edit must update actual SVG while keeping node layout.
	doc.Scene().Connectors[0].Label = "updated request"
	edited, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &again.State})
	if err != nil || edited.Candidates != 1 || edited.Movement != 0 || edited.Scene.SVG == again.Scene.SVG {
		t.Fatal("local edit was skipped or recomposed", err)
	}
	reflow, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &again.State, Reflow: true})
	if err != nil || reflow.Candidates <= 1 {
		t.Fatal("explicit recomposition lost global alternatives", err)
	}
	doc.Scene().Parts[0].Appearance = nil
	ordinary, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &again.State})
	if err != nil || ordinary.Candidates <= 1 {
		t.Fatal("ordinary design behavior changed", err)
	}
}
