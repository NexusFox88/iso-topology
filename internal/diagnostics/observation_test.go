package diagnostics_test

import (
	"encoding/json"
	"testing"

	"github.com/MarkovWangRR/iso-topology/internal/diagnostics"
	"github.com/MarkovWangRR/iso-topology/internal/input"
)

func TestRepairObservationsPreserveAuthoredDocument(t *testing.T) {
	doc, err := input.Parse([]byte(`nodes:
  scene:
    shape: composite
    layout: {mode: grid, cols: 2}
    parts:
      - {id: a, shape: rectangle, label: A, geom: {w: 120, d: 100, h: 30}}
      - {id: b, shape: rectangle, label: B, geom: {w: 120, d: 100, h: 30}}
      - {id: c, shape: cylinder, label: C, geom: {w: 100, d: 100, h: 80}}
    connectors:
      - {from: a, to: c, routing: orthogonal}
      - {from: b, to: c, routing: orthogonal}
`))
	if err != nil {
		t.Fatal(err)
	}
	snapshot := func() string {
		b, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	before := snapshot()
	checks := map[string]func(){
		"contrast":          func() { diagnostics.ContrastIssueCount(doc) },
		"occlusion":         func() { diagnostics.OcclusionMessages(doc) },
		"body measure":      func() { diagnostics.BodyOccTotalFrac(doc.Scene(), doc.Theme, doc.Canvas) },
		"route attribution": func() { diagnostics.RoutingDefectConnectors(doc.Scene(), doc.Theme, doc.Canvas) },
	}
	for name, check := range checks {
		t.Run(name, func(t *testing.T) {
			check()
			if snapshot() != before {
				t.Fatal("observation changed authored layout, offsets, style, or routes")
			}
		})
	}
}
