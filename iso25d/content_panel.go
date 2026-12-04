package iso25d

import (
	"fmt"
	"math"
	"strings"

	"github.com/NexusFox88/iso-topology/textmetrics"
)

// contentPanel is the single measured layout used by drawing, fitting and
// projected-content observations. All text keeps its requested size. A panel
// uses the top plane; the solid's shallow side band remains a depth cue.
type contentPanel struct {
	Items      []contentPlacement
	Cells      []structuredCell
	Bands      []rowBand
	Height     float64
	ExtraLines int
}

func panelTextWidth(font *textmetrics.BuiltinFont, s string, size float64) float64 {
	if font != nil {
		if m := font.Measure(s); m.Known {
			return m.CenteredWidth() * size
		}
	}
	return lineWidth(s, size)
}

func layoutContentPanel(o IsoBoxOpts) contentPanel {
	var out contentPanel
	fs := o.FontSize
	if fs <= 0 {
		fs = 16
	}
	pad := math.Max(math.Max(12, fs*.7), .07*math.Min(o.Width, o.Depth)) + 1
	width := math.Max(1, o.Width-2*pad)
	y := pad
	textBlock := func(text string, x, y, width, size float64, weight string) ([]contentPlacement, float64, int) {
		font := textmetrics.ResolveBuiltin(o.FontFamily, weight)
		authored := strings.Split(text, "\n")
		lines := wrapAll(authored, size, math.Max(1, width), func(s string, z float64) float64 { return panelTextWidth(font, s, z) })
		items := make([]contentPlacement, 0, len(lines))
		start := y
		for _, line := range lines {
			top, bottom := -.8, .2
			if font != nil {
				if m := font.Measure(line); m.Known && m.HasInk {
					top, bottom = m.Top, m.Bottom
				}
			}
			items = append(items, contentPlacement{Text: line, Weight: weight, X: x, Y: y - (.35+top)*size, FontSize: size, Font: font})
			y += math.Max(size*1.28, (bottom-top)*size+.15*size)
		}
		return items, y - start, len(lines) - len(authored)
	}
	title := o.Label
	if len(o.LabelLines) > 0 {
		title = strings.Join(o.LabelLines, "\n")
	}
	titleX, titleW := pad, width
	iconSize := 0.0
	if o.Icon != "" {
		iconSize = fs * 1.5
		if o.IconScale > 0 {
			iconSize *= o.IconScale
		}
		iconSize = math.Min(iconSize, width*.35)
		out.Items = append(out.Items, contentPlacement{Icon: true, X: pad, Y: y, W: iconSize, H: iconSize})
		titleX += iconSize + pad*.6
		titleW -= iconSize + pad*.6
	}
	headerHeight := iconSize
	if title != "" {
		items, h, extra := textBlock(title, titleX, y, titleW, fs, o.FontWeight)
		out.Items = append(out.Items, items...)
		headerHeight = math.Max(headerHeight, h)
		out.ExtraLines += extra
	}
	if headerHeight > 0 {
		y += headerHeight + pad*.7
	}
	for i, row := range o.Rows {
		items, h, extra := textBlock(row, pad, y, width, fs*.85, "400")
		out.Items = append(out.Items, items...)
		out.ExtraLines += extra
		color := ""
		if i < len(o.RowColors) {
			color = o.RowColors[i]
		}
		out.Bands = append(out.Bands, rowBand{Y: y - pad*.2, H: h + pad*.4, Color: color})
		y += h + pad*.55
	}
	// Content-proportional table tracks share a bounded width budget. Empty
	// columns remain tracks; ragged rows and authored line breaks are preserved.
	cols := 0
	for _, row := range o.Cells {
		cols = max(cols, len(row))
	}
	if cols > 0 {
		font := textmetrics.ResolveBuiltin(o.FontFamily, "400")
		tracks := make([]float64, cols)
		sum := 0.0
		for c := range tracks {
			tracks[c] = fs * 2
			for _, row := range o.Cells {
				if c < len(row) {
					for _, line := range strings.Split(row[c], "\n") {
						tracks[c] = math.Max(tracks[c], panelTextWidth(font, line, fs*.85)+pad)
					}
				}
			}
			// A single long sentence must not starve short identifier columns.
			tracks[c] = math.Min(tracks[c], fs*18)
			sum += tracks[c]
		}
		for c := range tracks {
			tracks[c] = width * tracks[c] / sum
		}
		for r, row := range o.Cells {
			x := pad
			rh := fs*1.28 + pad*.6
			cells := make([]structuredCell, cols)
			for c := range cells {
				cell := structuredCell{X: x, Y: y, W: tracks[c]}
				if c < len(row) {
					items, h, extra := textBlock(row[c], x+pad*.3, y+pad*.3, tracks[c]-pad*.6, fs*.85, "400")
					cell.Items = items
					rh = math.Max(rh, h+pad*.6)
					out.ExtraLines += extra
				}
				if r < len(o.CellColors) && c < len(o.CellColors[r]) {
					cell.Color = o.CellColors[r][c]
				}
				cells[c] = cell
				x += tracks[c]
			}
			for _, cell := range cells {
				cell.H = rh
				out.Cells = append(out.Cells, cell)
				out.Items = append(out.Items, cell.Items...)
			}
			y += rh
		}
	}
	if o.Icon != "" && (o.IconAnchor != "" || o.IconOffX != 0 || o.IconOffY != 0) {
		for _, item := range layoutTopContentLegacy(o.Width, o.Depth, "", nil, o.Icon, o.IconScale, o.IconAnchor, o.IconOffX, o.IconOffY, fs, nil) {
			if item.Icon {
				for i := range out.Items {
					if out.Items[i].Icon {
						out.Items[i] = item
						break
					}
				}
			}
		}
	}
	out.Height = y + pad
	return out
}

