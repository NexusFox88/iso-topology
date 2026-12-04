package iso25d

import (
	"fmt"
	"math"
	"strings"

	"github.com/NexusFox88/iso-topology/textmetrics"
)

type structuredCell struct {
	X, Y, W, H float64
	Color      string
	Items      []contentPlacement // relative to the cell, centered text
}
type structuredTop struct {
	Header []contentPlacement
	Cells  []structuredCell
}

// A table has one measured title band and equal column tracks. Empty/ragged
// cells retain their track; neither drawing nor observation drops coordinates.
func layoutStructuredCells(o IsoBoxOpts) structuredTop {
	var out structuredTop
	cols := 0
	for _, row := range o.Cells {
		if len(row) > cols {
			cols = len(row)
		}
	}
	if cols == 0 {
		return out
	}
	pad := math.Max(6, .07*math.Min(o.Width, o.Depth))
	headerD := 0.0
	if strings.TrimSpace(o.Label) != "" || len(o.LabelLines) > 0 || o.Icon != "" {
		headerD = math.Max(2*pad+o.FontSize*1.8, o.Depth*.25)
		out.Header = layoutTopContentFont(o.Width, headerD, o.Label, o.LabelLines, o.Icon, o.IconScale, o.IconAnchor, o.IconOffX, o.IconOffY, o.FontSize, textmetrics.ResolveBuiltin(o.FontFamily, o.FontWeight))
	}
	cw := math.Max(1, (o.Width-2*pad)/float64(cols))
	ch := math.Max(1, (o.Depth-pad-headerD)/float64(len(o.Cells)))
	font := textmetrics.ResolveBuiltin(o.FontFamily, "400")
	for r, row := range o.Cells {
		for c := 0; c < cols; c++ {
			cell := structuredCell{X: pad + float64(c)*cw, Y: headerD + float64(r)*ch, W: cw, H: ch}
			if r < len(o.CellColors) && c < len(o.CellColors[r]) {
				cell.Color = o.CellColors[r][c]
			}
			if c < len(row) {
				cell.Items = layoutTopContentFont(cw, ch, row[c], nil, "", 0, "", 0, 0, o.FontSize, font)
			}
			out.Cells = append(out.Cells, cell)
		}
	}
	return out
}

func hasStructuredCells(o IsoBoxOpts) bool {
	for _, row := range o.Cells {
		if len(row) > 0 {
			return true
		}
	}
	return false
}

func writeBoxTopContent(sb *strings.Builder, o IsoBoxOpts, ox, oy float64, clip string, fonts fontResources) {
	if o.ContentLayout == "panel" && (len(o.Rows) > 0 || hasStructuredCells(o)) {
		writeContentPanel(sb, o, ox, oy, clip, fonts)
		return
	}
	if !hasStructuredCells(o) {
		writeTopLabelAndIconV12(sb, ox, oy, o.Width, o.Depth, o.Label, o.LabelLines, o.Icon, o.IconScale, o.IconAnchor, o.IconOffX, o.IconOffY, o.FontFamily, o.FontSize, o.FontWeight, o.FontColor, fonts)
		return
	}
	if fonts == nil {
		fonts = make(fontResources)
	}
	layout := layoutStructuredCells(o)
	fmt.Fprintf(sb, `<defs><clipPath id="content-table-clip" clipPathUnits="userSpaceOnUse"><path d="%s"/></clipPath></defs><g clip-path="url(#content-table-clip)" pointer-events="none"><g data-face="top-content" transform="%s">`, clip, topContentTransform(ox, oy))
	writeStructuredTopItems(sb, o, layout.Header, fonts)
	for i, cell := range layout.Cells {
		color := cell.Color
		if color == "" {
			color = "none"
		}
		fmt.Fprintf(sb, `<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="%s" stroke="%s" stroke-opacity="0.22" stroke-width="0.7"/>`, cell.X, cell.Y, cell.W, cell.H, escapeAttr(color), escapeAttr(o.FontColor))
		fmt.Fprintf(sb, `<defs><clipPath id="content-cell-%d"><rect width="%.2f" height="%.2f"/></clipPath></defs><g transform="matrix(1 0 0 1 %.2f %.2f)" clip-path="url(#content-cell-%d)">`, i, cell.W, cell.H, cell.X, cell.Y, i)
		cellOpts := o
		cellOpts.FontWeight = "400"
		writeStructuredTopItems(sb, cellOpts, cell.Items, fonts)
		sb.WriteString(`</g>`)
	}
	sb.WriteString(`</g></g>`)
}

func writeStructuredTopItems(sb *strings.Builder, o IsoBoxOpts, items []contentPlacement, fonts fontResources) {
	for _, p := range items {
		if p.Icon {
			fmt.Fprintf(sb, `<image href="%s" xlink:href="%s" x="%.2f" y="%.2f" width="%.2f" height="%.2f" preserveAspectRatio="xMidYMid meet"/>`, escapeAttr(o.Icon), escapeAttr(o.Icon), p.X, p.Y, p.W, p.H)
			continue
		}
		family, weight := o.FontFamily, o.FontWeight
		if p.Font != nil {
			sb.WriteString(fonts.css(p.Font))
			family = "Source Sans Pro"
			weight = p.Font.Weight()
		}
		fmt.Fprintf(sb, `<text x="%.2f" y="%.2f" dy=".35em" font-family="%s" font-size="%.2f" font-weight="%s" fill="%s" text-anchor="middle" xml:space="preserve" style="white-space:pre;font-kerning:normal;font-variant-ligatures:normal">%s</text>`, p.X, p.Y, escapeAttr(family), p.FontSize, escapeAttr(weight), escapeAttr(o.FontColor), escapeXML(p.Text))
	}
}
