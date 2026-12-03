package integration_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/render"
)

func TestPlanDocumentationRoutingBenchmarks(t *testing.T) {
	var manifest struct{ Examples []struct{ Source string } }
	b, err := os.ReadFile("tools/gen-doc-images/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, &manifest); err != nil {
		t.Fatal(err)
	}
	improved := 0
	for _, example := range manifest.Examples {
		t.Run(example.Source, func(t *testing.T) {
			data, err := os.ReadFile(example.Source)
			if err != nil {
				t.Fatal(err)
			}
			d, err := iso.LoadInput(context.Background(), strings.TrimPrefix(filepath.Ext(example.Source), "."), data, iso.LayoutDagre)
			if err != nil {
				t.Fatal(err)
			}
			if d.Canvas == nil {
				d.Canvas = &iso.Canvas{}
			}
			d.Canvas.Projection = "top"
			before, _ := json.Marshal(d)
			_, _, baseline := render.BuildPlanModelBase(d.Scene(), d.Theme, d.Canvas, true)
			_, _, got := render.BuildPlanModel(d.Scene(), d.Theme, d.Canvas)
			if len(got) != len(baseline) {
				t.Fatal("lost connector")
			}
			oldBends, newBends := 0, 0
			for i, e := range got {
				oldBends += geometry.PlanBends(baseline[i].Pts)
				newBends += geometry.PlanBends(e.Pts)
				if e.C != baseline[i].C || e.From.Id != baseline[i].From.Id || e.To.Id != baseline[i].To.Id {
					t.Fatal("changed graph")
				}
			}
			if newBends > oldBends {
				t.Fatalf("unnecessary turns increased: %d -> %d", oldBends, newBends)
			}
			if newBends < oldBends {
				improved++
			}
			t.Logf("bends %d -> %d", oldBends, newBends)
			_, _, again := render.BuildPlanModel(d.Scene(), d.Theme, d.Canvas)
			if !reflect.DeepEqual(got, again) {
				t.Fatal("nondeterministic scene")
			}
			after, _ := json.Marshal(d)
			if string(before) != string(after) {
				t.Fatal("changed authored source")
			}
		})
	}
	if len(manifest.Examples) < 20 || improved < 10 {
		t.Fatalf("benchmark coverage: %d examples, %d improved", len(manifest.Examples), improved)
	}
}

func TestPlanSubstrateDoesNotHideBoardConnections(t *testing.T) {
	data, err := os.ReadFile("samples/topology/platform-board/input.yaml")
	if err != nil {
		t.Fatal(err)
	}
	d, err := iso.LoadInput(context.Background(), "yaml", data, iso.LayoutDagre)
	if err != nil {
		t.Fatal(err)
	}
	d.Canvas.Projection = "top"
	svg := render.RenderScene(d).SVG
	edge := strings.Index(svg, `marker-end="url(#planarrow)"`)
	if edge < 0 {
		t.Fatal("missing connections")
	}
	for _, id := range []string{"plate_base", "plate_mid", "plate_top"} {
		if p := strings.Index(svg, `data-part-id="`+id+`"`); p < 0 || p > edge {
			t.Fatalf("%s covers connectors", id)
		}
	}
	if strings.Index(svg, `data-part-id="cpu"`) < edge {
		t.Fatal("CPU must remain above connectors")
	}
}
