package render

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/motion"
	"github.com/NexusFox88/iso-topology/internal/svgdoc"
)

type motionElement struct {
	end   int
	shape string
	clip  string
}
type MotionDrawing struct {
	arrows  map[string]int
	board   *Storyboard
	SVG     string
	Nodes   map[string]bool
	Routes  []motion.Route
	faces   map[string]map[string]motionElement
	strokes map[int]motionElement
}

// Bind overlays at the original paint positions. This preserves foreground
// occlusion, parent transforms, labels and the original connector overlay.
func InspectMotion(svg string, edges []*model.Connector) (MotionDrawing, error) {
	m := MotionDrawing{SVG: svg, Nodes: map[string]bool{}, faces: map[string]map[string]motionElement{}, strokes: map[int]motionElement{}}
	dec := xml.NewDecoder(strings.NewReader(svg))
	stack := []string{""}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return m, err
		}
		if _, end := tok.(xml.EndElement); end {
			stack = stack[:len(stack)-1]
			continue
		}
		el, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		name := el.Name.Local
		if name == "script" || name == "foreignObject" || strings.HasPrefix(name, "animate") || name == "set" {
			return m, fmt.Errorf("motion requires a static SVG")
		}
		attrs := map[string]string{}
		for _, a := range el.Attr {
			key := a.Name.Local
			if strings.HasPrefix(strings.ToLower(key), "on") || (key == "href" && !strings.HasPrefix(a.Value, "#") && !strings.HasPrefix(a.Value, "data:image/")) {
				return m, fmt.Errorf("motion requires embedded assets and no event handlers")
			}
			attrs[key] = a.Value
		}
		id := stack[len(stack)-1]
		if own := attrs["data-part-id"]; own != "" {
			id = own
			m.Nodes[own] = true
			if m.faces[own] == nil {
				m.faces[own] = map[string]motionElement{}
			}
		}
		stack = append(stack, id)
		end := int(dec.InputOffset())
		if end < 2 || svg[end-2:end] != "/>" {
			continue
		}
		if key, exists := attrs["data-connector"]; exists && name == "path" {
			i, err := strconv.Atoi(key)
			if err != nil || i < 0 || i >= len(edges) {
				return m, fmt.Errorf("invalid submitted connector %q", key)
			}
			if _, dup := m.strokes[i]; dup {
				return m, fmt.Errorf("connector %d has split paint fragments", i)
			}
			points, err := submittedPath(attrs["d"])
			if err != nil {
				return m, fmt.Errorf("connector %d: %w", i, err)
			}
			r := motion.Route{Index: i, From: edges[i].From, To: edges[i].To, Points: points}
			r.Measure()
			m.Routes = append(m.Routes, r)
			m.strokes[i] = motionElement{end, attrs["d"], attrs["clip-path"]}
		}
		if id == "" {
			continue
		}
		face := attrs["data-face"]
		if face == "side-left" || face == "side-right" {
			face = strings.TrimPrefix(face, "side-")
		}
		if face == "" && name == "rect" && attrs["fill"] != "none" && attrs["fill"] != "" {
			face = "plan-rect"
		}
		if face == "" || face == "wrap" {
			continue
		}
		if _, seen := m.faces[id][face]; seen {
			continue
		}
		switch name {
		case "rect", "ellipse", "circle", "path", "polygon":
		default:
			continue
		}
		var shape strings.Builder
		shape.WriteString("<" + name)
		for _, key := range []string{"x", "y", "rx", "ry", "cx", "cy", "r", "width", "height", "d", "points", "transform", "clip-path"} {
			if v := attrs[key]; v != "" {
				fmt.Fprintf(&shape, ` %s="%s"`, key, svgdoc.EscAttr(v))
			}
		}
		m.faces[id][face] = motionElement{end: end, shape: shape.String()}
	}
	for _, faces := range m.faces {
		if faces["top"].end == 0 && faces["plan-rect"].end != 0 {
			faces["top"] = faces["plan-rect"]
		}
	}
	return m, nil
}

// The renderer emits absolute M/L and Q commands. Sample quadratic portions
// adaptively for length and fixed-time exports. Never bridge a subpath gap.
func submittedPath(d string) ([]motion.Point, error) {
	fields := strings.Fields(strings.NewReplacer(",", " ", "M", " M ", "L", " L ", "Q", " Q ").Replace(d))
	var points []motion.Point
	next := func() (motion.Point, error) {
		var p motion.Point
		for i := range p {
			if len(fields) == 0 {
				return p, fmt.Errorf("incomplete point")
			}
			x, err := strconv.ParseFloat(fields[0], 64)
			if err != nil || math.IsNaN(x) || math.IsInf(x, 0) {
				return p, fmt.Errorf("invalid coordinate")
			}
			p[i] = x
			fields = fields[1:]
		}
		return p, nil
	}
	for len(fields) > 0 {
		cmd := fields[0]
		fields = fields[1:]
		if (len(points) == 0) != (cmd == "M") {
			return nil, fmt.Errorf("disconnected stroke")
		}
		v, err := next()
		if err != nil {
			return nil, err
		}
		switch cmd {
		case "M", "L":
			points = append(points, v)
		case "Q":
			z, err := next()
			if err != nil {
				return nil, err
			}
			a := points[len(points)-1]
			n := max(8, min(512, int(math.Ceil(math.Sqrt(10*math.Hypot(a[0]-2*v[0]+z[0], a[1]-2*v[1]+z[1]))))))
			for j := 1; j <= n; j++ {
				f := float64(j) / float64(n)
				g := 1 - f
				points = append(points, motion.Point{g*g*a[0] + 2*g*f*v[0] + f*f*z[0], g*g*a[1] + 2*g*f*v[1] + f*f*z[1]})
			}
		default:
			return nil, fmt.Errorf("unsupported path command %s", cmd)
		}
	}
	return points, nil
}
