package delivery

import (
	"bytes"
	_ "embed"
	"encoding/xml"
	"fmt"
	"html/template"
	"math"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/style"
)

//go:embed reader.html
var readerPage string

type trace struct {
	Name                        string
	ID                          int
	From, To, Action, Direction string
	Points                      [][2]float64
	Plan                        [][2]float64
}

// Keep the drawing in image context. No authored markup is inserted into
// the reader DOM. Centers are normalized to the original SVG viewBox.
func reader(g Graph, r iso.DesignResult, review Review, files map[string][]byte) ([]byte, error) {
	var root pageSVG
	if e := xml.Unmarshal([]byte(r.Scene.SVG), &root); e != nil {
		return nil, e
	}
	var x, y, w, h float64
	if n, e := fmt.Sscan(root.ViewBox, &x, &y, &w, &h); e != nil || n != 4 || w <= 0 || h <= 0 {
		return nil, fmt.Errorf("invalid SVG viewBox")
	}
	plans := planTraces(g, r, files)
	var traces []trace
	labels := map[string]string{}
	for _, node := range g.Nodes {
		labels[node.ID] = node.Label
		if node.Label == "" {
			labels[node.ID] = node.ID
		}
	}
	for _, route := range r.Scene.Routes {
		e := g.Edges[route.Index]
		from, to := labels[model.ConnectorTarget(e.From)], labels[model.ConnectorTarget(e.To)]
		direction := "→"
		if e.Arrow == "none" {
			direction = "—"
		}
		name := from + " " + direction + " " + to
		if e.Label != "" {
			name += " · " + e.Label
		}
		t := trace{Name: name, ID: route.Index + 1, From: from, To: to, Action: e.Label, Direction: direction}
		if plans != nil {
			t.Plan = plans[route.Index]
		}
		pts := route.Drawing.Points
		scale := r.State.DisplayWidth / w
		for j, p := range pts {
			if j > 0 {
				from := pts[j-1]
				steps := int(math.Ceil(math.Hypot(p[0]-from[0], p[1]-from[1]) * scale / 160))
				for k := 1; k < steps && k <= 128; k++ {
					f := float64(k) / float64(steps)
					t.Points = append(t.Points, [2]float64{(from[0] + f*(p[0]-from[0]) - x) / w, (from[1] + f*(p[1]-from[1]) - y) / h})
				}
			}
			t.Points = append(t.Points, [2]float64{(p[0] - x) / w, (p[1] - y) / h})
		}
		traces = append(traces, t)
	}
	page, e := template.New("reader").Parse(readerPage)
	if e != nil {
		return nil, e
	}
	dark := false
	for _, rect := range root.Rects {
		if rect.Layer == "canvas-bg" {
			dark = style.PlanIsDark(rect.Fill)
			break
		}
	}
	labelsOnDashes := legend(r.Scene.SVG, g)
	if review.Title != "" {
		files["review.svg"] = reviewSheet(r.Scene.SVG, review, labelsOnDashes, dark, w, h, r.State.DisplayWidth)
	}
	var details []sheet
	if files["requirements.json"] != nil {
		src := files["source.yaml"]
		if src == nil {
			src = files["source.json"]
		}
		if src == nil {
			src = files["source.d2"]
		}
		if src == nil {
			return nil, fmt.Errorf("missing reading source")
		}
		details, e = pathSheets(g, src, files, dark)
		if e != nil {
			return nil, e
		}
	}
	var b bytes.Buffer
	e = page.Execute(&b, struct {
		Sheets  []sheet
		Dark    bool
		Width   float64
		Traces  []trace
		Summary string
		Review  Review
		Legend  []string
		HasPlan bool
		Masks   [][]captionBox
	}{details, dark, r.State.DisplayWidth, traces, strings.Join(nodeNames(g, labels), " · "), review, labelsOnDashes, plans != nil, [][]captionBox{captionBoxes(files["topology.svg"]), captionBoxes(files["plan.svg"])}})
	return b.Bytes(), e
}
func nodeNames(g Graph, labels map[string]string) []string {
	var names []string
	for _, n := range g.Nodes {
		names = append(names, labels[n.ID])
	}
	return names
}

// Trace strokes live above the exported image. Cut holes at connector
// captions so highlighting a connection never strikes through its text.
// Carry only numeric bounds in the original viewBox, never SVG fragments.
type captionBox struct{ X, Y, W, H float64 }

func captionBoxes(svg []byte) []captionBox {
	d := xml.NewDecoder(bytes.NewReader(svg))
	var boxes []captionBox
	var x, y, w, h float64
	depth, overlay := 0, 0
	for {
		tok, err := d.Token()
		if err != nil {
			break
		}
		switch el := tok.(type) {
		case xml.StartElement:
			depth++
			if depth == 1 {
				for _, a := range el.Attr {
					if a.Name.Local == "viewBox" {
						fmt.Sscan(a.Value, &x, &y, &w, &h)
					}
				}
				if w <= 0 || h <= 0 {
					return nil
				}
			}
			if el.Name.Local == "g" {
				for _, a := range el.Attr {
					if a.Name.Local == "data-connector-label" || a.Name.Local == "data-layer" && a.Value == "connector-overlay" {
						overlay = depth
					}
				}
			}
			if el.Name.Local != "rect" || (overlay == 0 && depth != 2) {
				continue
			}
			var left, top, width, height float64
			for _, a := range el.Attr {
				switch a.Name.Local {
				case "x":
					fmt.Sscan(a.Value, &left)
				case "y":
					fmt.Sscan(a.Value, &top)
				case "width":
					fmt.Sscan(a.Value, &width)
				case "height":
					fmt.Sscan(a.Value, &height)
				}
			}
			if width > 0 && height > 0 && width < w && height < h {
				boxes = append(boxes, captionBox{(left - x) / w, (top - y) / h, width / w, height / h})
			}
		case xml.EndElement:
			if overlay == depth {
				overlay = 0
			}
			depth--
		}
	}
	return boxes
}
