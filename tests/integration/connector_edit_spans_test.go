package integration_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/render"
	"github.com/MarkovWangRR/iso-topology/internal/routing"
)

func editMappingFixture(world [][3]float64) *routing.ConnectorRoute {
	points := make([][2]float64, len(world))
	for i, w := range world {
		points[i][0], points[i][1] = geometry.ProjectIso(w[0], w[1], w[2])
	}
	r := &routing.ConnectorRoute{Routing: "orthogonal", World3D: world, Screen: points, Drawing: &routing.ConnectorDrawing{Kind: "polyline", Points: routing.SvgPoints(points)}}
	r.Drawing.Provenance = routing.NewConnectorPathTrace(points, world, false, [2]float64{}).Finish(r.Drawing)
	return r
}

func TestConnectorEditSourceSurvivesRemovedOverlap(t *testing.T) {
	r := editMappingFixture([][3]float64{{0, 0, 0}, {100, 0, 0}, {20, 20, 20}, {120, 20, 20}})
	// The endpoint clip removed all later legs. They must not veto editing a
	// remaining, precisely identified source, even with identical projections.
	r.Drawing.Points = r.Drawing.Points[:2]
	r.Drawing.Provenance.Segments = r.Drawing.Provenance.Segments[:1]
	want := []routing.ConnectorEditSpan{{Segment: 0, T0: 0, T1: 1, RouteSegment: 0}}
	if got := routing.ConnectorEditSpans(r); !reflect.DeepEqual(got, want) {
		t.Fatalf("removed geometry blocked known source: %v want %v", got, want)
	}
	// A source consumer must not need the old inverse-lookup screen track.
	r.Screen = nil
	if got := routing.ConnectorEditSpans(r); !reflect.DeepEqual(got, want) {
		t.Fatal("edit identity still depends on projected search", got)
	}
}

func TestConnectorEditFinalOverlapIntervals(t *testing.T) {
	r := editMappingFixture([][3]float64{{0, 0, 0}, {100, 0, 0}, {70, 20, 20}, {170, 20, 20}})
	got := routing.ConnectorEditSpans(r)
	if len(got) != 2 || got[0].RouteSegment != 0 || got[1].RouteSegment != 2 || got[0].T0 != 0 || math.Abs(got[0].T1-.5) > 1e-4 || math.Abs(got[1].T0-.5) > 1e-4 || got[1].T1 != 1 {
		t.Fatal("final projected overlap must exclude only the ambiguous intervals", got)
	}
}

func TestConnectorEditRejectsUnverifiedSource(t *testing.T) {
	for _, kind := range []string{"missing", "derived", "unresolved", "index", "parameter", "nan", "height", "displacement"} {
		t.Run(kind, func(t *testing.T) {
			r := editMappingFixture([][3]float64{{0, 0, 0}, {100, 0, 0}})
			s := &r.Drawing.Provenance.Segments[0]
			switch kind {
			case "missing":
				r.Drawing.Provenance = nil
			case "derived", "unresolved":
				s.Kind = kind
			case "index":
				s.Source.Segment = 4
			case "parameter":
				s.Source.T0 = -1
			case "nan":
				s.ProjectionError = math.NaN()
			case "height":
				s.World[0][2] += 10
			case "displacement":
				r.Drawing.Points[0][1] += 1
			}
			if got := routing.ConnectorEditSpans(r); len(got) != 0 {
				t.Fatal("invalid source was mapped to an edit", got)
			}
		})
	}
}

func TestConnectorEditCorpusUsesProducedIdentity(t *testing.T) {
	count := 0
	walkSampleDocs(t, func(t *testing.T, name string, doc *model.Document) {
		if doc.Scene() == nil {
			return
		}
		_, routes := render.RenderWithRouteInfo(doc.Scene(), doc.Theme, doc.Canvas, doc.Annotations)
		for _, r := range routes {
			before := append([]routing.ConnectorEditSpan(nil), r.Drawing.Editable...)
			r.Screen = nil
			if got := routing.ConnectorEditSpans(&r); !reflect.DeepEqual(got, before) {
				t.Fatal("editable identity relies on old screen search", got, before)
			}
			for _, s := range before {
				p := r.Drawing.Provenance.Segments[s.Segment]
				if p.Kind != "source" || p.Source.Segment != s.RouteSegment || !(s.T0 >= 0 && s.T1 <= 1 && s.T1 > s.T0) {
					t.Fatal("wrong produced edit identity", s, p)
				}
				count++
			}
		}
	})
	if count == 0 {
		t.Fatal("empty edit corpus")
	}
	t.Logf("validated %d explicit edit intervals", count)
}
