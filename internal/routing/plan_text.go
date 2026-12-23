package routing

import (
	"math"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/quality"
	"github.com/NexusFox88/iso-topology/internal/style"
	"github.com/NexusFox88/iso-topology/internal/typography"
	"github.com/NexusFox88/iso-topology/textmetrics"
	"github.com/rivo/uniseg"
)

// PlanLabel describes a submitted top-projection node title. PartIndex is the
// preorder footprint index (containers included, stacks collapsed). Budget and
// Ink use final SVG user coordinates. Status certifies only budget containment,
// not visibility against other scene objects. Unmeasured legacy titles have no
// invented ink geometry and report the font actually requested by their SVG.
type PlanLabel struct {
	PartID      string                     `json:"part_id,omitempty"`
	PartIndex   int                        `json:"part_index"`
	Text        string                     `json:"text"`
	FontFamily  string                     `json:"font_family"`
	FontWeight  string                     `json:"font_weight"`
	FontSize    float64                    `json:"font_size"`
	TextMetrics string                     `json:"text_metrics"`
	FontHash    string                     `json:"font_hash,omitempty"`
	Budget      typography.ScreenLabelRect `json:"budget"`
	Status      string                     `json:"status"`   // within-budget | overflow | unmeasured
	Overflow    [4]float64                 `json:"overflow"` // left, top, right, bottom ink excess
	Lines       []PlanLabelLine            `json:"lines,omitempty"`
	Placement   *PlanLabelPlacement        `json:"placement,omitempty"`
}

// SourceLine is the zero-based authored newline index. Concatenating fragments
// of each source line preserves every character, including whitespace.
type PlanLabelLine struct {
	typography.ScreenLabelLine
	SourceLine int `json:"source_line"`
}

type PlanTextLayout struct {
	Record PlanLabel
	Font   *textmetrics.BuiltinFont
	Left   bool
	Ink    []geometry.ScreenRect
}

func LayoutPlanLabels(rects []geometry.PlanRect, tx, ty float64) []PlanTextLayout {
	out := make([]PlanTextLayout, len(rects))
	bottoms := make([]float64, len(rects))
	for i, r := range rects {
		bottoms[i] = r.Y + r.D - 6
	}
	for _, r := range rects {
		if r.Parent >= 0 && r.Parent < len(rects) {
			// Reserve the child-free title band, including the child's outline
			// and a reading gap. Nested groups constrain their own title band.
			bottoms[r.Parent] = math.Min(bottoms[r.Parent], r.Y-style.PlanLineW(r)/2-6)
		}
	}
	for i, r := range rects {
		if r.Label == "" {
			continue
		}
		b := typography.ScreenLabelRect{X: geometry.SvgCoord(r.X + tx + 8), Y: geometry.SvgCoord(r.Y + ty + 6), Width: math.Max(0, r.W-16), Height: math.Max(0, r.D-12)}
		if _, reserve := style.PlanIcon(r); reserve > 0 {
			b.Y += reserve
			b.Height = math.Max(0, b.Height-reserve)
		}
		if r.Container {
			b.Height = math.Max(0, bottoms[i]-r.Y-6)
		}
		p := PlanLabel{PartID: r.Id, PartIndex: i, Text: r.Label, Budget: b,
			FontFamily: "Inter,system-ui,sans-serif", FontWeight: "400", FontSize: style.PlanFontLabel,
			TextMetrics: "unmeasured", Status: "unmeasured"}
		if r.Container {
			p.FontWeight, p.FontSize = "600", style.PlanFontTitle
		}
		out[i] = PlanTextLayout{Record: p, Left: r.Container}
		block := typography.LayoutScreenText(r.Label, r.Family, r.Weight, r.FontSize)
		if block.Font == nil {
			continue
		}
		wrapped, sources := WrapPlanText(r.Label, block.Font, block.Size, b.Width, r.Container)
		candidate := typography.LayoutScreenText(wrapped, r.Family, r.Weight, block.Size)
		// Width wrapping must not manufacture a vertical failure. Preserve
		// authored lines if the wrapped result cannot fit at the requested size.
		if candidate.Font != nil && candidate.Height-10 <= b.Height {
			block = candidate
		} else {
			sources = make([]int, len(block.Lines))
			for j := range sources {
				sources[j] = j
			}
		}
		p.FontFamily, p.FontWeight, p.FontSize = "Source Sans Pro", block.Font.Weight(), block.Size
		p.TextMetrics, p.FontHash, p.Status = "shaped-ink", block.Font.Hash(), "within-budget"
		cx, y := r.X+tx+r.W/2, r.Y+ty+r.D/2-block.Height/2
		if _, reserve := style.PlanIcon(r); reserve > 0 {
			y += reserve / 2
		}
		if r.Container {
			y = b.Y - 5
		}
		for j, line := range block.Lines {
			m := block.Font.Measure(line.Text)
			x := cx
			anchor := m.Advance / 2
			if r.Container {
				x, anchor = b.X-math.Min(0, m.Left)*block.Size, 0
			}
			x, baseline := geometry.SvgCoord(x), geometry.SvgCoord(y+line.Baseline)
			advance := m.Advance * block.Size
			l := PlanLabelLine{ScreenLabelLine: typography.ScreenLabelLine{Text: line.Text, X: x, Baseline: baseline, Advance: &advance}, SourceLine: sources[j]}
			if m.HasInk {
				ink := typography.ScreenLabelRect{X: x + (m.Left-anchor)*block.Size, Y: baseline + m.Top*block.Size, Width: (m.Right - m.Left) * block.Size, Height: (m.Bottom - m.Top) * block.Size}
				l.InkBounds = &ink
				excess := [4]float64{b.X - ink.X, b.Y - ink.Y, ink.X + ink.Width - b.X - b.Width, ink.Y + ink.Height - b.Y - b.Height}
				for side, v := range excess {
					// Baselines are snapped to hundredths of a user unit.
					if v > 0.00500001 {
						p.Overflow[side] = math.Max(p.Overflow[side], v)
					}
				}
			}
			p.Lines = append(p.Lines, l)
		}
		for _, v := range p.Overflow {
			if v > 0 {
				p.Status = "overflow"
			}
		}
		out[i] = PlanTextLayout{Record: p, Font: block.Font, Left: r.Container}
		out[i].Ink = out[i].InkRects()
	}
	return out
}

