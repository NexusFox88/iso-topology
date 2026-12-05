package iso25d

import (
	"encoding/xml"
	"io"
	"math"
	"strconv"
	"strings"
	"testing"
)

// Observe emitted SVG rather than regenerating the expected outline from the
// implementation helper. Depth faces must cover precisely the painted body.
func TestSpatialRoundedFacesMatchActualSVG(t *testing.T) {
	for _, o := range []ConvertOpts{
		{Width: 170, Depth: 90, Height: 23, CornerRadius: 12},
		{Width: 170, Depth: 90, Height: 23, CornerRadius: 12, FaceSplit: true},
		{Width: 40, Depth: 90, Height: 60, CornerRadius: 1000, FaceSplit: true},
		{Width: 40, Depth: 40, Height: 60, CornerRadius: 1000},
	} {
		spatial := ShapeSpatialBody("rectangle", o)
		if spatial.Reason != "" {
			t.Fatal(spatial.Reason)
		}
		svg := Convert2DTo25D("rectangle", o)
		actual := svgBodyPolygons(t, svg)
		ox, oy := PartOriginOffset("rectangle", o)
		for _, p := range actual {
			for i := range p {
				p[i][0] -= ox
				p[i][1] -= oy
			}
		}
		var faces [][][2]float64
		for _, f := range spatial.Faces {
			var p [][2]float64
			for _, w := range f.World {
				p = append(p, [2]float64{(w[0] - w[1]) * math.Sqrt(3) / 2, (w[0]+w[1])/2 - w[2]})
			}
			faces = append(faces, p)
		}
		for x := -o.Depth; x <= o.Width; x += 2.19 {
			for y := -o.Height - 2; y < o.Width+o.Depth; y += 2.37 {
				p := [2]float64{x, y}
				if oracleInside(p, faces) != oracleInside(p, actual) && oracleBoundaryDistance(p, actual) > .02 {
					t.Fatalf("coverage mismatch %+v at %v", o, p)
				}
			}
		}
		lines := roundedSVGStrokeOracle(t, svg, ox, oy)
		if len(lines) != len(spatial.Strokes) {
			t.Fatalf("%d spatial borders != %d actual: invented subdivision seams", len(spatial.Strokes), len(lines))
		}
		used := make([]bool, len(lines))
		for _, stroke := range spatial.Strokes {
			var p [2][2]float64
			for k, w := range stroke.World {
				p[k] = [2]float64{(w[0] - w[1]) * math.Sqrt(3) / 2, (w[0]+w[1])/2 - w[2]}
			}
			found := false
			for i, line := range lines {
				close := func(a, b [2]float64) bool { return math.Hypot(a[0]-b[0], a[1]-b[1]) < .02 }
				if !used[i] && ((close(p[0], line[0]) && close(p[1], line[1])) || (close(p[0], line[1]) && close(p[1], line[0]))) {
					used[i] = true
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("spatial border not painted: %v", p)
			}
		}
	}
}

func roundedSVGStrokeOracle(t *testing.T, svg string, ox, oy float64) [][2][2]float64 {
	t.Helper()
	var out [][2][2]float64
	d := xml.NewDecoder(strings.NewReader(svg))
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		e, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		a := map[string]string{}
		for _, v := range e.Attr {
			a[v.Name.Local] = v.Value
		}
		if a["stroke"] == "" || a["stroke"] == "none" {
			continue
		}
		num := func(s string) float64 {
			v, err := strconv.ParseFloat(s, 64)
			if err != nil {
				t.Fatal(err)
			}
			return v
		}
		switch e.Name.Local {
		case "line":
			out = append(out, [2][2]float64{{num(a["x1"]) - ox, num(a["y1"]) - oy}, {num(a["x2"]) - ox, num(a["y2"]) - oy}})
		case "path":
			f := strings.Fields(strings.ReplaceAll(a["d"], ",", " "))
			var start, last [2]float64
			for i := 0; i < len(f); {
				cmd := f[i]
				i++
				if cmd == "Z" {
					out = append(out, [2][2]float64{last, start})
					continue
				}
				if cmd != "M" && cmd != "L" {
					t.Fatal("unexpected border command", cmd)
				}
				p := [2]float64{num(f[i]) - ox, num(f[i+1]) - oy}
				i += 2
				if cmd == "M" {
					start = p
				} else {
					out = append(out, [2][2]float64{last, p})
				}
				last = p
			}
		}
	}
	return out
}

func TestSpatialRoundedMaterialBoundary(t *testing.T) {
	for _, o := range []ConvertOpts{
		{TopFill: "none"}, {LeftFill: "none"}, {Opacity: .5}, {Stroke: "#0008"}, {StrokeDasharray: "2 3"},
		{FaceSplit: true, RightFill: "none"},
		{FaceSurfaces: map[string]*FaceSurface{"side": {Fill: &FaceFill{Color: "transparent"}}}},
		{FaceSplit: true, FaceSurfaces: map[string]*FaceSurface{"left": {Strokes: []FaceStrokeLayer{{Color: "red", Width: 2}}}}},
	} {
		o.CornerRadius = 10
		if got := ShapeSpatialBody("rectangle", o); got.Reason == "" {
			t.Fatalf("uncertain material accepted %+v", o)
		}
	}
	if got := ShapeSpatialBody("rectangle", ConvertOpts{CornerRadius: 10, Stroke: "none"}); got.Reason != "" || len(got.Strokes) != 0 {
		t.Fatal("borderless opaque body", got.Reason)
	}
}

func TestSpatialPrismMaterialBoundary(t *testing.T) {
	for _, shape := range []string{"triprism", "hexprism", "octprism"} {
		for _, o := range []ConvertOpts{{TopFill: "none"}, {LeftFill: "transparent"}, {Opacity: .4}, {Stroke: "#0008"}, {StrokeDasharray: "2 3"}, {FaceSurfaces: map[string]*FaceSurface{"*": {Fill: &FaceFill{Color: "transparent"}}}}} {
			if b := ShapeSpatialBody(shape, o); b.Reason == "" {
				t.Fatalf("%s accepted uncertain material %+v", shape, o)
			}
		}
		if b := ShapeSpatialBody(shape, ConvertOpts{Stroke: "none"}); b.Reason != "" {
			t.Fatal(shape, b.Reason)
		}
	}
}
