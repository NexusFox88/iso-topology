package main

import (
	"encoding/xml"
	"fmt"
	"html"
	"math"
	"regexp"
	"strconv"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/internal/svgdoc"
)

var planStroke = regexp.MustCompile(`<path\b[^>]*marker-end="url\(#(?:planarrow|service-arrow-[0-9]+)\)"[^>]*/>`)
var planPoint = regexp.MustCompile(`[ML](-?[0-9]+(?:\.[0-9]+)?) (-?[0-9]+(?:\.[0-9]+)?)`)

// This adapter is deliberately limited to the current plan emitter's straight
// segments and triangle markers. Fail closed if a teaching example exceeds it.
// It observes SVG output; it never changes renderer metadata or public APIs.
func planExampleRoutes(svg string, connectors []*iso.Connector) (string, []iso.ConnectorRoute, error) {
	tags := planStroke.FindAllString(svg, -1)
	if len(tags) != len(connectors) {
		return svg, nil, fmt.Errorf("plan strokes: got %d, want %d", len(tags), len(connectors))
	}
	var routes []iso.ConnectorRoute
	for i, tag := range tags {
		if connectors[i].Arrow != "triangle" {
			return svg, nil, fmt.Errorf("plan review requires an explicit triangle arrow on connector %d", i)
		}
		if marker := svgdoc.ExtractAttr(tag, "marker-end"); marker != "url(#planarrow)" {
			if marker != fmt.Sprintf("url(#service-arrow-%d)", i) || svgdoc.ExtractAttr(tag, "data-connector") != strconv.Itoa(i) {
				return svg, nil, fmt.Errorf("wrong service arrow for plan connector %d", i)
			}
		}
		path := svgdoc.ExtractAttr(tag, "d")
		matches := planPoint.FindAllStringSubmatch(path, -1)
		if len(matches) < 2 || strings.TrimSpace(planPoint.ReplaceAllString(path, "")) != "" || !strings.HasPrefix(path, "M") || strings.Count(path, "M") != 1 {
			return svg, nil, fmt.Errorf("unsupported plan path %q", path)
		}
		var pts [][2]float64
		for _, m := range matches {
			x, _ := strconv.ParseFloat(m[1], 64)
			y, _ := strconv.ParseFloat(m[2], 64)
			pts = append(pts, [2]float64{x, y})
		}
		if pts[len(pts)-1] == pts[len(pts)-2] {
			return svg, nil, fmt.Errorf("plan connector %d has no terminal direction", i)
		}
		routes = append(routes, iso.ConnectorRoute{Index: i, Drawing: &iso.ConnectorDrawing{Kind: "polyline", Points: pts}})
	}

	// Connector pills intentionally cover their own line. Recover the rendered
	// rectangle by connector index, matching the isometric audit contract. Other
	// pills and arbitrary occluders remain visible failures.
	var root svgElement
	if err := xml.Unmarshal([]byte(svg), &root); err != nil {
		return svg, nil, err
	}
	var visit func(svgElement) error
	visit = func(e svgElement) error {
		if key := e.attr("data-connector-label"); key != "" {
			index, err := strconv.Atoi(key)
			if err != nil || index < 0 || index >= len(routes) || routes[index].Drawing.Label != nil {
				return fmt.Errorf("invalid plan label index %q", key)
			}
			for _, child := range e.Children {
				if child.XMLName.Local == "rect" {
					var r [4]float64
					for j, name := range []string{"x", "y", "width", "height"} {
						r[j], err = strconv.ParseFloat(child.attr(name), 64)
						if err != nil || math.IsNaN(r[j]) || math.IsInf(r[j], 0) {
							return fmt.Errorf("invalid plan label bounds")
						}
					}
					if r[2] <= 0 || r[3] <= 0 {
						return fmt.Errorf("empty plan label")
					}
					routes[index].Drawing.Label = &iso.ConnectorLabel{Rect: r}
					break
				}
			}
		}
		for _, child := range e.Children {
			if err := visit(child); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(root); err != nil {
		return svg, nil, err
	}
	for i, c := range connectors {
		d := routes[i].Drawing
		if d.Label == nil && c.Label != "" && c.LabelFontSize > 0 {
			d.Label = legacyPlanLabel(svg, c, d.Points)
		}
	}
	return svg, routes, nil
}

func planStrokePattern(svg string, index int) (*regexp.Regexp, error) {
	tags := planStroke.FindAllString(svg, -1)
	if index < 0 || index >= len(tags) {
		return nil, fmt.Errorf("missing plan connector %d", index)
	}
	return regexp.Compile(regexp.QuoteMeta(tags[index]))
}

// Remove only the selected path’s marker reference (shared or per-edge) to
// isolate that arrow's pixels. The returned triangle bounds the endpoint region
// for arrowInk; it is an audit window, not claimed emitter triangle geometry.
func planArrowProbe(svg, tag string, points [][2]float64) (string, [][2]float64, error) {
	w, err := strconv.ParseFloat(svgdoc.ExtractAttr(tag, "stroke-width"), 64)
	if err != nil || w <= 0 {
		return "", nil, fmt.Errorf("invalid plan stroke width")
	}
	p, q := points[len(points)-2], points[len(points)-1]
	dx, dy := q[0]-p[0], q[1]-p[1]
	l := math.Hypot(dx, dy)
	dx, dy = dx/l, dy/l
	// Both the 9-unit shared marker and 7-unit service marker fit this window.
	r := 10 * w
	window := [][2]float64{{q[0] + dx*r, q[1] + dy*r}, {q[0] - dx*r - dy*r, q[1] - dy*r + dx*r}, {q[0] - dx*r + dy*r, q[1] - dy*r - dx*r}}
	ref := svgdoc.ExtractAttr(tag, "marker-end")
	without := strings.Replace(svg, tag, strings.Replace(tag, ` marker-end="`+ref+`"`, "", 1), 1)
	return without, window, nil
}

// Legacy custom-size pills are adjacent rect/text siblings without an index.
// Match the emitted pair at this route's own midpoint, never a nearby box.
func legacyPlanLabel(svg string, c *iso.Connector, points [][2]float64) *iso.ConnectorLabel {
	x, y := geometry.PlanMid(points)
	g := routing.MeasurePlanPill(routing.PlanPill{X: x, Y: y - 8, Label: c.Label, C: c})
	r := [4]float64{x - g.W/2, y - g.H/2, g.W, g.H}
	rect := fmt.Sprintf(`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="4" ry="4" `, r[0], r[1], r[2], r[3])
	anchor := fmt.Sprintf(`<text x="%.2f" y="%.2f" `, x, y)
	pair := regexp.MustCompile(regexp.QuoteMeta(rect) + `[^>]+/>` + regexp.QuoteMeta(anchor) + `[^>]+>` + regexp.QuoteMeta(html.EscapeString(c.Label)) + `</text>`)
	if len(pair.FindAllStringIndex(svg, 2)) != 1 {
		return nil
	}
	return &iso.ConnectorLabel{Text: c.Label, Rect: r, Anchor: [2]float64{x, y}}
}