// WrapPlanText partitions contiguous grapheme sequences; it never trims spaces,
// splits combining marks, shrinks the font or discards a suffix. Shaping work
// is bounded by measured input bytes. When exhausted, retain remaining source.
func WrapPlanText(text string, font *textmetrics.BuiltinFont, size, width float64, left bool) (string, []int) {
	var lines []string
	var sources []int
	remaining := 65536
	appendLine := func(s string, source int) { lines = append(lines, s); sources = append(sources, source) }
	measure := func(s string) float64 {
		remaining -= len(s)
		m := font.Measure(s)
		if left {
			return (math.Max(m.Advance, m.Right) - math.Min(0, m.Left)) * size
		}
		return m.CenteredWidth() * size
	}
	for source, s := range strings.Split(text, "\n") {
		if width <= 0 || len(s) > remaining || measure(s) <= width {
			appendLine(s, source)
			continue
		}
		start := 0
		for start < len(s) && remaining > 0 {
			g := uniseg.NewGraphemes(s[start:])
			last, space, cut := start, 0, 0
			for g.Next() {
				_, rel := g.Positions()
				end := start + rel
				if end-start > remaining {
					break
				}
				if measure(s[start:end]) > width && last > start {
					cut = last
					if space > start {
						cut = space
					}
					break
				}
				last = end
				if g.Str() == " " {
					space = end
				}
			}
			if cut == 0 {
				break
			}
			appendLine(s[start:cut], source)
			start = cut
		}
		appendLine(s[start:], source)
	}
	return strings.Join(lines, "\n"), sources
}

func (p PlanTextLayout) InkRects() []geometry.ScreenRect {
	if p.Ink != nil {
		return p.Ink
	}
	var out []geometry.ScreenRect
	for _, line := range p.Record.Lines {
		if b := line.InkBounds; b != nil {
			out = append(out, geometry.ScreenRect{X0: b.X, Y0: b.Y, X1: b.X + b.Width, Y1: b.Y + b.Height})
		}
	}
	return out
}

func AddPlanLabelFitDefects(d quality.VisualDefects, rects []geometry.PlanRect) {
	for _, p := range LayoutPlanLabels(rects, 0, 0) {
		for side, v := range p.Record.Overflow {
			if v > 0 {
				d[quality.VisualDefect{Kind: "plan-label-fit", A: p.Record.PartID, Edge: p.Record.PartIndex, Peer: side}] = v
			}
		}
	}
}
