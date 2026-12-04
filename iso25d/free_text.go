package iso25d

import (
	"fmt"
	"math"
	"strings"

	"github.com/NexusFox88/iso-topology/textmetrics"
)

func measuredIsoText(o IsoBoxOpts) (textmetrics.FreeTextBlock, bool) {
	b := textmetrics.LayoutFreeText(o.Label, o.FontFamily, o.FontWeight, o.FontSize)
	return b, b.Font != nil || strings.Contains(strings.TrimSpace(o.Label), "\n")
}

func freeTextFrame(b textmetrics.FreeTextBlock, margin float64) (ox, oy, w, h float64) {
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range [][2]float64{{b.MinX, b.MinY}, {b.MaxX, b.MinY}, {b.MaxX, b.MaxY}, {b.MinX, b.MaxY}} {
		x, y := project(p[0], p[1], 0)
		minX, minY, maxX, maxY = math.Min(minX, x), math.Min(minY, y), math.Max(maxX, x), math.Max(maxY, y)
	}
	return margin - minX, margin - minY, maxX - minX + 2*margin, maxY - minY + 2*margin
}

func renderMeasuredIsoText(o IsoBoxOpts, b textmetrics.FreeTextBlock, fonts fontResources) string {
	ox, oy, w, h := freeTextFrame(b, o.Margin)
	var sb strings.Builder
	sb.WriteString(svgHeader(w, h))
	if b.Font != nil {
		sb.WriteString(fonts.css(b.Font))
	}
	fmt.Fprintf(&sb, `<g data-face="iso-text" transform="%s"><rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="transparent" pointer-events="all"/>`, topContentTransform(ox, oy), b.MinX, b.MinY, b.MaxX-b.MinX, b.MaxY-b.MinY)
	family := o.FontFamily
	weight := o.FontWeight
	if b.Font != nil {
		family = "Source Sans Pro"
		weight = b.Font.Weight()
	}
	for _, line := range b.Lines {
		fmt.Fprintf(&sb, `<text x="0" y="%.2f" font-family="%s" font-size="%.2f" font-weight="%s" fill="%s" xml:space="preserve" style="white-space:pre;font-kerning:normal;font-variant-ligatures:normal">%s</text>`, line.Baseline, escapeAttr(family), o.FontSize, escapeAttr(weight), escapeAttr(o.FontColor), escapeXML(line.Text))
	}
	sb.WriteString(`</g></svg>`)
	return sb.String()
}
