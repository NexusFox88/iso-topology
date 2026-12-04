package integration_test

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/engine"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/render"
)

func TestDisplayReadabilityUsesSubmittedSVG(t *testing.T) {
	doc, err := input.ParseYAML([]byte(`theme: {use: technical}
nodes:
  scene:
    shape: composite
    layout: {mode: row}
    parts:
      - id: api
        shape: rectangle
        content: {header: Service, rows: [POST /orders]}
      - {id: store, shape: cylinder, label: Database}
    connectors: [{from: api, to: store, label: Writes}]
`))
	if err != nil {
		t.Fatal(err)
	}
	before, _ := json.Marshal(doc)
	plain := render.RenderScene(doc)
	observed, report := engine.RenderSceneWithReport(doc)
	if observed.SVG != plain.SVG {
		t.Fatal("display observation changed drawing")
	}
	if report.Display == nil || report.Display.Status != "complete" || report.Display.MeasuredText < 4 {
		t.Fatalf("missing body/edge text: %+v", report.Display)
	}
	at := diagnostics.ObserveDisplayReadability(observed.SVG, 576, 1152)
	if math.Abs(at.Targets[1].MinimumEmPX-2*at.Targets[0].MinimumEmPX) > .02 {
		t.Fatal("display scale ignored")
	}
	after, _ := json.Marshal(doc)
	if string(before) != string(after) {
		t.Fatal("observation mutated source")
	}
}
