package integration_test

import (
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"strings"
	"testing"
)

func TestModelRenderFailureIsNotPartialSuccess(t *testing.T) {
	for _, projection := range []string{"iso", "top"} {
		t.Run(projection, func(t *testing.T) {
			doc := portableModelDocument(t)
			doc.Canvas = &iso.Canvas{Projection: projection}
			doc.Scene().Parts[0].Geom = &iso.Geom{W: 100001, D: 120, H: 60}
			src, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			doc, err = iso.ParseJSON(src)
			if err != nil {
				t.Fatal(err)
			}
			before, _ := json.Marshal(doc)
			for _, draw := range []func(*iso.Document) iso.SceneResult{iso.RenderScene, iso.RenderSceneWithInteraction} {
				result := draw(doc)
				if result.SVG != "" || len(result.Errors) != 1 || len(result.Model) != 0 || len(result.Routes) != 0 {
					t.Fatalf("missing node reported as success: %+v", result.Errors)
				}
				if !strings.Contains(result.Errors[0].Message, "gateway") || !strings.Contains(result.Errors[0].Message, "dimensions") {
					t.Fatalf("unactionable error: %+v", result.Errors)
				}
			}
			_, report := iso.RenderSceneWithReport(doc)
			if len(report.Defects) != 1 || report.Defects[0].Kind != "node-appearance-render" || report.Defects[0].Severity != "error" {
				t.Fatalf("missing render defect: %+v", report.Defects)
			}
			if svg := iso.RenderWithCanvas(doc.Scene(), doc.Theme, doc.Canvas, nil); svg != "" {
				t.Fatal("legacy export published partial SVG")
			}
			if _, err := iso.DesignScene(doc, iso.DesignOptions{}); err == nil || !strings.Contains(err.Error(), "gateway") {
				t.Fatal("design accepted failed candidate", err)
			}
			if _, err := iso.RenderSubgraph(doc, []string{"gateway"}); err == nil {
				t.Fatal("preview accepted missing model")
			}
			after, _ := json.Marshal(doc)
			if string(before) != string(after) {
				t.Fatal("failed render modified authored geometry")
			}
		})
	}
}

func TestModelStandaloneSceneMatchesLegacyProjection(t *testing.T) {
	doc := portableModelDocument(t)
	raw, _ := json.Marshal(doc)
	doc, err := iso.ParseJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	fragment := iso.PartFragments(doc)["gateway"]
	raw, err = json.Marshal(fragment)
	if err != nil {
		t.Fatal(err)
	}
	standalone, err := iso.ParseJSON(raw)
	if err != nil {
		t.Fatal(err)
	}
	for _, view := range []string{"iso", "top"} {
		standalone.Canvas = &iso.Canvas{Projection: view}
		legacy := iso.RenderWithCanvas(standalone.Scene(), standalone.Theme, standalone.Canvas, standalone.Annotations)
		result := iso.RenderScene(standalone)
		if len(result.Errors) > 0 || result.SVG != legacy {
			t.Fatalf("%s standalone render entry points disagree", view)
		}
	}
}
