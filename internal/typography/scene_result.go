package typography

// ScreenLabelRect uses final SVG user coordinates, before any browser viewBox
// scale, CSS transform or live drag. ScreenLabel.Bounds is the emitted pointer
// hit rect; line InkBounds is measured glyph geometry, not a visibility mask
// or the chip border's stroke bounds.
type ScreenLabelRect struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// ScreenLabel identifies one emitted label in layer order. PartIndex is the
// lowered geometry index, not an authored source array index. PartID retains
// the emitted instance identity; anonymous parts do not invent source IDs.
type ScreenLabel struct {
	PartID      string            `json:"part_id,omitempty"`
	PartIndex   int               `json:"part_index"`
	Bounds      ScreenLabelRect   `json:"bounds"`
	FontFamily  string            `json:"font_family"`
	FontWeight  string            `json:"font_weight"`
	FontSize    float64           `json:"font_size"`
	TextMetrics string            `json:"text_metrics"`
	FontHash    string            `json:"font_hash,omitempty"`
	Lines       []ScreenLabelLine `json:"lines"`
}

// Text is the emitted text node's content. In an estimated legacy label the
// browser still applies normal SVG whitespace collapsing. InkBounds/Advance
// are available only for a fully bound block; a known blank line has no ink.
type ScreenLabelLine struct {
	Text      string           `json:"text"`
	X         float64          `json:"x"`
	Baseline  float64          `json:"baseline"`
	Advance   *float64         `json:"advance,omitempty"`
	InkBounds *ScreenLabelRect `json:"ink_bounds,omitempty"`
}
