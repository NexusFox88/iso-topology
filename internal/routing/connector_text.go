package routing

import (
	"math"
	"slices"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/typography"
)

// ConnectorTypography is available only when the complete label binds to an
// embedded font. Placement describes clearance against the declared envelopes,
// not visibility of every scene pixel or global placement optimality.
type ConnectorTypography struct {
	FontFamily string                       `json:"font_family"`
	FontWeight string                       `json:"font_weight"`
	FontSize   float64                      `json:"font_size"`
	FontHash   string                       `json:"font_hash"`
	Lines      []typography.ScreenLabelLine `json:"lines"`
	Placement  string                       `json:"placement"` // clear-within-scope | blocked
	Scope      string                       `json:"scope"`
	Conflicts  []ConnectorLabelConflict     `json:"conflicts,omitempty"`
}

// ConnectorLabelRecord identifies a measured label in either projection. The
// Index is the scene's connector index; it is not a persistent authored ID.
type ConnectorLabelRecord struct {
	ConnectorIndex int            `json:"connector_index"`
	Label          ConnectorLabel `json:"label"`
}

type ConnectorTextRequest struct {
	Index  int
	C      *model.Connector
	Block  typography.ScreenTextBlock
	Points [][2]float64
	Curved bool
	Drawn  *ConnectorDrawing
}

type ConnectorTextObstacle struct {
	Owner int // -1: always avoid, including this connector's arrow
	Rect  geometry.ScreenRect
}

func ConnectorFont(c *model.Connector) (family, weight string) {
	family, weight = c.LabelFontFamily, c.LabelFontWeight
	if family == "" {
		family = "Inter, sans-serif"
	}
	if weight == "" {
		weight = "600"
	}
	return
}

func LayoutConnectorText(c *model.Connector, defaultSize float64) typography.ScreenTextBlock {
	family, weight := ConnectorFont(c)
	size := c.LabelFontSize
	if size <= 0 {
		size = defaultSize
	}
	b := typography.LayoutScreenText(c.Label, family, weight, size)
	if b.Font != nil {
		// Connector pills use 6 horizontal / 4 vertical units of padding.
		b.Width -= 4
		b.Height -= 2
		for i := range b.Lines {
			b.Lines[i].Baseline--
		}
	}
	return b
}

// ConnectorTextPosition searches all continuous route intervals. Each segment
// is split at roots against expanded AABBs and convex stroke envelopes. A tiny
// expansion accounts for final SVG rounding; the submitted box is checked
// again. For a quadratic, t=.5 is the preference (not an arc-length claim).
// A polyline prefers its length midpoint. There is no arbitrary candidate cap.
func ConnectorTextPosition(points [][2]float64, curved bool, w, h float64, obstacles []geometry.ScreenRect, strokes ...ConnectorTextStroke) (float64, float64, bool) {
	return ConnectorTextPositionWithInteriors(points, curved, w, h, obstacles, strokes, nil)
}

