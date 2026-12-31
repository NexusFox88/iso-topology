package delivery

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
)

// A sheet is a reading aid, never a new graph. Index by authored occurrence,
// not by endpoint pair, so two actions sharing ports remain distinguishable.
type sheet struct {
	File  string   `json:"file"`
	Nodes []string `json:"nodes"`
	Edges []int    `json:"edges"`
}
type coverage struct {
	Source string  `json:"source_sha256"`
	Width  int     `json:"width"`
	Sheets []sheet `json:"sheets"`
}

func caption(n Node) string {
	if n.Label != "" {
		return n.Label
	}
	return n.ID
}

func pathSheets(g Graph, source []byte, files map[string][]byte, dark bool) ([]sheet, error) {
	nodes := make(map[string]Node)
	for _, n := range g.Nodes {
		nodes[n.ID] = n
	}
	seen := make(map[string]bool)
	cov := coverage{Source: hashBytes(source), Width: 280}
	paper, ink, sub, accent, rule := "#fbfcff", "#111d36", "#405577", "#164eb3", "#ccd7eb"
	if dark {
		paper, ink, sub, accent, rule = "#0c1627", "#fafcff", "#bbcee9", "#8bdbff", "#334360"
	}
	var page sheet
	var body, md strings.Builder
	md.WriteString("# Connection details\n\n[Overview](topology.svg) · [Reader](read.html) · [Project](project.isotopo.json)\n\n")
	y := 0
	flush := func() {
		if y == 0 {
			return
		}
		if page.Edges == nil {
			page.Edges = []int{}
		}
		page.File = fmt.Sprintf("detail-%03d.svg", len(cov.Sheets)+1)
		files[page.File] = []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="280" height="%d" viewBox="0 0 280 %d" font-family="system-ui,sans-serif"><rect width="100%%" height="100%%" fill="%s"/>%s</svg>`, y, y, paper, body.String()))
		fmt.Fprintf(&md, "![Detail %d](%s)\n\n", len(cov.Sheets)+1, page.File)
		cov.Sheets = append(cov.Sheets, page)
		page = sheet{}
		body.Reset()
		y = 0
	}
	text := func(s string, size int, color string) {
		for _, line := range sheetLines(s, size) {
			y += size + 5
			fmt.Fprintf(&body, `<text x="39" y="%d" font-size="%d" fill="%s">%s</text>`, y, size, color, html.EscapeString(line))
		}
	}
	node := func(n Node) int {
		page.Nodes = append(page.Nodes, n.ID)
		seen[n.ID] = true
		cy := y + 15
		fmt.Fprintf(&body, `<circle cx="20" cy="%d" r="4" fill="%s"/>`, cy, accent)
		text(caption(n), 16, ink)
		id := n.ID
		if n.Parent != "" {
			id = caption(nodes[n.Parent]) + " / " + id
		}
		if id != caption(n) {
			text(id, 13, sub)
		}
		return cy
	}
	end := func() {
		y += 18
		fmt.Fprintf(&body, `<path stroke="%s" d="M12 %dh256"/>`, rule, y)
		if len(page.Edges) == 3 || len(page.Nodes) >= 6 || y > 850 {
			flush()
		}
	}
	for i, e := range g.Edges {
		a, okA := nodes[model.ConnectorTarget(e.From)]
		b, okB := nodes[model.ConnectorTarget(e.To)]
		if !okA || !okB {
			return nil, fmt.Errorf("cannot map connection %d to reading endpoints", i)
		}
		page.Edges = append(page.Edges, i)
		fmt.Fprintf(&body, `<g data-connector="%d" data-from="%s" data-to="%s">`, i, html.EscapeString(e.From), html.EscapeString(e.To))
		y += 8
		top := node(a)
		y += 8
		action := fmt.Sprintf("#%02d", i+1)
		if e.Label != "" {
			action += "   " + e.Label
		}
		text(action, 14, accent)
		y += 8
		bottom := node(b)
		fmt.Fprintf(&body, `<path d="M20 %dV%d" stroke="%s" stroke-width="2"/>`, top, bottom-5, accent)
		if e.Arrow != "none" {
			fmt.Fprintf(&body, `<path d="M14 %dh12l-6 9z" fill="%s"/>`, bottom-15, accent)
		}
		body.WriteString("</g>")
		end()
	}
	for _, n := range g.Nodes {
		if !seen[n.ID] {
			y += 8
			node(n)
			end()
		}
	}
	flush()
	if len(seen) != len(nodes) {
		return nil, fmt.Errorf("incomplete node coverage")
	}
	raw, err := json.MarshalIndent(cov, "", "  ")
	if err != nil {
		return nil, err
	}
	files["coverage.json"] = raw
	files["details.md"] = []byte(md.String())
	return cov.Sheets, nil
}

// Conservative advances for fallback system fonts. Keep the font size fixed
// even for a long unbreakable identifier or a mixed-script label.
func sheetLines(s string, size int) []string {
	var lines []string
	advance := func(r rune) int {
		if r < 128 && !strings.ContainsRune("MW@%&#mw", r) {
			return size*3/4 + 1
		}
		return size + 1
	}
	for len(s) > 0 {
		end, width, space := len(s), 0, 0
		for i, r := range s {
			width += advance(r)
			if r == '\n' {
				end = i
				break
			}
			if width > 218 {
				end = i
				if space > 0 {
					end = space
				}
				break
			}
			if r == ' ' {
				space = i + 1
			}
		}
		lines = append(lines, s[:end])
		s = strings.TrimPrefix(s[end:], "\n")
	}
	return lines
}
