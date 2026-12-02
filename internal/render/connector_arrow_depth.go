package render

import (
	"fmt"
	"strings"

	"github.com/MarkovWangRR/iso-topology/internal/routing"
	"github.com/MarkovWangRR/iso-topology/internal/svgdoc"
)

// Use emitter-owned offsets rather than matching polygons by coordinates.
// Coincident arrows can have different world heights and clip decisions.
func clipSubmittedArrows(svg string, rc *RouteCollector, ids map[int]string) (string, string) {
	if len(ids) == 0 && len(rc.ArrowFragments) == 0 {
		return svg, ""
	}
	const tag = `<g data-layer="connector-overlay">`
	start := strings.Index(svg, tag)
	if start < 0 || strings.Count(svg, tag) != 1 {
		return svg, "missing or duplicate arrow layer"
	}
	start += len(tag)
	end := strings.Index(svg[start:], `</g>`)
	if end < 0 {
		return svg, "missing arrow layer boundary"
	}
	end += start
	byIndex := make(map[int]*routing.ConnectorDrawing)
	for i := range rc.Routes {
		byIndex[rc.Routes[i].Index] = rc.Routes[i].Drawing
	}
	seen := make(map[int]bool)
	previous := 0
	for _, f := range rc.ArrowFragments {
		d := byIndex[f.Index]
		if ids[f.Index] == "" || seen[f.Index] || d == nil || len(d.Arrow) != 3 || f.Offset < previous || f.Offset > end-start || len(f.Markup) > end-start-f.Offset ||
			svg[start+f.Offset:start+f.Offset+len(f.Markup)] != f.Markup || !strings.HasPrefix(f.Markup, "<polygon ") || !strings.HasSuffix(f.Markup, "/>") {
			return svg, "arrow identity missing or inconsistent"
		}
		p := d.Arrow
		want := fmt.Sprintf("%.2f,%.2f %.2f,%.2f %.2f,%.2f", p[0][0], p[0][1], p[1][0], p[1][1], p[2][0], p[2][1])
		if svgdoc.ExtractAttr(f.Markup, "points") != want {
			return svg, "arrow polygon differs from observation"
		}
		seen[f.Index] = true
		previous = f.Offset + len(f.Markup)
	}
	if len(seen) != len(ids) {
		return svg, "incomplete arrow identities"
	}
	for i := len(rc.ArrowFragments) - 1; i >= 0; i-- {
		f := rc.ArrowFragments[i]
		at := start + f.Offset + len(f.Markup) - 2
		svg = svg[:at] + fmt.Sprintf(` clip-path="url(#%s)"`, ids[f.Index]) + svg[at:]
	}
	return svg, ""
}
