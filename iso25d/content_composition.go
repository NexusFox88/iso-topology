package iso25d

import "strings"

// ContentComposition measures information fragmentation independently of
// overlap/fit. Explicit newlines are intentional; only additional wrapping
// counts. Missing content is never counted as a compact success.
type ContentComposition struct {
	Shape         string  `json:"shape"`
	ProjectedArea float64 `json:"projected_area_estimate"`
	Layout        string  `json:"layout"`
	AuthoredLines int     `json:"authored_lines"`
	RenderedLines int     `json:"rendered_lines"`
	WordBreaks    int     `json:"word_breaks"`
	ExtraLines    int     `json:"extra_lines"`
	MissingLines  int     `json:"missing_lines"`
	BodyAspect    float64 `json:"body_aspect"`
}

func ObserveContentComposition(shape string, o ConvertOpts) *ContentComposition {
	structured := len(o.Rows) > 0 || len(o.Cells) > 0
	if !structured && o.Label == "" && o.Header == "" && len(o.LabelLines) == 0 {
		return nil
	}
	b := DefaultIsoBox()
	applyBox(o, &b)
	c := &ContentComposition{Layout: "faces", Shape: shape}
	if supportsStructuredRows(shape) {
		c.ProjectedArea = (b.Width*b.Depth + b.Height*(b.Width+b.Depth)) * cos30
	}
	if o.ContentLayout == "panel" {
		c.Layout = "panel"
	}
	count := func(s string) int {
		if strings.TrimSpace(s) == "" {
			return 0
		}
		return len(strings.Split(s, "\n"))
	}
	title := b.Label
	if len(b.LabelLines) > 0 {
		title = strings.Join(b.LabelLines, "\n")
	}
	c.AuthoredLines = count(title)
	for _, s := range o.Rows {
		c.AuthoredLines += count(s)
	}
	for _, row := range o.Cells {
		for _, s := range row {
			c.AuthoredLines += count(s)
		}
	}
	observed := ShapeContent(shape, o)
	if !structured {
		c.Layout = "label"
		if observed.Fit.Status == "unsupported" || observed.Fit.Status == "empty" {
			return nil
		}
	}
	var titleLines []string
	for _, item := range observed.Fit.Items {
		if item.Kind == "text" {
			titleLines = append(titleLines, item.Text)
		}
	}
	joined := strings.Join(titleLines, " ")
	for _, word := range strings.Fields(title) {
		if len(word) > 48 {
			continue
		}
		ascii := true
		for _, r := range word {
			if r > 127 {
				ascii = false
				break
			}
		}
		if ascii && !strings.Contains(joined, word) {
			c.WordBreaks++
		}
	}
	for _, p := range observed.Elements {
		if p.Kind == "text" && strings.TrimSpace(p.Text) != "" {
			c.RenderedLines++
		}
	}
	c.ExtraLines = max(0, c.RenderedLines-c.AuthoredLines)
	c.MissingLines = max(0, c.AuthoredLines-c.RenderedLines)
	if !supportsStructuredRows(shape) {
		missing := 0
		for _, s := range o.Rows {
			missing += count(s)
		}
		for _, row := range o.Cells {
			for _, s := range row {
				missing += count(s)
			}
		}
		c.MissingLines = max(c.MissingLines, missing)
	}
	if supportsStructuredRows(shape) && len(o.Rows) > 0 && o.ContentLayout != "panel" && b.Depth > 0 {
		c.BodyAspect = b.Height / b.Depth
	}
	return c
}
