package layout_test

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/iso25d"
)

func TestProjectedTracksClearTallNodes(t *testing.T) {
	for _, count := range []int{6, 12, 30} {
		for _, cols := range []int{1, 3, 6} {
			gap := .5
			n := &model.Node{Shape: "composite", Layout: &model.Layout{Mode: "grid", Cols: cols, Gap: &gap}}
			for i := 0; i < count; i++ {
				shape := []string{"rectangle", "hexprism", "cylinder", "rack"}[i%4]
				n.Parts = append(n.Parts, &model.CompositePart{ID: fmt.Sprint(i), Shape: shape, Geom: &model.Geom{W: 100 + float64(i%3)*30, D: 80 + float64(i%4)*20, H: 20 + float64(i%5)*35}})
			}
			doc := &model.Document{Nodes: map[string]*model.Node{"scene": n}}
			before, _ := json.Marshal(doc)
			run := func() *model.Node {
				copy := scene.CloneDocParts(doc).Nodes["scene"]
				layout.ApplyLayout(copy, nil)
				return copy
			}
			a, b := run(), run()
			if !reflect.DeepEqual(a, b) {
				t.Fatal("layout is nondeterministic")
			}
			after, _ := json.Marshal(doc)
			if string(before) != string(after) {
				t.Fatal("layout evaluation changed authored source")
			}
			polys := make([][][][2]float64, count)
			for i, p := range a.Parts {
				g := p.Geom
				body := iso25d.ShapeBody(p.Shape, iso25d.ConvertOpts{Width: g.W, Depth: g.D, Height: g.H})
				for _, poly := range body.Polygons {
					for j := range poly {
						poly[j][0] += (p.Offset.WX - p.Offset.WY) * math.Sqrt(3) / 2
						poly[j][1] += (p.Offset.WX + p.Offset.WY) / 2
					}
					polys[i] = append(polys[i], poly)
				}
			}
			for i := range polys {
				for j := i + 1; j < count; j++ {
					for _, x := range polys[i] {
						for _, y := range polys[j] {
							work := 1000000
							inter, ok := geometry.PainterIntersection(geometry.SpatialCCW(x), geometry.SpatialCCW(y), &work)
							if !ok || math.Abs(geometry.PolygonSignedArea(inter)) > .02 {
								t.Fatalf("%d/%d nodes %d and %d overlap after layout", count, cols, i, j)
							}
						}
					}
				}
			}
		}
	}
}

func TestProjectedTracksPreserveTopAndAuthoredDeltas(t *testing.T) {
	makeNode := func(delta bool) *model.Node {
		n := &model.Node{Shape: "composite", Layout: &model.Layout{Mode: "grid", Cols: 2}}
		for i := 0; i < 4; i++ {
			n.Parts = append(n.Parts, &model.CompositePart{Shape: "rectangle", Geom: &model.Geom{W: 100, D: 100, H: 160}})
		}
		if delta {
			n.Parts[3].Offset = &model.WorldPoint{WX: 17, WY: -9, WZ: 5}
		}
		return n
	}
	iso, manual, top := makeNode(false), makeNode(true), makeNode(false)
	layout.ApplyLayout(iso, nil)
	layout.ApplyLayout(manual, nil)
	layout.ApplyLayout(top, &model.Canvas{Projection: "top"})
	if top.Parts[1].Offset.WX != 180 || top.Parts[2].Offset.WY != 180 {
		t.Fatal("top-down footprint spacing changed")
	}
	if iso.Parts[3].Offset.WX <= top.Parts[3].Offset.WX {
		t.Fatal("tall-node clearance not applied")
	}
	x, y := iso.Parts[3].Offset, manual.Parts[3].Offset
	if math.Abs(y.WX-x.WX-17) > 1e-8 || math.Abs(y.WY-x.WY+9) > 1e-8 || y.WZ != 5 {
		t.Fatal("authored delta cancelled")
	}
}
