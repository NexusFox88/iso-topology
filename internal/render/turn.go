package render

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/motion"
	"github.com/NexusFox88/iso-topology/internal/svgdoc"
)

// A turn is available only for unobstructed, equal-height boxes with axial
// connections. Both submitted drawings are the authority at the endpoints.
type turnBox struct {
	x, y, w, d, h                                  float64
	id, left, right, top, details, content, stroke string
}
type turnCamera struct{ a, b, c, d, z float64 }

func camera(p float64) turnCamera {
	return turnCamera{1 - p + p*math.Sqrt(3)/2, p / 2, -p * math.Sqrt(3) / 2, 1 - p/2, p}
}
func (c turnCamera) project(x, y, z float64) motion.Point {
	return motion.Point{c.a*x + c.c*y, c.b*x + c.d*y - c.z*z}
}

// Along each projected axis the centreline meets a different silhouette.
// Invert the camera's ground basis to account for the half-height at the port.
func (c turnCamera) ports(a, b turnBox, east bool) (motion.Point, motion.Point) {
	half := a.h / 2
	dz := half * c.z / (c.a*c.d - c.b*c.c)
	if east {
		dx := -c.c * dz
		return c.project(a.x+a.w+dx, a.y+a.d/2, half), c.project(b.x-dx, b.y+b.d/2, half)
	}
	dy := c.a * dz
	return c.project(a.x+a.w/2, a.y+a.d+dy, half), c.project(b.x+b.w/2, b.y-dy, half)
}

var turnContent = regexp.MustCompile(`<g data-face="top-content" transform="[^"]+">((?:<image [^>]+/>)?<text [^>]*>[^<]*</text>)</g>`)
var turnDetail = regexp.MustCompile(`<g data-face="left-details"[^>]*><g transform="[^"]*">((?:<rect [^>]+/>)+)</g>`)
var turnPaint = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func turnMaterial(p *model.CompositePart, svg string) (turnBox, bool) {
	if p == nil || p.ID == "" || p.Shape != "rectangle" || p.Offset == nil || p.Offset.WZ != 0 || p.Geom == nil || p.Geom.H <= 0 || p.Geom.H >= min(p.Geom.W, p.Geom.D) || p.Icon != "" && !strings.HasPrefix(p.Icon, "iso://glyph/") {
		return turnBox{}, false
	}
	b := turnBox{x: p.Offset.WX, y: p.Offset.WY, w: p.Geom.W, d: p.Geom.D, h: p.Geom.H, id: p.ID}
	_, raw, ok := strings.Cut(svg, `data-part-id="`+svgdoc.EscAttr(p.ID)+`"`)
	if !ok {
		return b, false
	}
	raw, _, _ = strings.Cut(raw, `data-part-id="`)
	for key, target := range map[string]*string{"left": &b.left, "right": &b.right, "top": &b.top} {
		_, part, ok := strings.Cut(raw, `<polygon data-face="`+key+`"`)
		if !ok {
			return b, false
		}
		part, _, _ = strings.Cut(part, ">")
		*target = svgdoc.ExtractAttr(part, "fill")
		b.stroke = svgdoc.ExtractAttr(part, "stroke")
		if !turnPaint.MatchString(*target) || !turnPaint.MatchString(b.stroke) {
			return b, false
		}
	}
	match := turnContent.FindStringSubmatch(raw)
	if match == nil {
		return b, false
	}
	b.content = match[1]
	if m := turnDetail.FindStringSubmatch(raw); m != nil {
		b.details = m[1]
	}
	return b, true
}

type turnLink struct {
	a, b  turnBox
	east  bool
	color string
	width float64
}

