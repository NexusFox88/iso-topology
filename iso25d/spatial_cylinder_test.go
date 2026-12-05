package iso25d

import (
	"encoding/xml"
	"io"
	"math"
	"strconv"
	"strings"
	"testing"
)

func TestSpatialCylinderMatchesEmittedEllipse(t *testing.T) {
	for _, shape := range []string{"cylinder", "queue", "stored_data"} {
		for _, o := range []ConvertOpts{{}, {Width: 120, Depth: 35, Height: 60}, {Width: 321, Depth: 200, Height: 15}, {Width: 20, Depth: 90, Height: 5}} {
			body := ShapeSpatialBody(shape, o)
			if body.Reason != "" {
				t.Fatal(body.Reason)
			}
			if body.SurfaceError > .005 || body.SurfaceError <= 0 {
				t.Fatal("missing curve error", body.SurfaceError)
			}
			svg := Convert2DTo25D(shape, o)
			dec := xml.NewDecoder(strings.NewReader(svg))
			attrs := map[string]string{}
			for {
				tok, e := dec.Token()
				if e == io.EOF {
					break
				}
				if e != nil {
					t.Fatal(e)
				}
				el, ok := tok.(xml.StartElement)
				if !ok || el.Name.Local != "ellipse" {
					continue
				}
				a := map[string]string{}
				for _, v := range el.Attr {
					a[v.Name.Local] = v.Value
				}
				if a["data-face"] == "top" {
					attrs = a
					break
				}
			}
			num := func(k string) float64 {
				v, e := strconv.ParseFloat(attrs[k], 64)
				if e != nil {
					t.Fatal(e)
				}
				return v
			}
			ox, oy := PartOriginOffset(shape, o)
			cx, cy, rx, ry := num("cx")-ox, num("cy")-oy, num("rx"), num("ry")
			var polys [][][2]float64
			for _, f := range body.Faces {
				var p [][2]float64
				for _, w := range f.World {
					p = append(p, [2]float64{(w[0] - w[1]) * math.Sqrt(3) / 2, (w[0]+w[1])/2 - w[2]})
				}
				polys = append(polys, p)
			}
			// Uniform coverage samples compare with the SVG ellipse's analytic capsule,
			// not the production tessellator or its sampled outline.
			h := body.Size[2]
			for x := cx - rx - 2; x < cx+rx+2; x += 1.71 {
				for y := cy - ry - 2; y < cy+h+ry+2; y += 1.93 {
					q := 1 - math.Pow((x-cx)/rx, 2)
					inside := false
					distance := math.Abs(math.Abs(x-cx) - rx)
					if q >= 0 {
						arc := ry * math.Sqrt(q)
						inside = y > cy-arc && y < cy+h+arc
						distance = math.Min(distance, math.Min(math.Abs(y-(cy-arc)), math.Abs(y-(cy+h+arc))))
					}
					if distance > .03 && inside != oracleInside([2]float64{x, y}, polys) {
						t.Fatalf("%s coverage mismatch at %g %g", shape, x, y)
					}
				}
			}
			// No stroke on facet meridians: roof perimeter, front bottom arc, two tangents.
			n := len(body.Faces[0].World)
			if len(body.Strokes) != n+n/2+2 {
				t.Fatal("invented seam", len(body.Strokes), n)
			}
			for _, v := range body.Faces[0].World {
				radius := math.Hypot(v[0]-body.Size[0]/2, v[1]-body.Size[1]/2)
				if math.Abs(radius-body.CylinderRadius) > 1e-8 {
					t.Fatal("ellipse and volume disagree")
				}
			}
		}
	}
}
func TestSpatialCylinderMaterialAndBudget(t *testing.T) {
	for _, o := range []ConvertOpts{{TopFill: "none"}, {LeftFill: "transparent"}, {RightGradient: &FaceGradient{From: "red", To: "transparent"}}, {StrokeDasharray: "3 2"}, {Opacity: .3}, {Width: 1e8}, {FaceSurfaces: map[string]*FaceSurface{"top": {Strokes: []FaceStrokeLayer{{Color: "red", Width: 2}}}}}} {
		if b := ShapeSpatialBody("cylinder", o); b.Reason == "" {
			t.Fatalf("uncertain surface accepted %+v", o)
		}
	}
	if b := ShapeSpatialBody("cylinder", ConvertOpts{Stroke: "none"}); b.Reason != "" || len(b.Strokes) != 0 {
		t.Fatal("opaque borderless cylinder", b.Reason)
	}
}
