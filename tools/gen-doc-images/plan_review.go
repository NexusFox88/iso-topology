package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/svgdoc"
)

var planStroke = regexp.MustCompile(`<path\b[^>]*marker-end="url\(#planarrow\)"[^>]*/>`)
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
	return svg, routes, nil
}

func planStrokePattern(svg string, index int) (*regexp.Regexp, error) {
	tags := planStroke.FindAllString(svg, -1)
	if index < 0 || index >= len(tags) {
		return nil, fmt.Errorf("missing plan connector %d", index)
	}
	return regexp.Compile(regexp.QuoteMeta(tags[index]))
}

// The marker is shared by all edges, so remove its reference on ONE edge to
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
	// markerWidth=9, markerHeight=9 in stroke units, refX=8.5/10.
	r := 10 * w
	window := [][2]float64{{q[0] + dx*r, q[1] + dy*r}, {q[0] - dx*r - dy*r, q[1] - dy*r + dx*r}, {q[0] - dx*r + dy*r, q[1] - dy*r - dx*r}}
	without := strings.Replace(svg, tag, strings.Replace(tag, ` marker-end="url(#planarrow)"`, "", 1), 1)
	return without, window, nil
}