// Filled faces supplement their swept boundary strokes. Boundary checks alone
// would incorrectly accept a pill wholly inside a large face.
func ConnectorTextPositionWithInteriors(points [][2]float64, curved bool, w, h float64, obstacles []geometry.ScreenRect, strokes []ConnectorTextStroke, interiors geometry.ScreenRegion) (float64, float64, bool) {
	if len(points) < 2 {
		return 0, 0, false
	}
	// Width and height are fixed for this search. Keep SVG's exact decimal
	// rounding, but do not format/parse them again for every candidate.
	width, height := geometry.SvgCoord(w), geometry.SvgCoord(h)
	box := func(x, y float64) geometry.ScreenRect {
		rx, ry := geometry.SvgCoord(x-w/2), geometry.SvgCoord(y-h/2)
		return geometry.ScreenRect{X0: rx, Y0: ry, X1: rx + width, Y1: ry + height}
	}
	var forbidden, interior [][][2]float64
	total := 1.0
	if !curved {
		total = geometry.PlanLen(points)
	}
	best := math.Inf(1)
	bx, by := points[0][0], points[0][1]
	if curved {
		bx = .25*points[0][0] + .5*points[1][0] + .25*points[2][0]
		by = .25*points[0][1] + .5*points[1][1] + .25*points[2][1]
	} else {
		bx, by = geometry.PlanMid(points)
	}
	search := func(ax, bx0, cx, ay, by0, cy, walked, length float64) {
		at := func(t float64) (float64, float64) { return (ax*t+bx0)*t + cx, (ay*t+by0)*t + cy }
		preferred := .5
		if length > 0 {
			preferred = (total/2 - walked) / length
		}
		if best == 0 {
			return // no later segment can strictly improve the existing result
		}
		if forbidden == nil && len(strokes) != 0 {
			forbidden = make([][][2]float64, 0, len(strokes))
			polygons := make([][2]float64, 0, 8*len(strokes))
			for _, stroke := range strokes {
				start := len(polygons)
				polygons = stroke.AppendForbidden(polygons, w, h)
				forbidden = append(forbidden, polygons[start:len(polygons)])
			}
		}
		cuts := []float64{0, 1}
		root := func(a, b, c float64) { cuts = connectorTextRoots(cuts, a, b, c) }
		for _, o := range obstacles {
			root(ax, bx0, cx-(o.X0-w/2-6.03))
			root(ax, bx0, cx-(o.X1+w/2+6.03))
			root(ay, by0, cy-(o.Y0-h/2-6.03))
			root(ay, by0, cy-(o.Y1+h/2+6.03))
		}
		for _, polygon := range forbidden {
			cuts = connectorTextPolygonRoots(cuts, polygon, ax, bx0, cx, ay, by0, cy)
		}
		slices.Sort(cuts)
		cuts = slices.Compact(cuts)
		// Small scans are cheaper than building an index, especially the
		// rectangle-only compatibility pass run for every measured label.
		// Both strategies keep the same candidates and strict tie rule.
		// Node-heavy scenes below this size tend to reject on inexpensive
		// rectangles before reaching any stroke. Whole-render benchmarks
		// favor direct scans there, despite the dense stroke-only speedup.
		if len(obstacles)+len(strokes) <= 64 || len(obstacles) > 0 && len(obstacles) <= 512 && len(strokes) <= 128 {
			for i := 1; i < len(cuts); i++ {
				t := math.Max(cuts[i-1], math.Min(cuts[i], preferred))
				distance := math.Abs(walked + length*t - total/2)
				if !(distance < best) {
					continue
				}
				x, y := at(t)
				r := box(x, y)
				if !geometry.Collides(r, obstacles) && !ConnectorTextStrokeHits(r, strokes) && !ConnectorTextInteriorHits(r, interiors) {
					best, bx, by = distance, x, y
				}
			}
			return
		}
		// Transform the sorted cuts in place. Writes stay behind the next
		// unread cut, so this needs no second candidate-sized allocation.
		candidates := cuts[:0]
		for i := 1; i < len(cuts); i++ {
			t := math.Max(cuts[i-1], math.Min(cuts[i], preferred))
			distance := math.Abs(walked + length*t - total/2)
			if distance < best {
				candidates = append(candidates, t)
			}
		}
		if len(candidates) == 0 {
			return
		}
		sortConnectorTextCandidates(candidates, walked, length, total/2)
		first := candidates[0]
		x, y := at(first)
		witness, work := connectorTextCollisionWorkInRegions(box(x, y), obstacles, strokes, interiors)
		if witness < 0 {
			best, bx, by = math.Abs(walked+length*first-total/2), x, y
			return
		}
		var spans []ConnectorTextBlockedSpan
		indexed := false
		budget := 8 * (len(obstacles) + len(strokes))
		for _, candidate := range candidates[1:] {
			if candidate == first {
				continue // already tested against the complete obstacle set
			}
			if !indexed && work >= budget {
				// Only sustained expensive scans build the index. Easy early
				// collisions retain the low setup cost of direct evaluation.
				spans = make([]ConnectorTextBlockedSpan, 0, len(obstacles)+len(strokes))
				for i, o := range obstacles {
					left, right := o.X0-w/2-5.97, o.X1+w/2+5.97
					top, bottom := o.Y0-h/2-5.97, o.Y1+h/2+5.97
					poly := [4][2]float64{{left, top}, {right, top}, {right, bottom}, {left, bottom}}
					spans = ConnectorTextBlockedIntervals(spans, poly[:], i, ax, bx0, cx, ay, by0, cy)
				}
				if interior == nil && len(strokes) != 0 {
					interior = make([][][2]float64, 0, len(strokes))
					polygons := make([][2]float64, 0, 8*len(strokes))
					for _, stroke := range strokes {
						start := len(polygons)
						polygons = stroke.AppendForbidden(polygons, w-.12, h-.12)
						interior = append(interior, polygons[start:len(polygons)])
					}
				}
				for i, polygon := range interior {
					spans = ConnectorTextBlockedIntervals(spans, polygon, len(obstacles)+i, ax, bx0, cx, ay, by0, cy)
				}
				IndexConnectorTextSpans(spans)
				indexed = true
			}
			x, y := at(candidate)
			r := box(x, y)
			if witness, ok := ConnectorTextSpanWitness(spans, candidate); ok {
				if witness < len(obstacles) {
					if geometry.Collides(r, obstacles[witness:witness+1]) {
						continue
					}
				} else if i := witness - len(obstacles); ConnectorTextStrokeHits(r, strokes[i:i+1]) {
					continue
				}
			}
			// Acceptance always uses the original full predicates. An imprecise
			// Index can cost time but cannot introduce or conceal a collision.
			witness, checked := connectorTextCollisionWorkInRegions(r, obstacles, strokes, interiors)
			work += checked
			if witness >= 0 {
				continue
			}
			best, bx, by = math.Abs(walked+length*candidate-total/2), x, y
			break // nearest safe candidate, with the historic tie order
		}
	}
	if curved && len(points) == 3 {
		p, q, r := points[0], points[1], points[2]
		search(p[0]-2*q[0]+r[0], 2*(q[0]-p[0]), p[0], p[1]-2*q[1]+r[1], 2*(q[1]-p[1]), p[1], 0, 1)
	} else {
		walked := 0.0
		for i := 1; i < len(points); i++ {
			p, q := points[i-1], points[i]
			length := math.Hypot(q[0]-p[0], q[1]-p[1])
			search(0, q[0]-p[0], p[0], 0, q[1]-p[1], p[1], walked, length)
			walked += length
		}
	}
	return bx, by, !math.IsInf(best, 1)
}

func ConnectorLabelRect(l ConnectorLabel) geometry.ScreenRect {
	return geometry.ScreenRect{X0: l.Rect[0], Y0: l.Rect[1], X1: l.Rect[0] + l.Rect[2], Y1: l.Rect[1] + l.Rect[3]}
}