func turnEndpoints(svg string, edges []*model.Connector, links []turnLink, c turnCamera) bool {
	m, err := InspectMotion(svg, edges)
	if err != nil || len(m.Routes) != len(edges) {
		return false
	}
	open, _, _ := strings.Cut(svg, ">")
	tx, _ := strconv.ParseFloat(svgdoc.ExtractAttr(open, "data-scene-tx"), 64)
	ty, _ := strconv.ParseFloat(svgdoc.ExtractAttr(open, "data-scene-ty"), 64)
	for _, r := range m.Routes {
		link := links[r.Index]
		a, b := c.ports(link.a, link.b, link.east)
		for i, point := range []motion.Point{r.Points[0], r.Points[len(r.Points)-1]} {
			target := []motion.Point{a, b}[i]
			if math.Hypot(point[0]-tx-target[0], point[1]-ty-target[1]) > .08 {
				return false
			}
		}
		if math.Abs(r.Length-math.Hypot(b[0]-a[0], b[1]-a[1])) > .08 {
			return false
		}
	}
	return true
}

func turnShapes(doc *model.Document, top, iso string) ([]turnBox, []turnLink, bool) {
	n := doc.Scene()
	if n == nil || len(n.Parts) < 2 || len(n.Parts) > 16 || len(n.Connectors) > 20 {
		return nil, nil, false
	}
	byID := map[string]turnBox{}
	var boxes []turnBox
	for _, part := range n.Parts {
		b, ok := turnMaterial(part, iso)
		if !ok || len(boxes) > 0 && boxes[0].h != b.h {
			return nil, nil, false
		}
		for _, o := range boxes {
			if b.x < o.x+o.w+b.h && o.x < b.x+b.w+b.h && b.y < o.y+o.d+b.h && o.y < b.y+b.d+b.h {
				return nil, nil, false
			}
		}
		boxes = append(boxes, b)
		byID[b.id] = b
	}
	var links []turnLink
	for _, e := range n.Connectors {
		from, port, _ := strings.Cut(e.From, ".")
		to, target, _ := strings.Cut(e.To, ".")
		a, b := byID[from], byID[to]
		east := port == "port-right" && target == "port-left" && a.y+a.d/2 == b.y+b.d/2 && a.x+a.w < b.x
		south := port == "port-front" && target == "port-back" && a.x+a.w/2 == b.x+b.w/2 && a.y+a.d < b.y
		if a.id == "" || b.id == "" || !east && !south || e.Label != "" || e.Arrow != "triangle" || e.Stroke == nil || e.Stroke.Width == nil || e.Stroke.Dash != "" || !turnPaint.MatchString(e.Stroke.Color) {
			return nil, nil, false
		}
		for _, o := range boxes {
			if o.id == a.id || o.id == b.id {
				continue
			}
			if east && o.x < b.x && o.x+o.w > a.x+a.w && o.y < a.y+a.d/2+a.h && o.y+o.d > a.y+a.d/2-a.h ||
				south && o.y < b.y && o.y+o.d > a.y+a.d && o.x < a.x+a.w/2+a.h && o.x+o.w > a.x+a.w/2-a.h {
				return nil, nil, false
			}
		}
		links = append(links, turnLink{a, b, east, e.Stroke.Color, *e.Stroke.Width})
	}
	return boxes, links, turnEndpoints(top, n.Connectors, links, camera(0)) && turnEndpoints(iso, n.Connectors, links, camera(1))
}

