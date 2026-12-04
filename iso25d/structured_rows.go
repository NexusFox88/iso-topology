package iso25d

import (
	"fmt"
	"math"
	"strings"

	"github.com/NexusFox88/iso-topology/textmetrics"
)

// Structured rows share one layout between SVG, scene content observations and
// content fitting. Local x runs along the right face, local y runs downward.
type structuredRows struct {
	Items  []contentPlacement
	Bands  []rowBand
	Height float64
}
type rowBand struct {
	Y, H  float64
	Color string
}

func layoutStructuredRows(o IsoBoxOpts) structuredRows {
	var out structuredRows
	if len(o.Rows) == 0 {
		return out
	}
	fs := o.FontSize * .85
	if fs <= 0 {
		fs = 14
	}
	font := textmetrics.ResolveBuiltin(o.FontFamily, "400")
	width := func(s string, size float64) float64 {
		if font != nil {
			m := font.Measure(s)
			if m.Known {
				return m.CenteredWidth() * size
			}
		}
		return lineWidth(s, size)
	}
	pad := math.Max(8, .07*math.Min(o.Depth, o.Height))
	y := pad
	for i, row := range o.Rows {
		start := y
		lines := wrapAll(strings.Split(row, "\n"), fs, math.Max(1, o.Depth-2*pad), width)
		for _, line := range lines {
			top, bottom := -.8, .2
			if font != nil {
				m := font.Measure(line)
				if m.Known && m.HasInk {
					top, bottom = m.Top, m.Bottom
				}
			}
			out.Items = append(out.Items, contentPlacement{Text: line, X: pad, Y: y - (.35+top)*fs, FontSize: fs, Font: font})
			y += math.Max(1.2*fs, (bottom-top)*fs+.12*fs)
		}
		color := ""
		if i < len(o.RowColors) {
			color = o.RowColors[i]
		}
		out.Bands = append(out.Bands, rowBand{Y: start - 3, H: y - start + 6, Color: color})
		y += 8
	}
	out.Height = y - 8 + pad
	return out
}

func writeStructuredRows(sb *strings.Builder, o IsoBoxOpts, ox, oy float64, clipPath string, fonts fontResources) {
	if o.ContentLayout == "panel" {
		return
	}
	rows := layoutStructuredRows(o)
	if len(rows.Items) == 0 {
		return
	}
	if fonts == nil {
		fonts = make(fontResources)
	}
	frame := boxDetailFrame("right", o.Width, o.Depth, ox, oy)
	fmt.Fprintf(sb, `<defs><clipPath id="content-rows-clip" clipPathUnits="userSpaceOnUse"><path d="%s"/></clipPath></defs><g data-face="right-content" clip-path="url(#content-rows-clip)" pointer-events="none"><g transform="matrix(%.6f %.6f %.6f %.6f %.2f %.2f)">`, clipPath, frame[0], frame[1], frame[2], frame[3], frame[4], frame[5])
	for i, b := range rows.Bands {
		if b.Color != "" {
			fmt.Fprintf(sb, `<rect x="0" y="%.2f" width="%.2f" height="%.2f" fill="%s"/>`, b.Y, o.Depth, b.H, escapeAttr(b.Color))
		}
		if i > 0 {
			fmt.Fprintf(sb, `<path d="M 8 %.2f H %.2f" fill="none" stroke="%s" stroke-opacity="0.22" stroke-width="0.7"/>`, b.Y-1, math.Max(8, o.Depth-8), escapeAttr(o.FontColor))
		}
	}
	for _, p := range rows.Items {
		family := o.FontFamily
		if p.Font != nil {
			sb.WriteString(fonts.css(p.Font))
			family = "Source Sans Pro"
		}
		fmt.Fprintf(sb, `<text x="%.2f" y="%.2f" dy=".35em" font-family="%s" font-size="%.2f" font-weight="400" fill="%s" xml:space="preserve" style="white-space:pre;font-kerning:normal;font-variant-ligatures:normal">%s</text>`, p.X, p.Y, escapeAttr(family), p.FontSize, escapeAttr(o.FontColor), escapeXML(p.Text))
	}
	sb.WriteString(`</g></g>`)
}

func supportsStructuredRows(shape string) bool {
	switch shape {
	case "rectangle", "square", "group", "boundary", "callout", "class", "code", "document", "hierarchy", "image", "package", "page", "step", "sql-table", "sql_table", "sequence-diagram", "sequence_diagram", "":
		return true
	}
	return false
}

// StructuredContentSize returns the minimum depth/height for a box's body
// rows at their requested font size. Width remains the family's top-face width.
// It uses the renderer's wrapping; callers decide whether geometry is authored.
func StructuredContentSize(o ConvertOpts) (depth, height float64) {
	base := DefaultIsoBox()
	applyBox(o, &base)
	best := math.Inf(1)
	depth, height = base.Depth, base.Height
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		b := base
		b.Depth = math.Ceil(base.Depth * scale)
		for i := 0; i < 16; i++ {
			need := math.Ceil(layoutStructuredRows(b).Height + 1)
			if need <= b.Height {
				break
			}
			b.Height = need
		}
		rows := layoutStructuredRows(b)
		extraLines := math.Max(0, float64(len(rows.Items)-len(b.Rows)))
		// Favor compact, readable body panels over narrow towers of wrapped
		// words. The rule is shared by every node; no fixture-specific sizes.
		score := b.Depth * b.Height * (1 + .2*extraLines + .15*math.Abs(math.Log(b.Depth/b.Height/1.8)))
		if score < best {
			best = score
			depth, height = b.Depth, b.Height
		}
	}
	return
}
