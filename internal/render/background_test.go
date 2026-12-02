package render

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"strings"
	"testing"

	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/svgdoc"
)

func TestCanvasGridUsesContinuousVectors(t *testing.T) {
	for _, mode := range []string{"iso", "grid", "hatch", "dots", "unknown"} {
		t.Run(mode, func(t *testing.T) {
			svg := injectCanvasBackground(`<svg viewBox="-161 -128 1613 1008"><g id="scene"/></svg>`, &model.Canvas{Background: "#F4EEE1", Grid: mode, GridStep: 40, GridColor: "#E2D7C0"})
			if strings.Contains(svg, "<pattern") {
				t.Fatal("canvas reintroduced repeated background tiles")
			}
			if strings.Count(svg, `fill="#F4EEE1"`) != 1 {
				t.Fatal("ground must be painted once")
			}
			if strings.Index(svg, `data-layer="canvas-grid"`) > strings.Index(svg, `id="scene"`) {
				t.Fatal("grid covers scene")
			}
			dec := xml.NewDecoder(strings.NewReader(svg))
			for {
				tok, err := dec.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				el, ok := tok.(xml.StartElement)
				if !ok || el.Name.Local != "path" {
					continue
				}
				var d string
				for _, a := range el.Attr {
					if a.Name.Local == "d" {
						d = a.Value
					}
				}
				for _, segment := range strings.Split(d, "M ")[1:] {
					var x1, y1, x2, y2 float64
					if _, err := fmt.Sscanf(segment, "%f,%f L %f,%f", &x1, &y1, &x2, &y2); err != nil {
						t.Fatal(err)
					}
					if x1 == x2 || math.Abs(math.Abs((y2-y1)/(x2-x1))-1/math.Sqrt(3)) > .0001 {
						t.Fatalf("unexpected grid axis: %s", segment)
					}
					if x1 != -161 || x2 != 1452 {
						t.Fatal("line does not span entire viewport")
					}
				}
			}
		})
	}
}

func TestCanvasGridCoversFinalViewport(t *testing.T) {
	n := &model.Node{Shape: "composite", Parts: []*model.CompositePart{{ID: "one", Shape: "box"}}}
	c := &model.Canvas{Background: "white", Grid: "iso", Padding: 121, AspectRatio: 2.3}
	svg := RenderWithCanvas(n, nil, c, nil)
	root, err := svgdoc.FindRootSVG(svg)
	if err != nil {
		t.Fatal(err)
	}
	x, y, w, h, err := svgdoc.ParseViewBox(svgdoc.ExtractAttr(root.Tag(), "viewBox"))
	if err != nil {
		t.Fatal(err)
	}
	bounds := fmt.Sprintf(`x="%.2f" y="%.2f" width="%.2f" height="%.2f"`, x, y, w, h)
	if strings.Count(svg, bounds) != 2 {
		t.Fatalf("ground and clip must both cover padded/aspect-adjusted viewport: %s", bounds)
	}
	observed, _ := RenderWithRouteInfo(n, nil, c, nil)
	if observed != svg {
		t.Fatal("observation changes background")
	}
}

func TestBackgroundPaintAPIIsSelfContained(t *testing.T) {
	for _, mode := range []model.BackgroundMode{model.BgGrid, model.BgDots, model.BgHatch} {
		var defs strings.Builder
		fill := EmitBackgroundDefs(&defs, &model.RenderOpts{Background: mode, BgColor: "white", BgGridColor: "gray"})
		if !strings.HasPrefix(fill, "url(#bg-") || !strings.Contains(defs.String(), `stroke="none"`) {
			t.Fatal("paint API lost its fill reference or explicit stroke isolation")
		}
	}
	for _, mode := range []string{"none", "solid"} {
		svg := injectCanvasBackground(`<svg viewBox="0 0 100 100"/>`, &model.Canvas{Background: "#abc", Grid: mode})
		if strings.Contains(svg, `data-layer="canvas-grid"`) {
			t.Fatal("solid background gained a grid")
		}
	}
}

func TestCanvasGridBoundsWork(t *testing.T) {
	for _, step := range []float64{.00001, math.NaN(), math.Inf(1)} {
		_, expanded := canvasGrid(&model.RenderOpts{Background: model.BgGrid, BgGridStep: step}, 0, 0, 1000, 1000)
		if expanded {
			t.Fatalf("unsafe expansion at step %g", step)
		}
	}
	dense, expanded := canvasGrid(&model.RenderOpts{Background: model.BgDots, BgGridStep: .1}, 0, 0, 10000, 10000)
	if !expanded || len(dense) > 2000 {
		t.Fatal("unbounded dot expansion")
	}
}

func TestCanvasGridSurvivesPublicViewportHelpers(t *testing.T) {
	original := injectCanvasBackground(`<svg width="100" height="100" viewBox="0 0 100 100"><path id="scene"/></svg>`, &model.Canvas{Background: "white", Grid: "iso", GridColor: "#eee"})
	for name, svg := range map[string]string{
		"pad":    svgdoc.PadViewBox(original, 67),
		"grow":   svgdoc.GrowViewBoxAround(original, svgdoc.MinSvgRect{MinX: -75, MinY: -45, MaxX: 200, MaxY: 210}),
		"aspect": svgdoc.EnforceAspectRatio(original, 3),
	} {
		t.Run(name, func(t *testing.T) {
			root, err := svgdoc.FindRootSVG(svg)
			if err != nil {
				t.Fatal(err)
			}
			x, y, w, h, err := svgdoc.ParseViewBox(svgdoc.ExtractAttr(root.Tag(), "viewBox"))
			if err != nil {
				t.Fatal(err)
			}
			bounds := fmt.Sprintf(`x="%.2f" y="%.2f" width="%.2f" height="%.2f"`, x, y, w, h)
			if strings.Count(svg, bounds) != 2 {
				t.Fatal("grid did not follow resized backdrop")
			}
			if strings.Count(svg, `data-layer="canvas-grid"`) != 1 || !strings.Contains(svg, `id="scene"`) {
				t.Fatal("resize damaged scene")
			}
			if !strings.Contains(svg, `fill="white" stroke="none"`) {
				t.Fatal("background inherited stroke after resize")
			}
		})
	}
}
