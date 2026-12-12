package typography

import (
	"github.com/NexusFox88/iso-topology/textmetrics"
	"math"
	"strings"
)

type ScreenTextBlock = textmetrics.ScreenTextBlock
type ScreenTextLine = textmetrics.ScreenTextLine

func LayoutScreenText(text, family, weight string, size float64) ScreenTextBlock {
	return textmetrics.LayoutScreenText(text, family, weight, size)
}

// LayoutAssemblyCaption preserves explicit line breaks even when a platform
// fallback font supplies glyphs outside the bundled font. Those blocks remain
// estimated (Font=nil), never certified as exact surface-fit geometry.
func LayoutAssemblyCaption(text, family, weight string, size float64) ScreenTextBlock {
	block := LayoutScreenText(text, family, weight, size)
	if block.Font != nil || !strings.Contains(text, "\n") {
		return block
	}
	lines := strings.Split(text, "\n")
	block.Width = 0
	for i, line := range lines {
		block.Width = math.Max(block.Width, textmetrics.TextPxWideBytes(line, size, textmetrics.NarrowScreenLabel)+16)
		block.Lines = append(block.Lines, ScreenTextLine{Text: line, Baseline: 5 + .85*size + float64(i)*1.3*size})
	}
	block.Height = 10 + size + float64(len(lines)-1)*1.3*size
	return block
}