// ContentPanelSize searches bounded widths using actual line wrapping. A
// wider panel is worthwhile when it eliminates fragmented prose. Geometry
// inheritance owns this choice; authored dimensions are never grown here.
func ContentPanelSize(o ConvertOpts) (width, depth float64) {
	b := DefaultIsoBox()
	applyBox(o, &b)
	width, depth = b.Width, b.Depth
	best := math.Inf(1)
	for _, scale := range []float64{1, 1.25, 1.5, 2, 2.5, 3, 4, 5, 6} {
		trial := b
		trial.Width = math.Ceil(b.Width * scale)
		if trial.Width > math.Max(b.Width, 720) {
			continue
		}
		for i := 0; i < 12; i++ {
			need := math.Max(b.Depth, math.Ceil(layoutContentPanel(trial).Height+1))
			if need <= trial.Depth {
				break
			}
			trial.Depth = need
		}
		p := layoutContentPanel(trial)
		d := trial.Depth
		score := trial.Width * d * (1 + 1.1*float64(p.ExtraLines) + .12*math.Abs(math.Log(trial.Width/d/1.6)))
		if score < best {
			best = score
			width, depth = trial.Width, d
		}
	}
	return
}

func writeContentPanel(sb *strings.Builder, o IsoBoxOpts, ox, oy float64, clip string, fonts fontResources) {
	if fonts == nil {
		fonts = make(fontResources)
	}
	p := layoutContentPanel(o)
	fmt.Fprintf(sb, `<defs><clipPath id="content-panel-clip" clipPathUnits="userSpaceOnUse"><path d="%s"/></clipPath></defs><g data-face="top-panel" clip-path="url(#content-panel-clip)" pointer-events="none"><g transform="%s">`, clip, topContentTransform(ox, oy))
	pad := math.Max(math.Max(12, o.FontSize*.7), .07*math.Min(o.Width, o.Depth)) + 1
	for _, b := range p.Bands {
		if b.Color != "" {
			fmt.Fprintf(sb, `<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="%s"/>`, pad*.6, b.Y, math.Max(1, o.Width-pad*1.2), b.H, escapeAttr(b.Color))
		}
	}
	for _, c := range p.Cells {
		color := c.Color
		if color == "" {
			color = "none"
		}
		fmt.Fprintf(sb, `<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="%s" stroke="%s" stroke-opacity="0.18" stroke-width="0.7"/>`, c.X, c.Y, c.W, c.H, escapeAttr(color), escapeAttr(o.FontColor))
	}
	for _, item := range p.Items {
		if item.Icon {
			writeStructuredTopItems(sb, o, []contentPlacement{item}, fonts)
			continue
		}
		family, weight := o.FontFamily, item.Weight
		if weight == "" {
			weight = o.FontWeight
		}
		if item.Font != nil {
			sb.WriteString(fonts.css(item.Font))
			family = "Source Sans Pro"
			weight = item.Font.Weight()
		}
		fmt.Fprintf(sb, `<text x="%.2f" y="%.2f" dy=".35em" font-family="%s" font-size="%.2f" font-weight="%s" fill="%s" xml:space="preserve" style="white-space:pre;font-kerning:normal;font-variant-ligatures:normal">%s</text>`, item.X, item.Y, escapeAttr(family), item.FontSize, escapeAttr(weight), escapeAttr(o.FontColor), escapeXML(item.Text))
	}
	sb.WriteString(`</g></g>`)
}
