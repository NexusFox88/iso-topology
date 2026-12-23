package render

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/svgdoc"
)

type scopeBody struct{ x, y, z, w, d float64 }

// Use separate outlines for disconnected members. A single bounding rectangle
// would imply membership for unrelated services between the two networks.
func drawScopes(svg string, scopes []model.Scope, bodies map[string]scopeBody, tx, ty float64, iso bool) string {
	root, err := svgdoc.FindRootSVG(svg)
	if err != nil {
		return svg
	}
	x, y, w, h, err := svgdoc.ParseViewBox(svgdoc.ExtractAttr(root.Tag(), "viewBox"))
	if err != nil {
		return svg
	}
	var ink strings.Builder
	n := 0
	point := func(a, b, z float64) string {
		if iso {
			a, b = geometry.ProjectIso(a, b, z)
		}
		return fmt.Sprintf("%.2f %.2f", a+tx, b+ty)
	}
	rings := map[string]int{}
	legend := map[[2]string]bool{}
	for _, s := range scopes {
		if s.Hidden {
			continue
		}
		color := s.Color
		if !s.ValidColor() {
			color = "#137C89"
		}
		var outline strings.Builder
		for _, id := range s.Members {
			b, ok := bodies[id]
			if !ok {
				continue
			}
			gap := 5. + float64(rings[id])*4
			rings[id]++
			if gap*2 >= min(b.w, b.d) {
				continue
			}
			l, r, t, bottom := b.x+gap, b.x+b.w-gap, b.y+gap, b.y+b.d-gap
			fmt.Fprintf(&outline, `<path data-scope-member="%s" fill="none" stroke="%s" stroke-dasharray="8 5" stroke-width="3" d="M%s L%s L%s L%s Z"/>`, svgdoc.EscAttr(id), color, point(l, t, b.z), point(r, t, b.z), point(r, bottom, b.z), point(l, bottom, b.z))
		}
		if outline.Len() == 0 {
			continue
		}
		// Repeated template instances keep separate membership outlines,
		// but their identical swatches describe the same visual encoding.
		key := [2]string{color, s.Label}
		if legend[key] {
			fmt.Fprintf(&ink, `<g data-scope="%s" pointer-events="none">%s</g>`, svgdoc.EscAttr(s.ID), outline.String())
			continue
		}
		legend[key] = true
		n++
		yy := y - 32*float64(n)
		fmt.Fprintf(&ink, `<g data-scope="%s" pointer-events="none">%s<rect x="%.2f" y="%.2f" width="28" height="20" fill="%s"/><text x="%.2f" y="%.2f" font-size="22" font-family="sans-serif" fill="%s">%s</text></g>`, svgdoc.EscAttr(s.ID), outline.String(), x+6, yy+2, color, x+46, yy+20, color, svgdoc.EscapeXML(s.Label))
		w = max(w, 60+float64(utf8.RuneCountInString(s.Label))*24)
	}
	if n == 0 {
		return svg
	}
	end := strings.LastIndex(svg, "</svg>")
	if end < 0 {
		return svg
	}
	return svgdoc.GrowViewBoxAround(svg[:end]+ink.String()+svg[end:], svgdoc.MinSvgRect{MinX: x, MinY: y - 32*float64(n) - 4, MaxX: x + w, MaxY: y + h})
}
