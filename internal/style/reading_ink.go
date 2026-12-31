package style

import model "github.com/NexusFox88/iso-topology/internal/model"

// Reading ink is keyed by connectivity, not words in the inventory. Emphasize
// fan-out and separate feeds to stores. Never infer an event or a protocol.
type readingInk struct {
	link, branch, storage, caption, paper string
	weight                                float64
}

func readingPens(theme *model.Theme) (readingInk, bool) {
	if theme != nil {
		switch theme.Use {
		case "clean-light":
			return readingInk{"#334965", "#184CA8", "#08636B", "#153456", "#F9FBFE", 2.3}, true
		case "navy-glass":
			return readingInk{"#ADC4E6", "#74D6FF", "#60E8C1", "#ECF5FF", "#101F36", 2.55}, true
		case "handdrawn-paper":
			return readingInk{"#42362B", "#783813", "#275B56", "#422E1F", "#FFFAEF", 2.7}, true
		}
	}
	return readingInk{}, false
}

// ApplyReadingInk runs before fallback colors are filled in. Respect any
// authored color, gradient, line weight, caption background or text.
func ApplyReadingInk(d *model.Document) {
	pen, ok := readingPens(d.Theme)
	if !ok {
		return
	}
	stores := map[string]bool{}
	out := map[string]int{}
	for _, root := range d.Scene().Parts {
		for _, p := range readingCards(root) {
			if p.Shape == "cylinder" {
				stores[p.ID] = true
			}
		}
	}
	for _, c := range d.Scene().Connectors {
		out[model.ConnectorTarget(c.From)]++
	}
	for _, c := range d.Scene().Connectors {
		if c.Stroke == nil {
			color := pen.link
			if out[model.ConnectorTarget(c.From)] > 1 {
				color = pen.branch
			}
			if stores[model.ConnectorTarget(c.From)] || stores[model.ConnectorTarget(c.To)] {
				color = pen.storage
			}
			c.Stroke = &model.Stroke{Color: color}
		}
		if c.LabelColor == "" && c.LabelBg == "" {
			c.LabelColor, c.LabelBg = pen.caption, pen.paper
		}
	}
}

// The dark review surface separates sources, junctions and destinations.
// The edge remains the authority for direction.
func glassCard(p *model.CompositePart, in, out int) {
	switch {
	case in+out >= 3:
		readingSurface(p, "#1761B2", "#163675", "#0B1D45", "#144B91", "#70D9FF", "#F9FDFF")
	case in == 0 && out > 0:
		readingSurface(p, "#544684", "#30275D", "#1F193F", "#41346D", "#AE9CE4", "#F7F2FF")
	case out == 0 && in > 0:
		readingSurface(p, "#6D422C", "#452937", "#311C25", "#603534", "#E0976A", "#FFF3DD")
	default:
		readingSurface(p, "#294E81", "#122B54", "#0D1A38", "#193564", "#5785B1", "#F1F7FF")
	}
}
