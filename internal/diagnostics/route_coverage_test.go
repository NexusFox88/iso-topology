package diagnostics

import (
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/render"
	"testing"
)

func TestSubmittedRouteCoverageFindsScreenObstruction(t *testing.T) {
	d, e := input.ParseYAML([]byte(`nodes:
  scene:
    shape: composite
    parts:
      - {id: source, shape: rectangle, geom: {w: 100, d: 100, h: 20}, offset: {wx: 0}}
      - {id: wall, shape: rectangle, geom: {w: 100, d: 200, h: 100}, offset: {wx: 200, wy: -40}}
      - {id: target, shape: rectangle, geom: {w: 100, d: 100, h: 20}, offset: {wx: 400}}
    connectors:
      - {from: source, to: target, routing: straight}
`))
	if e != nil {
		t.Fatal(e)
	}
	observed := render.RenderSceneObserved(d, true)
	defects := SubmittedRouteCoverage(&observed)
	found := false
	for k, v := range defects {
		if k.A == "wall" && k.Edge == 0 && v > 1 {
			found = true
		}
	}
	if !found {
		t.Fatalf("missed actual opaque stroke coverage: %+v", defects)
	}
	if len(SubmittedRouteCoverageReport(&observed)) == 0 {
		t.Fatal("hidden route missing from report")
	}
}
