package textmetrics

import (
	"math"
	"strings"
)

// FreeTextBlock is a baseline-anchored caption. Its ink bounds and line
// baselines are shared by substrate reservation, SVG and content observation.
// A missing font or glyph retains explicitly estimated, rune-aware bounds.
type FreeTextBlock struct {
	Font                   *BuiltinFont
	Lines                  []FreeTextLine
	MinX, MinY, MaxX, MaxY float64
}
type FreeTextLine struct {
	Text     string
	Baseline float64
}

func LayoutFreeText(text, family, weight string, size float64) FreeTextBlock {
	out := FreeTextBlock{Font: ResolveBuiltin(family, weight), MinY: -size, MaxY: 0}
	baseline, previousBottom := 0.0, 0.0
	for i, line := range strings.Split(strings.TrimSpace(text), "\n") {
		left, right, top, bottom := 0.0, TextPx(line, size, NarrowIsoText), -.8*size, .2*size
		if out.Font != nil {
			m := out.Font.Measure(line)
			if m.Known && m.HasInk {
				left, right, top, bottom = m.Left*size, m.Right*size, m.Top*size, m.Bottom*size
			}
		}
		if i > 0 {
			baseline += math.Max(1.2*size, previousBottom-top+.12*size+.04)
		}
		out.Lines = append(out.Lines, FreeTextLine{line, baseline})
		out.MinX = math.Min(out.MinX, left)
		out.MaxX = math.Max(out.MaxX, right+size*.5)
		out.MinY = math.Min(out.MinY, baseline+top)
		out.MaxY = math.Max(out.MaxY, baseline+bottom)
		previousBottom = bottom
	}
	return out
}
