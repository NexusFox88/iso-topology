package integration_test

import (
	"fmt"
	"image"
	"math"
	"strings"
	"testing"

	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/render"
	"github.com/MarkovWangRR/iso-topology/internal/svgdoc"
)

// Compare continuous vectors against the legacy tile primitives in vector space.
// Include fractional zoom, negative origins and inherited SVG stroke styling.
func TestCanvasGridRasterParityAndNoVerticalSeams(t *testing.T) {
	for _, mode := range []string{"grid", "hatch", "dots"} {
		for _, scale := range []float64{.5, 1, 1.5, 2} {
			t.Run(fmt.Sprintf("%s/%g", mode, scale), func(t *testing.T) {
				const x, y, w, h = -161., -128., 640., 400.
				var defs strings.Builder
				_ = render.EmitBackgroundDefs(&defs, &model.RenderOpts{Background: model.BackgroundMode(mode), BgColor: "#ffffff", BgGridColor: "#708090", BgGridStep: 40})
				head := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%g" height="%g" viewBox="%g %g %g %g" stroke="black" stroke-width="4">`, w, h, x, y, w, h)
				ground := fmt.Sprintf(`<rect x="%g" y="%g" width="%g" height="%g" fill="white" stroke="none"/>`, x, y, w, h)
				// Use the legacy diamond/stripe primitive explicitly repeated in
				// vector space. Rasterizers quantize pattern buffers at fractional
				// zoom; that implementation artifact is not our visual contract.
				var tiles strings.Builder
				for row := math.Floor(y/40) - 1; row <= math.Ceil((y+h)/40)+1; row++ {
					for col := math.Floor(x/69.28) - 1; col <= math.Ceil((x+w)/69.28)+1; col++ {
						primitive := ""
						if mode == "dots" {
							// Each lattice vertex is owned once, avoiding duplicate AA.
							primitive = `<circle cx="34.64" cy="0" r="1.6" fill="#708090"/><circle cx="0" cy="20" r="1.6" fill="#708090"/>`
						} else {
							tag := "path"
							if mode == "hatch" {
								tag = "line"
							}
							start := strings.Index(defs.String(), "<"+tag+" ")
							end := strings.Index(defs.String()[start:], "/>") + start + 2
							primitive = defs.String()[start:end]
						}
						fmt.Fprintf(&tiles, `<g transform="translate(%g %g)" stroke="none">%s</g>`, col*69.28, row*40, primitive)
					}
				}
				refHead := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%g" height="%g" viewBox="%g %g %g %g">`, w, h, x, y, w, h)
				reference := refHead + ground + tiles.String() + `</svg>`
				grid, ok := svgdoc.CanvasGrid(mode, "#708090", 69.28, 40, x, y, w, h)
				if !ok {
					t.Fatal("grid rejected")
				}
				got := spatialRaster(t, head+ground+grid+`</svg>`, scale)
				want := spatialRaster(t, reference, scale)
				// Tile clipping and continuous strokes rasterize slightly differently at
				// vertices. Bound total error, not exact antialiased pixel equality.
				sum := 0
				for py := 0; py < got.Bounds().Dy(); py++ {
					for px := 0; px < got.Bounds().Dx(); px++ {
						sum += spatialPixelDelta(got, want, px, py)
					}
				}
				mean := float64(sum) / float64(got.Bounds().Dx()*got.Bounds().Dy())
				if mean > 2 {
					t.Fatalf("grid appearance drift: mean channel error %.3f/255", mean)
				}
				if col, fraction := verticalSeam(got); fraction > .3 {
					t.Fatalf("vertical stripe at column %d covers %.1f%%", col, 100*fraction)
				}
			})
		}
	}
}

func verticalSeam(im image.Image) (int, float64) {
	worstCol, worst := 0, 0.
	for x := 2; x < im.Bounds().Dx()-2; x++ {
		ink := 0
		for y := 2; y < im.Bounds().Dy()-2; y++ {
			r, g, b, _ := im.At(x, y).RGBA()
			if min(r, g, b) < 240*257 {
				ink++
			}
		}
		fraction := float64(ink) / float64(im.Bounds().Dy()-4)
		if fraction > worst {
			worstCol, worst = x, fraction
		}
	}
	return worstCol, worst
}

func TestVerticalSeamDetectorRejectsTileBorders(t *testing.T) {
	// Model the reported preview artifact independently of our SVG serializer.
	broken := spatialRaster(t, `<svg xmlns="http://www.w3.org/2000/svg" width="320" height="200"><rect width="320" height="200" fill="white"/><path d="M 70,0 V 200 M 140,0 V 200" stroke="#999" stroke-width="2"/></svg>`, 1)
	if _, fraction := verticalSeam(broken); fraction < .95 {
		t.Fatal("vertical seam detector missed full-height tile borders")
	}
}

func TestBackgroundPaintStrokeIsolation(t *testing.T) {
	for _, mode := range []model.BackgroundMode{model.BgGrid, model.BgDots, model.BgHatch} {
		t.Run(string(mode), func(t *testing.T) {
			var defs strings.Builder
			fill := render.EmitBackgroundDefs(&defs, &model.RenderOpts{Background: mode, BgColor: "white", BgGridColor: "#708090", BgGridStep: 40})
			body := `<defs>` + defs.String() + `</defs><rect width="320" height="200" fill="` + fill + `" stroke="none"/></svg>`
			head := `<svg xmlns="http://www.w3.org/2000/svg" width="320" height="200"`
			want := spatialRaster(t, head+`>`+body, 1)
			got := spatialRaster(t, head+` stroke="black" stroke-width="8">`+body, 1)
			for y := 0; y < 200; y++ {
				for x := 0; x < 320; x++ {
					if spatialPixelDelta(got, want, x, y) != 0 {
						t.Fatal("paint server inherited an unexpected host stroke")
					}
				}
			}
		})
	}
}

// Inline SVG IDs share a document namespace, even across nested <svg> roots.
// Different grid viewports must not accidentally resolve each other's clips.
func TestCanvasGridInlineIsolation(t *testing.T) {
	left, _ := svgdoc.CanvasGrid("grid", "#708090", 34.64, 20, 0, 0, 60, 100)
	right, _ := svgdoc.CanvasGrid("grid", "#708090", 34.64, 20, 0, 0, 140, 100)
	head := `<svg xmlns="http://www.w3.org/2000/svg" width="200" height="100"><rect width="200" height="100" fill="white"/>`
	combined := spatialRaster(t, head+`<svg width="60" height="100">`+left+`</svg><svg x="60" width="140" height="100">`+right+`</svg></svg>`, 1)
	isolated := spatialRaster(t, `<svg xmlns="http://www.w3.org/2000/svg" width="140" height="100"><rect width="140" height="100" fill="white"/>`+right+`</svg>`, 1)
	for y := 0; y < 100; y++ {
		for x := 0; x < 140; x++ {
			a, b, c, d := combined.At(x+60, y).RGBA()
			e, f, g, h := isolated.At(x, y).RGBA()
			if a != e || b != f || c != g || d != h {
				t.Fatalf("neighboring SVG changed grid pixel at %d,%d", x, y)
			}
		}
	}
}
