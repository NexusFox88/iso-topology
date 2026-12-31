package style

import (
	"github.com/NexusFox88/iso-topology/textmetrics"
	"math"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
)

// PrepareReadingCards materializes a single presentation on a disposable
// clone. The saved project always contains the author's original values.
func PrepareReadingCards(d *model.Document) map[*model.CompositePart]bool {
	autoSize := map[*model.CompositePart]bool{}
	root := d.Scene()
	dark := PlanIsDark(d.Canvas.Background)
	degree := map[string]int{}
	for _, c := range root.Connectors {
		degree[model.ConnectorTarget(c.From)]++
		degree[model.ConnectorTarget(c.To)]++
		if c.Routing == "" {
			c.Routing = "orthogonal"
		}
		st := model.Stroke{}
		if c.Stroke != nil {
			st = *c.Stroke
		}
		if st.Color == "" {
			st.Color = "#101A27"
			if dark {
				st.Color = "#A0D4FF"
			}
		}
		if c.LabelColor == "" {
			c.LabelColor = "#243E57"
			if dark {
				c.LabelColor = "#DBEAFF"
			}
		}
		if c.LabelBg == "" {
			c.LabelBg = "#FCFDFE"
			if dark {
				c.LabelBg = "#132238"
			}
		}
		c.Stroke = &st
	}
	var walk func([]*model.CompositePart)
	walk = func(parts []*model.CompositePart) {
		for _, p := range parts {
			if p.Style == nil {
				p.Style = &model.Style{}
			}
			if p.Style.Text == nil {
				p.Style.Text = &model.Text{}
			}
			if len(p.Parts) > 0 {
				if p.Role == "" && p.Preset == "" {
					p.Role = "tray"
				}
				if p.Style.Text.Color == "" || *model.CompositePartInferredCard(p) {
					p.Style.Text.Color = "#334968"
					if dark {
						p.Style.Text.Color = "#ACC7EE"
					}
				}
				walk(p.Parts)
				continue
			}
			if *model.CompositePartInferredCard(p) || p.Role == "" && p.Preset == "" {
				p.Role = "chip"
				if degree[p.ID] >= 3 {
					p.Role = "hero"
				}
			}
			if *model.CompositePartInferredCard(p) && (p.Shape == "cloud" || p.Shape == "cylinder") {
				if p.Style.Effects != nil {
					effects := *p.Style.Effects
					effects.FaceSplit = nil
					p.Style.Effects = &effects
				}
				if p.Shape == "cloud" && dark {
					// A light glyph needs a dark surface even when the fallback cloud is sky blue.
					p.Style.Palette = &model.Palette{Top: "#174775", Left: "#092440"}
					p.Style.Text.Color = "#E1F1FF"
				}
			}
			autoSize[p] = p.Geom == nil
			if p.Geom == nil || *model.CompositePartInferredCard(p) {
				p.Geom = &model.Geom{W: 176, D: 156, H: 24}
				if p.Role == "hero" {
					p.Geom.W = 190
					p.Geom.D = 156
				}
				if len([]rune(p.Label)) > 10 {
					p.Geom.W = 224
					p.Geom.D = 182
				}
				if p.Shape == "cylinder" {
					p.Geom = &model.Geom{W: 230, D: 230, H: 36}
				}
			}
		}
	}
	walk(root.Parts)
	return autoSize
}

// SizeReadingType works in the display space requested by the caller.
// The least scale of a projected top face is sqrt(1/2).
func SizeReadingType(d *model.Document, width float64) {
	top, bottom := math.Inf(1), math.Inf(-1)
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, p := range d.Scene().Parts {
		y := (p.Offset.WX+p.Offset.WY)/2 - p.Offset.WZ
		top = min(top, y-p.Geom.H)
		bottom = max(bottom, y+(p.Geom.W+p.Geom.D)/2)
		x := p.Offset.WX - p.Offset.WY
		lo = min(lo, x-p.Geom.D)
		hi = max(hi, x+p.Geom.W)
	}
	ratio := ((hi-lo)*geometry.Cos30 + 2*d.Canvas.Padding + 32) / width
	if model.UsesAutomaticPorts(d.Canvas) && d.Canvas.AspectRatio > 0 {
		ratio = max(ratio, (bottom-top+2*d.Canvas.Padding+48)*d.Canvas.AspectRatio/width)
	}
	model.SetRoutingDisplayWidth(d.Canvas, width)
	for _, p := range d.Scene().Parts {
		for _, q := range readingCards(p) {
			size := math.Ceil(max(20, 19.2*ratio))
			if model.UsesAutomaticPorts(d.Canvas) {
				size = math.Ceil(max(20, 19.55*ratio))
				if q.Role == "hero" && *model.CompositePartInferredCard(q) {
					size = math.Ceil(max(22, 21.4*ratio))
					if q.Shape == "rectangle" {
						// Fit a single line exactly before the normal fallback
						// wraps it and reduces two lines in 10% steps.
						avail := q.Geom.W - .14*min(q.Geom.D, q.Geom.W)
						fit := math.Floor(avail / max(1, textmetrics.TextPx(q.Label, 1, .57)))
						if fit >= 20*ratio {
							size = min(size, fit)
						}
					}
				}
			}
			if len(q.Parts) > 0 {
				size = math.Ceil(max(22, 21.5*ratio))
			}
			if q.Style.Text.Size == nil || model.UsesAutomaticPorts(d.Canvas) && *q.Style.Text.Size < size || *model.CompositePartInferredCard(q) && len(q.Parts) > 0 {
				q.Style.Text.Size = &size
			}
		}
	}
	captionEm := 13.6
	for _, p := range d.Scene().Parts {
		if len(p.Parts) > 0 {
			captionEm = 12.5
			break
		}
	}
	for _, c := range d.Scene().Connectors {
		if model.UsesAutomaticPorts(d.Canvas) {
			c.LabelFontSize = max(c.LabelFontSize, math.Ceil(captionEm*ratio), 14)
		} else {
			c.LabelFontSize = max(c.LabelFontSize, math.Ceil(14*ratio), 14)
		}
		sw := max(2, 2.35*ratio)
		if pen, ok := readingPens(d.Theme); ok && model.UsesAutomaticPorts(d.Canvas) {
			sw = max(2, pen.weight*ratio)
		}
		if c.Stroke.Width == nil {
			c.Stroke.Width = &sw
		}
	}
}
