package diagnostics

import (
	"reflect"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/input"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/quality"
	"github.com/NexusFox88/iso-topology/internal/render"
)

func TestIsoScoreGeometryPreservesPlanFallback(t *testing.T) {
	doc, err := input.ParseYAML([]byte(`nodes:
  scene:
    shape: composite
    parts:
      - { id: a, shape: rectangle, geom: { w: 80, d: 80, h: 20 }, offset: { wx: 0, wy: 0 } }
      - { id: b, shape: rectangle, geom: { w: 80, d: 80, h: 20 }, offset: { wx: 300, wy: 200 } }
      - { id: c, shape: rectangle, geom: { w: 80, d: 80, h: 20 }, offset: { wx: 0, wy: 400 } }
    connectors:
      - { from: a, to: b, routing: orthogonal2 }
      - { from: b, to: c, routing: orthogonal2 }
`))
	if err != nil {
		t.Fatal(err)
	}
	n := doc.Scene()
	routes := IsoCollectedRoutes(n, doc.Theme, doc.Canvas, false)
	if len(routes) != 2 {
		t.Fatalf("expected two observed routes, got %v", routes)
	}
	for _, mode := range []string{"", "negotiated"} {
		canvas := &model.Canvas{Routing: mode}
		for name, observed := range map[string]map[int][][2]float64{
			"complete": routes, "partial": {1: routes[1]}, "wrong index": {0: routes[0], 2: routes[1]}, "missing": nil,
		} {
			t.Run(mode+"-"+name, func(t *testing.T) {
				rects, _, want := render.BuildPlanModel(n, doc.Theme, canvas)
				for i := range want {
					if path, ok := observed[want[i].Ci]; ok {
						want[i].Pts = path
					}
				}
				gotRects, got := isoScoreGeometry(n, doc.Theme, canvas, observed)
				if len(want) != 2 || len(got) != len(want) || !reflect.DeepEqual(gotRects, rects) {
					t.Fatal("plan footprints or edge count changed")
				}
				for i, e := range got {
					// Refined and FramePts only control flat export bounds.
					w := want[i]
					if e.Ci != w.Ci || !reflect.DeepEqual(e.C, w.C) || !reflect.DeepEqual(e.From, w.From) || !reflect.DeepEqual(e.To, w.To) || !reflect.DeepEqual(e.Pts, w.Pts) {
						t.Fatalf("edge %d changed: got %v, want %v", i, e.Pts, w.Pts)
					}
				}
				a, b := quality.VisualDefects{}, quality.VisualDefects{}
				if !reflect.DeepEqual(quality.EvalGeomWithDefects(gotRects, got, a), quality.EvalGeomWithDefects(rects, want, b)) || !reflect.DeepEqual(a, b) {
					t.Fatal("different route score or defect attribution")
				}
			})
		}
	}
}
