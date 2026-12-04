package iso25d

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestFaceDetailValidation(t *testing.T) {
	good := FaceDetail{Kind: "slots", X: .1, Y: .2, W: .8, H: .6, Count: 4}
	if err := FaceDetailError(good); err != "" {
		t.Fatal(err)
	}
	for _, change := range []func(*FaceDetail){
		func(d *FaceDetail) { d.Kind = "script" }, func(d *FaceDetail) { d.W = 0 },
		func(d *FaceDetail) { d.Count = 33 }, func(d *FaceDetail) { d.X = .9 },
		func(d *FaceDetail) { d.Radius = .6 }, func(d *FaceDetail) { d.Y = math.NaN() },
	} {
		d := good
		change(&d)
		if FaceDetailError(d) == "" {
			t.Fatalf("invalid detail accepted: %+v", d)
		}
	}
}

func TestFaceDetailsClipScaleAndPreserveGeometry(t *testing.T) {
	for _, rounded := range []bool{false, true} {
		for _, size := range []float64{80, 160, 320} {
			o := ConvertOpts{Width: size, Depth: size * .75, Height: 32, FaceSplit: rounded}
			if rounded {
				o.CornerRadius = 8
			}
			before := ShapeBody("rectangle", o)
			o.FaceSurfaces = map[string]*FaceSurface{}
			for _, name := range []string{"top", "left", "right"} {
				o.FaceSurfaces[name] = &FaceSurface{Details: []FaceDetail{
					{Kind: "inset", X: .08, Y: .1, W: .84, H: .8, Stroke: "#4B6251", Radius: .1},
					{Kind: "slots", X: .1, Y: .2, W: .35, H: .5, Fill: "#78917D", Count: 4},
					{Kind: "indicator", X: .7, Y: .4, W: .08, H: .15, Fill: "#D9B56C"},
				}}
			}
			if !reflect.DeepEqual(before, ShapeBody("rectangle", o)) {
				t.Fatal("decorations changed docking geometry")
			}
			svg := Convert2DTo25D("rectangle", o)
			if strings.Count(svg, `pointer-events="none"`) != 3 || strings.Count(svg, `clipPathUnits="userSpaceOnUse"`) != 3 || strings.Count(svg, `data-detail="slots"`) != 12 {
				t.Fatal("missing clipped face components")
			}
			if !strings.Contains(svg, `data-face="top-details"`) || !strings.Contains(svg, `data-face="left-details"`) || !strings.Contains(svg, `data-face="right-details"`) {
				t.Fatal("face regions missing")
			}
			dec := xml.NewDecoder(strings.NewReader(svg))
			for {
				_, err := dec.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			if !ShapePaint("rectangle", o, .5).Uncertain {
				t.Fatal("detail coverage must not falsely certify transparent material coverage")
			}
			o.Wireframe = true
			if strings.Contains(Convert2DTo25D("rectangle", o), `data-detail=`) {
				t.Fatal("wireframe emitted filled decorations")
			}
		}
	}
}

func TestPrismDetailsFollowRealFacePlanes(t *testing.T) {
	for shape, n := range map[string]int{"triprism": 3, "hexprism": 6, "octprism": 8} {
		for _, scale := range []float64{.5, 1, 2} {
			o := ConvertOpts{Width: 180 * scale, Depth: 120 * scale, Height: 35 * scale, Margin: 24}
			before := ShapeBody(shape, o)
			o.FaceSurfaces = map[string]*FaceSurface{"*": {Details: []FaceDetail{{Kind: "inset", W: 1, H: 1, Fill: "#AAA"}}}}
			svg := Convert2DTo25D(shape, o)
			if !reflect.DeepEqual(before, ShapeBody(shape, o)) {
				t.Fatal("detail moved a prism port/body")
			}
			frames := map[string][6]float64{}
			name := ""
			dec := xml.NewDecoder(strings.NewReader(svg))
			for {
				tok, err := dec.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				if e, ok := tok.(xml.StartElement); ok && e.Name.Local == "g" {
					for _, a := range e.Attr {
						if a.Name.Local == "data-face" {
							name = strings.TrimSuffix(a.Value, "-details")
						}
						if a.Name.Local == "transform" && strings.HasPrefix(a.Value, "matrix(") {
							var f [6]float64
							if _, err := fmt.Sscanf(a.Value, "matrix(%f %f %f %f %f %f)", &f[0], &f[1], &f[2], &f[3], &f[4], &f[5]); err != nil {
								t.Fatal(err)
							}
							frames[name] = f
						}
					}
				}
			}
			base := prismBase(o.Width, o.Depth, n)
			for _, face := range (PrismShapeProvider{}).Faces(o.Width, o.Depth, o.Height, map[string]any{"sides": n}) {
				if !face.Visible {
					continue
				}
				f, ok := frames[face.Name]
				if !ok {
					t.Fatalf("%s missing %s", shape, face.Name)
				}
				if face.Name == "top" {
					// The world origin and the positive x/y directions must
					// agree with the box projection, not a face bbox.
					origin := prismLocal(o.Depth, o.Height, 0, 0, o.Height)
					if math.Abs(f[4]-origin[0]-o.Margin) > .02 || math.Abs(f[5]-origin[1]-o.Margin) > .02 {
						t.Fatal("top plane origin drift")
					}
				} else {
					var k int
					fmt.Sscanf(face.Name, "side%d", &k)
					a, b := base[k], base[(k+1)%n]
					width := math.Hypot(b[0]-a[0], b[1]-a[1])
					x, y := f[0]*width+f[4], f[1]*width+f[5]
					if math.Hypot(x-face.Points[2][0]-o.Margin, y-face.Points[2][1]-o.Margin) > .02 {
						t.Fatal("detail edge detached from prism edge")
					}
				}
			}
		}
	}
}

func TestCylinderDetailsPreserveCurvedRims(t *testing.T) {
	for _, radius := range []float64{30, 80, 160} {
		for _, name := range []string{"left", "right"} {
			var b strings.Builder
			emitCylinderWallDetails(&b, name, 200, 100, radius, radius/math.Sqrt(3), 64, &FaceSurface{Details: []FaceDetail{{Kind: "divider", W: 1, Y: .3, H: .2, Stroke: "#123"}}})
			dec := xml.NewDecoder(strings.NewReader(b.String()))
			found := false
			for {
				tok, err := dec.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				e, ok := tok.(xml.StartElement)
				if !ok || e.Name.Local != "path" {
					continue
				}
				attrs := map[string]string{}
				for _, a := range e.Attr {
					attrs[a.Name.Local] = a.Value
				}
				if attrs["data-detail"] != "divider" {
					continue
				}
				found = true
				// Every emitted point lies on a translated top ellipse.
				fields := strings.Fields(attrs["d"])
				for i := 0; i+2 < len(fields); i += 3 {
					x, err := strconv.ParseFloat(fields[i+1], 64)
					if err != nil {
						t.Fatal(err)
					}
					y, err := strconv.ParseFloat(fields[i+2], 64)
					if err != nil {
						t.Fatal(err)
					}
					value := math.Pow((x-200)/radius, 2) + math.Pow((y-100-.4*64)/(radius/math.Sqrt(3)), 2)
					if math.Abs(value-1) > .002 {
						t.Fatalf("band left cylinder surface: %g", value)
					}
				}
			}
			if !found || !strings.Contains(b.String(), `clip-path="url(#detail-clip-`+name+`)"`) {
				t.Fatal("missing clipped curved band")
			}
		}
	}
}
