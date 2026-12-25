package render

import (
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func arrowKey(p [][2]float64) string {
	return fmt.Sprintf("%.2f,%.2f %.2f,%.2f %.2f,%.2f", p[0][0], p[0][1], p[1][0], p[1][1], p[2][0], p[2][1])
}
func (m *MotionDrawing) BindArrows(s SceneResult) {
	m.arrows = map[string]int{}
	for _, r := range s.Routes {
		if r.Drawing != nil && len(r.Drawing.Arrow) == 3 {
			m.arrows[arrowKey(r.Drawing.Arrow)] = r.Index
		}
	}
}

// FocusSVG changes only paint on an additional export. Preserve the exact
// submitted path data, marker references, clip order, fonts and text bytes.
func FocusSVG(svg string, routes SceneResult, nodes map[string]bool, edges map[int]bool) (string, error) {
	if len(edges) == 0 {
		return svg, nil
	}
	arrows := map[string]bool{}
	for _, r := range routes.Routes {
		if r.Drawing == nil || len(r.Drawing.Arrow) != 3 {
			continue
		}
		p := r.Drawing.Arrow
		key := arrowKey(p)
		arrows[key] = arrows[key] || edges[r.Index]
	}
	var out strings.Builder
	d := xml.NewDecoder(strings.NewReader(svg))
	seen := map[int]bool{}
	var cursor int64
	for {
		pos := d.InputOffset()
		token, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		dim := false
		for _, attr := range start.Attr {
			switch attr.Name.Local {
			case "data-part-id":
				dim = !nodes[attr.Value]
			case "data-connector", "data-connector-label":
				i, err := strconv.Atoi(attr.Value)
				if err != nil {
					return "", err
				}
				dim = !edges[i]
				if attr.Name.Local == "data-connector" {
					seen[i] = true
				}
			case "points":
				if active, ok := arrows[attr.Value]; ok && !active {
					dim = true
				}
			}
		}
		if dim {
			cut := pos + 1 + int64(len(start.Name.Local))
			out.WriteString(svg[cursor:cut])
			out.WriteString(` opacity="0.24"`)
			cursor = cut
		}
	}
	for i := range edges {
		if !seen[i] {
			return "", fmt.Errorf("missing stroke %d in focus view", i)
		}
	}
	out.WriteString(svg[cursor:])
	return out.String(), nil
}
