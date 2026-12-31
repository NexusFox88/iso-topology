package delivery

import (
	"encoding/xml"
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"
	"unicode"

	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
)

type pageSVG struct {
	ViewBox string `xml:"viewBox,attr"`
	Rects   []struct {
		Layer string `xml:"data-layer,attr"`
		Fill  string `xml:"fill,attr"`
	} `xml:"rect"`
}

// Only offer the second view when each directed edge has an unambiguous
// path in it. Use exactly the emitted strokes, not projected iso coordinates.
func planTraces(g Graph, r editing.DesignResult, files map[string][]byte) [][][2]float64 {
	if r.State.Presentation != layout.ReadingPresentation || len(g.Edges) == 0 {
		return nil
	}
	view := editing.DesignViewDocument(r, "top")
	svg := render.ReviewPlan(view)
	var root struct {
		ViewBox string `xml:"viewBox,attr"`
		Paths   []struct {
			ID   string `xml:"data-connector,attr"`
			From string `xml:"data-from,attr"`
			To   string `xml:"data-to,attr"`
			D    string `xml:"d,attr"`
		} `xml:"path"`
	}
	var x, y, w, h float64
	if xml.Unmarshal([]byte(svg), &root) != nil {
		return nil
	}
	if n, _ := fmt.Sscan(root.ViewBox, &x, &y, &w, &h); n != 4 || w <= 0 || h <= 0 {
		return nil
	}
	routes := make([][][2]float64, len(g.Edges))
	for _, p := range root.Paths {
		if p.ID == "" {
			continue
		}
		i, e := strconv.Atoi(p.ID)
		if e != nil || i < 0 || i >= len(routes) || routes[i] != nil {
			return nil
		}
		edge := g.Edges[i]
		if p.From != model.ConnectorTarget(edge.From) || p.To != model.ConnectorTarget(edge.To) {
			return nil
		}
		parts := strings.Fields(p.D)
		if len(parts) < 4 || len(parts)%2 != 0 {
			return nil
		}
		for j := 0; j < len(parts); j += 2 {
			var u, v float64
			if n, _ := fmt.Sscan(strings.TrimLeft(parts[j], "ML")+" "+parts[j+1], &u, &v); n != 2 {
				return nil
			}
			point := [2]float64{(u - x) / w, (v - y) / h}
			if len(routes[i]) > 0 {
				last := routes[i][len(routes[i])-1]
				if last == point {
					continue
				}
				sx, sy := point[0]-last[0], point[1]-last[1]
				steps := min(128, int(math.Ceil(math.Hypot(sx, sy*h/w)*r.State.DisplayWidth/200)))
				for k := 1; k < steps; k++ {
					t := float64(k) / float64(steps)
					routes[i] = append(routes[i], [2]float64{last[0] + t*sx, last[1] + t*sy})
				}
			}
			routes[i] = append(routes[i], point)
		}
	}
	for _, p := range routes {
		if len(p) < 2 {
			return nil
		}
	}
	files["plan.svg"] = []byte(svg)
	return routes
}

func legend(svg string, g Graph) []string {
	var labels []string
	seen := map[string]bool{}
	decoder := xml.NewDecoder(strings.NewReader(svg))
	for {
		tok, err := decoder.Token()
		if err != nil {
			break
		}
		el, ok := tok.(xml.StartElement)
		if !ok || el.Name.Local != "path" {
			continue
		}
		var p struct {
			ID   string `xml:"data-connector,attr"`
			Dash string `xml:"stroke-dasharray,attr"`
		}
		if decoder.DecodeElement(&p, &el) != nil {
			break
		}
		i, e := strconv.Atoi(p.ID)
		if e != nil || i < 0 || i >= len(g.Edges) || p.Dash == "" || p.Dash == "none" {
			continue
		}
		if s := g.Edges[i].Label; s != "" && !seen[s] {
			labels = append(labels, s)
			seen[s] = true
		}
	}
	return labels
}

// Reserve physical space above the original SVG. Preserve its coordinate
// system, size and text scale, even when an unbroken heading wraps.
func reviewSheet(svg string, review Review, labels []string, dark bool, w, h, width float64) []byte {
	ink, muted, bg := "#13223C", "#40536D", "#FFFFFF"
	if dark {
		ink, muted, bg = "#EDF5FF", "#BACCE0", "#070B12"
	}
	scale := w / math.Max(160, width)
	var text strings.Builder
	y := 22.
	write := func(label string, size float64, color string, weight int) {
		if label == "" {
			return
		}
		x := 0.
		var line strings.Builder
		flush := func() {
			if line.Len() == 0 {
				return
			}
			y += size * 1.35
			fmt.Fprintf(&text, `<text x="28" y="%.2f" font-size="%.1f" font-weight="%d" fill="%s">%s</text>`, y, size, weight, color, html.EscapeString(line.String()))
			line.Reset()
			x = 0
		}
		for _, c := range label {
			step := 1.1 * size
			if c < 128 && !unicode.IsUpper(c) && !strings.ContainsRune("wm@%", c) {
				step = .68 * size
			}
			if c == '\n' || x+step > width-60 {
				flush()
			}
			if !unicode.IsControl(c) {
				line.WriteRune(c)
				x += step
			}
		}
		flush()
	}
	write(review.Title, 28, ink, 650)
	write(review.Summary, 16, muted, 400)
	for _, label := range labels {
		fmt.Fprintf(&text, `<path d="M28 %.2f h32" stroke="%s" stroke-width="2" stroke-dasharray="6 5"/>`, y+15, muted)
		write("\u2003\u2003\u2003"+label, 15, muted, 500)
	}
	extra := math.Ceil((y + 24) * scale)
	return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.2f %.2f" width="%.2f" height="%.2f"><rect width="100%%" height="100%%" fill="%s"/><g transform="scale(%.8f)" font-family="system-ui, sans-serif">%s</g><g transform="translate(0 %.2f)">%s</g></svg>`, w, h+extra, w, h+extra, bg, scale, text.String(), extra, svg))
}
