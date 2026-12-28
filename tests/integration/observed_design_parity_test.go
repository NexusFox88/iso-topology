package integration_test

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"gopkg.in/yaml.v3"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/engine"
	"github.com/NexusFox88/iso-topology/internal/render"
)

func TestObservedDesignDiagnosticsParity(t *testing.T) {
	for _, name := range []string{"samples/topology/ai-platform/input.yaml", "samples/topology/data-fabric/input.yaml", "tests/integration/testdata/design/content-grouped.yaml"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			doc, err := iso.ParseYAML(data)
			if err != nil {
				t.Fatal(err)
			}
			checkObservedDiagnostics(t, doc)
		})
	}
	t.Run("model", func(t *testing.T) { checkObservedDiagnostics(t, portableModelDocument(t)) })
}
func checkObservedDiagnostics(t *testing.T, doc *iso.Document) {
	t.Helper()
	for _, projection := range []string{"iso", "top"} {
		if doc.Canvas == nil {
			doc.Canvas = &iso.Canvas{}
		}
		doc.Canvas.Projection = projection
		before, _ := json.Marshal(doc)
		drawn := render.RenderSceneObserved(doc, true)
		want := diagnostics.Readability(doc)
		if got := diagnostics.ReadabilityObserved(doc, &drawn); !reflect.DeepEqual(want, got) {
			t.Fatalf("%s readability differs: %+v / %+v", projection, want, got)
		}
		wantDefects := diagnostics.SceneVisualDefects(doc.Scene(), doc.Theme, doc.Canvas)
		if got := diagnostics.SceneVisualDefectsObserved(doc.Scene(), doc.Theme, doc.Canvas, &drawn); !reflect.DeepEqual(wantDefects, got) {
			t.Fatalf("%s defects differ: %+v / %+v", projection, wantDefects, got)
		}
		after, _ := json.Marshal(doc)
		if string(before) != string(after) {
			t.Fatal("observation mutated source")
		}
	}
}
func TestDisplayedDesignEditMatchesColdEdit(t *testing.T) {
	for _, model := range []bool{false, true} {
		doc := portableModelDocument(t)
		asset := doc.Assets[doc.Scene().Parts[0].Appearance.Asset]
		doc.Scene().Parts[0].Appearance = nil
		src, err := yaml.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		if model {
			raw, e := json.Marshal(asset)
			if e != nil {
				t.Fatal(e)
			}
			src, err = iso.ApplyOpText("yaml", src, iso.EditOp{Kind: "set-appearance", ID: "gateway", Fields: map[string]string{"asset": string(raw)}})
			if err != nil {
				t.Fatal(err)
			}
		}
		doc, err = iso.ParseYAML(src)
		if err != nil {
			t.Fatal(err)
		}
		before, err := iso.DesignScene(doc, iso.DesignOptions{})
		if err != nil {
			t.Fatal(err)
		}
		options := iso.DesignOptions{Previous: &before.State}
		unchanged, _ := json.Marshal(before)
		for _, op := range []iso.EditOp{
			{Kind: "set-field", Target: "node", ID: "gateway", Fields: map[string]string{"geom.w": "148"}},
			{Kind: "move", Target: "node", ID: "gateway", DWX: 30, DWY: 20},
			{Kind: "set-field", Target: "edge", CI: 0, Fields: map[string]string{"stroke.width": "3"}},
		} {
			cold, coldResult, err := iso.ApplyDesignOpText("yaml", src, op, options)
			if err != nil {
				t.Fatalf("model=%v op=%+v: %v", model, op, err)
			}
			warm, warmResult, err := engine.ApplyDesignOpFromResult("yaml", src, op, options, before)
			if err != nil {
				t.Fatal(err)
			}
			if string(cold) != string(warm) || !reflect.DeepEqual(coldResult.Scene, warmResult.Scene) || !reflect.DeepEqual(coldResult.State, warmResult.State) || !reflect.DeepEqual(coldResult.Report, warmResult.Report) {
				t.Fatalf("model=%v op=%s: cached edit changed accepted geometry/report", model, op.Kind)
			}
			now, _ := json.Marshal(before)
			if string(now) != string(unchanged) {
				t.Fatal("edit mutated retained drawing")
			}
		}
	}
}

func TestObservedDesignPreviewKeepsSubmittedGeometry(t *testing.T) {
	for _, model := range []bool{false, true} {
		doc := portableModelDocument(t)
		if !model {
			doc.Scene().Parts[0].Appearance = nil
		}
		for _, projection := range []string{"iso", "top"} {
			doc.Canvas = &iso.Canvas{Projection: projection}
			encoded, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			bound, err := iso.ParseJSON(encoded)
			if err != nil {
				t.Fatal(err)
			}
			design, err := iso.DesignScene(bound, iso.DesignOptions{})
			if err != nil {
				t.Fatal(err)
			}
			for _, view := range []string{"", "iso", "top"} {
				want := design.Preview(view)
				got := editing.PreviewDesignObserved(design, view)
				if got.SVG != want.SVG || !reflect.DeepEqual(got.Model, want.Model) || !reflect.DeepEqual(got.ScreenLabels, want.ScreenLabels) {
					t.Fatalf("authored %s preview %s changed submitted drawing or selection", projection, view)
				}
				if len(got.Routes) != len(want.Routes) {
					t.Fatal("lost routes")
				}
				for i := range got.Routes {
					if !reflect.DeepEqual(got.Routes[i].World3D, want.Routes[i].World3D) {
						t.Fatal("changed editable route")
					}
				}
			}
		}
	}
}

func TestCandidateDisplayReportMatchesFullEvaluation(t *testing.T) {
	raw, err := os.ReadFile("docs/assets/office-network/before.isotopo.json")
	if err != nil {
		t.Fatal(err)
	}
	p, err := iso.ParseDesignProject(raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, projection := range []string{"iso", "top"} {
		t.Run(projection, func(t *testing.T) {
			doc, err := iso.ParseYAML([]byte(p.Source))
			if err != nil {
				t.Fatal(err)
			}
			doc.Canvas.Projection = projection
			opts := iso.DesignOptions{Previous: &p.State}
			got, err := engine.DesignScene(doc, opts)
			if err != nil {
				t.Fatal(err)
			}
			want, err := editing.DesignScene(doc, opts, engine.RenderSceneWithReport)
			if err != nil {
				t.Fatal(err)
			}
			if got.Report.Display == nil || len(got.Report.Display.Targets) != 1 || got.Report.Display.Targets[0].Width != got.State.DisplayWidth {
				t.Fatal("missing actual display width")
			}
			if !reflect.DeepEqual(got.Report, want.Report) || got.Candidate != want.Candidate || got.Scene.SVG != want.Scene.SVG {
				t.Fatal("deferring the display pass changed the chosen drawing or its report")
			}
		})
	}
}
