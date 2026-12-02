package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/svgdoc"
)

// EmitBackgroundDefs is the exported version of emitBackgroundDefs.
// Callers outside this package (e.g. the `topodsl wrap` subcommand)
// use it to splice a TopoDSL-style canvas background into externally
// produced SVGs (NodeDSL composites, hand-authored diagrams, etc.).
//
// It writes <defs> entries for the chosen mode and returns the fill
// reference (an SVG paint expression — colour or "url(#...)") to use
// on the underlying full-viewBox rect.
func EmitBackgroundDefs(defs *strings.Builder, opts *model.RenderOpts) (fillRef string) {
	return emitBackgroundDefs(defs, opts)
}

// emitBackgroundDefs writes <defs> entries for the chosen mode and returns
// the fill reference (an SVG paint expression — colour or "url(#...)") to
// use on the underlying full-viewBox rect.
//
// The grid / dots / hatch patterns are sized in world units so they line
// up with the iso projection's natural rhombus tiling.
func emitBackgroundDefs(defs *strings.Builder, opts *model.RenderOpts) (fillRef string) {
	switch opts.Background {

	case model.BgTransparent, "":
		return ""

	case model.BgSolid:
		return opts.BgColor

	case model.BgGrid:
		// True 2.5D iso ground grid. A flat square grid on z=0 projected
		// to screen becomes a diamond lattice where each diamond has
		// width 2·S·cos30 (≈1.732·S) and height 2·S·sin30 (=S), so the
		// lines run at ±30° from horizontal (= ±tan30° slope ≈ ±0.577).
		// The tile holds one diamond outline; adjacent tiles meet
		// vertex-to-vertex for a continuous iso ground plane.
		step := opts.BgGridStep
		if step <= 0 {
			step = 36
		}
		tileW := step * 2 * geometry.Cos30
		tileH := step * 2 * geometry.Sin30 // = step
		fmt.Fprintf(defs,
			`<pattern id="bg-grid" patternUnits="userSpaceOnUse" stroke="none" width="%.2f" height="%.2f">`+
				`<rect width="%.2f" height="%.2f" fill="%s" stroke="none"/>`+
				`<path d="M %.2f,0 L %.2f,%.2f L %.2f,%.2f L 0,%.2f Z" fill="none" stroke="%s" stroke-width="1"/>`+
				`</pattern>`,
			tileW, tileH,
			tileW, tileH, svgdoc.EscAttr(opts.BgColor),
			tileW/2, tileW, tileH/2, tileW/2, tileH, tileH/2,
			svgdoc.EscAttr(opts.BgGridColor),
		)
		return "url(#bg-grid)"

	case model.BgDots:
		// Dots at every iso grid vertex (the 4 diamond corners of each tile).
		step := opts.BgGridStep
		if step <= 0 {
			step = 32
		}
		tileW := step * 2 * geometry.Cos30
		tileH := step * 2 * geometry.Sin30
		r := 1.6
		fmt.Fprintf(defs,
			`<pattern id="bg-dots" patternUnits="userSpaceOnUse" stroke="none" width="%.2f" height="%.2f">`+
				`<rect width="%.2f" height="%.2f" fill="%s" stroke="none"/>`+
				`<circle cx="%.2f" cy="0" r="%.2f" fill="%s"/>`+
				`<circle cx="%.2f" cy="%.2f" r="%.2f" fill="%s"/>`+
				`<circle cx="%.2f" cy="%.2f" r="%.2f" fill="%s"/>`+
				`<circle cx="0" cy="%.2f" r="%.2f" fill="%s"/>`+
				`</pattern>`,
			tileW, tileH,
			tileW, tileH, svgdoc.EscAttr(opts.BgColor),
			tileW/2, r, svgdoc.EscAttr(opts.BgGridColor),
			tileW, tileH/2, r, svgdoc.EscAttr(opts.BgGridColor),
			tileW/2, tileH, r, svgdoc.EscAttr(opts.BgGridColor),
			tileH/2, r, svgdoc.EscAttr(opts.BgGridColor),
		)
		return "url(#bg-dots)"

	case model.BgHatch:
		// Single iso-axis stripes at +30° from horizontal. Lines drawn
		// directly with slope tan30° — no patternTransform needed.
		step := opts.BgGridStep
		if step <= 0 {
			step = 16
		}
		// Tile carries one line at +30° going corner-to-corner. The
		// adjacent tile continues the line seamlessly.
		tileW := step * 2 * geometry.Cos30
		tileH := step * 2 * geometry.Sin30
		fmt.Fprintf(defs,
			`<pattern id="bg-hatch" patternUnits="userSpaceOnUse" stroke="none" width="%.2f" height="%.2f">`+
				`<rect width="%.2f" height="%.2f" fill="%s" stroke="none"/>`+
				`<line x1="0" y1="0" x2="%.2f" y2="%.2f" stroke="%s" stroke-width="1"/>`+
				`</pattern>`,
			tileW, tileH,
			tileW, tileH, svgdoc.EscAttr(opts.BgColor),
			tileW, tileH, svgdoc.EscAttr(opts.BgGridColor),
		)
		return "url(#bg-hatch)"
	}
	return ""
}

