package render

import (
	"fmt"
	"strings"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	"github.com/MarkovWangRR/iso-topology/internal/routing"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
	"github.com/MarkovWangRR/iso-topology/internal/svgdoc"
)

func emitConnectorText(sb *strings.Builder, req routing.ConnectorTextRequest, placement routing.ConnectorTextPlacement, bg, ink string, fonts map[string]bool, bodyRefined ...bool) routing.ConnectorLabel {
	b := req.Block
	x, y, clear := placement.X, placement.Y, placement.Clear
	family, weight := routing.ConnectorFont(req.C)
	observed := ObserveScreenLabel(0, scene.PartInfo{}, b, x, y-b.Height/2, family, weight)
	status := "blocked"
	if clear {
		status = "clear-within-scope"
	}
	label := routing.ConnectorLabel{Text: req.C.Label, Rect: [4]float64{observed.Bounds.X, observed.Bounds.Y, observed.Bounds.Width, observed.Bounds.Height}, Anchor: [2]float64{geometry.SvgCoord(x), geometry.SvgCoord(y)},
		Typography: &routing.ConnectorTypography{FontFamily: family, FontWeight: weight, FontSize: b.Size, FontHash: b.Font.Hash(), Lines: observed.Lines, Placement: status, Scope: "body-aabb,other-route-stroke-envelope,arrow-aabb,pill-aabb"}}
	if len(bodyRefined) > 0 && bodyRefined[0] {
		label.Typography.Scope = "body-region,content-quad,other-route-stroke-envelope,arrow-aabb,pill-aabb"
	}
	if !fonts[b.Font.Hash()] {
		sb.WriteString(b.Font.CSS())
		fonts[b.Font.Hash()] = true
	}
	fmt.Fprintf(sb, `<g data-connector-label="%d" data-label-placement="%s"><rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="4" ry="4" fill="%s"/>`, req.Index, status, label.Rect[0], label.Rect[1], label.Rect[2], label.Rect[3], svgdoc.EscAttr(bg))
	for _, line := range observed.Lines {
		fmt.Fprintf(sb, `<text x="%.2f" y="%.2f" font-family="%s" font-size="%.2f" font-weight="%s" fill="%s" text-anchor="middle" xml:space="preserve" xml:lang="en" lang="en" style="white-space:pre;font-kerning:normal;font-variant-ligatures:normal">%s</text>`, line.X, line.Baseline, svgdoc.EscAttr(family), b.Size, svgdoc.EscAttr(weight), svgdoc.EscAttr(ink), svgdoc.EscapeXML(line.Text))
	}
	sb.WriteString(`</g>`)
	return label
}
