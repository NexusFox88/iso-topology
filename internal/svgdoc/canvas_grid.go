package svgdoc

import (
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"
)

// CanvasGrid emits viewport-sized vectors, keeping the lattice anchored at
// world zero. Tile pitch is supplied by render so this SVG utility does not
// own projection constants or model defaults. Metadata lets viewport helpers
// regenerate the lattice when public callers subsequently pad/crop an SVG.
func CanvasGrid(mode, color string, tw, th, x, y, w, h float64) (string, bool) {
	if mode != "grid" && mode != "dots" && mode != "hatch" {
		return "", false
	}
	if tw <= 0 || th <= 0 || math.IsNaN(tw+th+x+y+w+h) || math.IsInf(tw+th+x+y+w+h, 0) || w <= 0 || h <= 0 || math.Abs(x/tw) > 1e12 || math.Abs(y/th) > 1e12 {
		return "", false
	}
	count := 2 * (w/tw + h/th + 4)
	if mode == "dots" {
		count = ((w+3.2)/tw + 3) * (2*(h+3.2)/th + 3)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, `<g data-layer="canvas-grid" data-grid-mode="%s" data-grid-color="%s" data-grid-width="%g" data-grid-height="%g" clip-path="url(#canvas-grid-clip)" stroke="none"><defs><clipPath id="canvas-grid-clip"><rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="black" stroke="none"/></clipPath></defs>`, mode, EscAttr(color), tw, th, x, y, w, h)
	color = EscAttr(color)
	if count > 100000 {
		// For pathological density, retain constant-size output. Only ink is
		// tiled: the ground remains a single rectangle, never opaque tiles.
		fmt.Fprintf(&sb, `<defs><pattern id="canvas-grid-ink" patternUnits="userSpaceOnUse" width="%g" height="%g" stroke="none">`, tw, th)
		switch mode {
		case "dots":
			for _, p := range [][2]float64{{tw / 2, 0}, {tw, th / 2}, {tw / 2, th}, {0, th / 2}} {
				fmt.Fprintf(&sb, `<circle cx="%g" cy="%g" r="1.6" fill="%s"/>`, p[0], p[1], color)
			}
		case "hatch":
			fmt.Fprintf(&sb, `<path d="M 0,0 L %g,%g" fill="none" stroke="%s" stroke-width="1"/>`, tw, th, color)
		default:
			fmt.Fprintf(&sb, `<path d="M %g,0 L %g,%g L %g,%g L 0,%g Z" fill="none" stroke="%s" stroke-width="1"/>`, tw/2, tw, th/2, tw/2, th, th/2, color)
		}
		fmt.Fprintf(&sb, `</pattern></defs><rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="url(#canvas-grid-ink)" stroke="none"/></g>`, x, y, w, h)
		return sb.String(), true
	}
	if mode == "dots" {
		for row := math.Floor((y - 1.6) / (th / 2)); row <= math.Ceil((y+h+1.6)/(th/2)); row++ {
			offset := tw / 2
			if math.Mod(math.Abs(row), 2) == 1 {
				offset = 0
			}
			for col := math.Floor((x - offset - 1.6) / tw); col <= math.Ceil((x+w-offset+1.6)/tw); col++ {
				fmt.Fprintf(&sb, `<circle cx="%.4f" cy="%.4f" r="1.6" fill="%s"/>`, col*tw+offset, row*th/2, color)
			}
		}
	} else {
		var path strings.Builder
		phase := th / 2
		slopes := []float64{th / tw, -th / tw}
		if mode == "hatch" {
			phase = 0
			slopes = slopes[:1]
		}
		for _, slope := range slopes {
			lo := math.Min(y-slope*x, y-slope*(x+w))
			hi := math.Max(y+h-slope*x, y+h-slope*(x+w))
			for k := math.Floor((lo - phase) / th); k <= math.Ceil((hi-phase)/th); k++ {
				b := phase + k*th
				fmt.Fprintf(&path, `M %.4f,%.4f L %.4f,%.4f `, x, slope*x+b, x+w, slope*(x+w)+b)
			}
		}
		fmt.Fprintf(&sb, `<path d="%s" fill="none" stroke="%s" stroke-width="1" stroke-linecap="butt"/>`, path.String(), color)
	}
	sb.WriteString(`</g>`)
	return sb.String(), true
}

// resizeCanvasGrid updates only our generated, flat grid group. Authored SVG
// and legacy pattern backgrounds have no marker and remain unchanged.
func resizeCanvasGrid(body string, x, y, w, h float64) string {
	start := strings.Index(body, `<g data-layer="canvas-grid"`)
	if start < 0 {
		return body
	}
	close := tagCloseIndex(body, start)
	if close < 0 {
		return body
	}
	end := strings.Index(body[close+1:], `</g>`)
	if end < 0 {
		return body
	}
	tag := body[start : close+1]
	tw, e1 := strconv.ParseFloat(ExtractAttr(tag, "data-grid-width"), 64)
	th, e2 := strconv.ParseFloat(ExtractAttr(tag, "data-grid-height"), 64)
	if e1 != nil || e2 != nil {
		return body
	}
	grid, ok := CanvasGrid(ExtractAttr(tag, "data-grid-mode"), html.UnescapeString(ExtractAttr(tag, "data-grid-color")), tw, th, x, y, w, h)
	if !ok {
		return body
	}
	return body[:start] + grid + body[close+1+end+len(`</g>`):]
}