func escXML(s string) string {
	return svgdoc.EscapeXML(s)
}

func injectCanvasBackground(svg string, c *model.Canvas) string {
	if c == nil {
		return svg
	}
	bg := strings.TrimSpace(c.Background)
	grid := strings.ToLower(strings.TrimSpace(c.Grid))
	if bg == "" && grid == "" {
		return svg
	}
	start := strings.Index(svg, "<svg")
	if start < 0 {
		return svg
	}
	tagEnd := strings.Index(svg[start:], ">")
	if tagEnd < 0 {
		return svg
	}
	openTag := svg[start : start+tagEnd+1]
	vb := svgdoc.ExtractAttr(openTag, "viewBox")
	if vb == "" {
		return svg
	}
	var x, y, w, h float64
	if _, err := fmt.Sscanf(vb, "%f %f %f %f", &x, &y, &w, &h); err != nil {
		return svg
	}

	var defs strings.Builder
	var overlay string
	fillRef := bg
	if grid != "" && grid != "none" {
		gridColor := c.GridColor
		if gridColor == "" {
			gridColor = "#E2E6EE"
		}
		opts := &model.RenderOpts{
			BgColor:     bg,
			BgGridColor: gridColor,
			BgGridStep:  c.GridStep,
		}
		switch grid {
		case "iso", "grid":
			opts.Background = model.BgGrid
		case "dots":
			opts.Background = model.BgDots
		case "hatch":
			opts.Background = model.BgHatch
		case "solid":
			opts.Background = model.BgSolid
		default:
			opts.Background = model.BgGrid
		}
		// Ordinary canvases use one ground fill and continuous vectors rather
		// than opaque pattern tiles. Fractional tile boundaries can acquire
		// visible seams in SVG previewers even when browsers render them cleanly.
		var expanded bool
		overlay, expanded = canvasGrid(opts, x, y, w, h)
		if expanded {
			fillRef = bg
			if fillRef == "" {
				fillRef = "black" // historical empty pattern-rect fill
			}
		} else {
			fillRef = emitBackgroundDefs(&defs, opts)
		}
	}
	if fillRef == "" {
		return svg
	}

	var sb strings.Builder
	if defs.Len() > 0 {
		fmt.Fprintf(&sb, `<defs>%s</defs>`, defs.String())
	}
	fmt.Fprintf(&sb,
		`<rect data-layer="canvas-bg" x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="%s" stroke="none"/>`,
		x, y, w, h, svgdoc.EscAttr(fillRef),
	)
	sb.WriteString(overlay)
	insertAt := start + tagEnd + 1
	return svg[:insertAt] + sb.String() + svg[insertAt:]
}

// canvasGrid expands the ground pattern after the final viewBox is known.
// Keep coordinates anchored to world zero, including negative viewBox origins.
// A bounded fallback retains the constant-size pattern API for unusually dense
// inputs; expanding millions of dots would otherwise exhaust editor memory.
func canvasGrid(opts *model.RenderOpts, x, y, w, h float64) (string, bool) {
	step := opts.BgGridStep
	if step <= 0 {
		switch opts.Background {
		case model.BgGrid:
			step = 36
		case model.BgDots:
			step = 32
		case model.BgHatch:
			step = 16
		default:
			return "", false
		}
	}
	if opts.Background != model.BgGrid && opts.Background != model.BgDots && opts.Background != model.BgHatch {
		return "", false
	}
	// Match the existing paint-server's serialized tile pitch.
	tw := math.Round(step*2*geometry.Cos30*100) / 100
	th := math.Round(step*2*geometry.Sin30*100) / 100
	return svgdoc.CanvasGrid(string(opts.Background), opts.BgGridColor, tw, th, x, y, w, h)
}