func turnPoint(p motion.Point) string { return number(p[0]) + "," + number(p[1]) }
func turnFrame(boxes []turnBox, links []turnLink, c turnCamera, nodes map[string]bool, edges map[int]bool) string {
	var w strings.Builder
	opacity := func(visible bool) string {
		if len(edges) > 0 && !visible {
			return "0.24"
		}
		return "1"
	}
	for i, e := range links {
		s, t := c.ports(e.a, e.b, e.east)
		u, v := t[0]-s[0], t[1]-s[1]
		r := math.Hypot(u, v)
		u, v = u/r*e.width, v/r*e.width
		x, y := t[0]-3*u, t[1]-3*v
		fmt.Fprintf(&w, `<g opacity="%s"><path data-connector="%d" d="M%s L%s" fill="none" stroke="%s" stroke-width="%s"/><polygon points="%s %s %s" fill="%s"/></g>`, opacity(edges[i]), i, turnPoint(s), turnPoint(t), e.color, number(e.width), turnPoint(t), turnPoint(motion.Point{x - v, y + u}), turnPoint(motion.Point{x + v, y - u}), e.color)
	}
	var x0, y0, x1, y1 = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, b := range boxes {
		project := func(x, y, z float64) motion.Point {
			p := c.project(b.x+x, b.y+y, z)
			x0, y0, x1, y1 = math.Min(x0, p[0]), math.Min(y0, p[1]), math.Max(x1, p[0]), math.Max(y1, p[1])
			return p
		}
		a, r, f, l := project(0, 0, b.h), project(b.w, 0, b.h), project(b.w, b.d, b.h), project(0, b.d, b.h)
		bl, bf, br := project(0, b.d, 0), project(b.w, b.d, 0), project(b.w, 0, 0)
		fmt.Fprintf(&w, `<g data-part-id="%s" opacity="%s">`, svgdoc.EscAttr(b.id), opacity(nodes[b.id]))
		face := func(name, paint string, pts ...motion.Point) {
			fmt.Fprintf(&w, `<polygon data-face="%s" fill="%s" stroke="%s" stroke-width="2" stroke-linejoin="round" points="`, name, paint, b.stroke)
			for _, p := range pts {
				w.WriteString(turnPoint(p) + " ")
			}
			w.WriteString(`"/>`)
		}
		face("left", b.left, l, f, bf, bl)
		face("right", b.right, f, r, br, bf)
		face("top", b.top, a, r, f, l)
		fmt.Fprintf(&w, `<g transform="matrix(%f %f 0 %f %f %f)">%s</g><g transform="matrix(%f %f %f %f %f %f)">%s</g></g>`, c.a, c.b, c.z, l[0], l[1], b.details, c.a, c.b, c.c, c.d, a[0], a[1], b.content)
	}
	return fmt.Sprintf(`<svg viewBox="%.3f %.3f %.3f %.3f" width="1600" height="960" overflow="hidden">%s</svg>`, x0-50-24*c.z, y0-50-24*c.z, x1-x0+100+60*c.z, y1-y0+100+60*c.z, w.String())
}

// TurnSVG keeps the exact drawings at both ends. Unsupported diagrams use
// the same locator with two static stops and never get an invented tween.
func TurnSVG(doc *model.Document, top, iso string, nodes map[string]bool, edges map[int]bool) (string, bool, error) {
	for _, svg := range []string{top, iso} {
		if _, err := InspectMotion(svg, doc.Scene().Connectors); err != nil {
			return "", false, err
		}
	}
	boxes, links, ok := turnShapes(doc, top, iso)
	open, _, _ := strings.Cut(iso, ">")
	paper := "#fff"
	if bg := canvasRect.FindString(iso[len(open)+1:]); bg != "" {
		paper = svgdoc.ExtractAttr(bg, "fill")
	}
	var frames []WorldFrame
	add := func(ms int, svg string) {
		body := fmt.Sprintf(`<svg viewBox="0 0 1600 960" data-scene-tx="0" data-scene-ty="0"><rect data-layer="canvas-bg" width="1600" height="960" fill="%s"/>%s</svg>`, svgdoc.EscAttr(paper), svg)
		frames = append(frames, WorldFrame{At: ms, SVG: body})
	}
	nested := func(svg string) string {
		head, body, _ := strings.Cut(svg, ">")
		return fmt.Sprintf(`<svg viewBox="%s" width="1600" height="960" font-family="Inter,system-ui,sans-serif">%s`, svgdoc.EscAttr(svgdoc.ExtractAttr(head, "viewBox")), body)
	}
	add(0, nested(top))
	if ok {
		for i := 1; i < 30; i++ {
			p := float64(i) / 30
			add(i*32, turnFrame(boxes, links, camera(p*p*(3-2*p)), nodes, edges))
		}
	}
	add(960, nested(iso))
	b, err := NewStoryboard(frames)
	if err != nil {
		return "", false, err
	}
	t := motion.Timeline{Title: "Top view to isometric", Summary: "The same objects and connections in both projections.", Duration: 1000, Repeat: 1}
	return b.frame(t, motionClock{duration: t.Duration, repeat: "1", frame: -1}), ok, nil
}
