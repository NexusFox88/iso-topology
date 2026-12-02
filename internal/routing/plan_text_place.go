package routing

import (
	"math"
	"sort"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	"github.com/MarkovWangRR/iso-topology/internal/quality"
	"github.com/MarkovWangRR/iso-topology/internal/style"
	"github.com/mazznoer/csscolorparser"
)

// PlanLabelPlacement describes clearance within a declared geometric scope.
// It is separate from fitting inside the owner budget. Conflicts are populated
// by detailed reports; absent conflicts in an ordinary preview are not proof.
type PlanLabelPlacement struct {
	Status         string              `json:"status"`
	Scope          string              `json:"scope"`
	Offset         [2]float64          `json:"offset"`
	RetainedReason string              `json:"retained_reason,omitempty"`
	Conflicts      []PlanLabelConflict `json:"conflicts,omitempty"`
}

type PlanLabelConflict struct {
	Kind               string  `json:"kind"` // body | title | route | arrow | label
	PartID             string  `json:"part_id,omitempty"`
	PartIndex          *int    `json:"part_index,omitempty"`
	ConnectorIndex     *int    `json:"connector_index,omitempty"`
	ClearanceShortfall float64 `json:"clearance_shortfall"`
}

type PlanTitleObstacle struct {
	Kind        string
	Index       int
	Box         geometry.ScreenRect
	Stroke      *ConnectorTextStroke
	MaskByOwner bool
}

const planTitlePlacementScope = "later-body-aabb,paint-order-masked-title-ink-aabb,own-opaque-core-masked-route-envelope,arrow-aabb,pill-aabb"

// The rounded footprint certainly fills this core. Only fully opaque paint
// can suppress route ink; transparent and unknown CSS fills never prove it.
func planOpaqueCore(r geometry.PlanRect, ox, oy float64) (geometry.ScreenRect, bool) {
	c, err := csscolorparser.Parse(r.Fill)
	if r.Boundary || err != nil || c.A < 1 || r.W < 12 || r.D < 12 {
		return geometry.ScreenRect{}, false
	}
	x, y := geometry.SvgCoord(r.X+ox), geometry.SvgCoord(r.Y+oy)
	return geometry.ScreenRect{X0: x + 6, Y0: y + 6, X1: x + geometry.SvgCoord(r.W) - 6, Y1: y + geometry.SvgCoord(r.D) - 6}, true
}

func planLater(a, b geometry.PlanRect, ai, bi int) bool {
	if a.Container != b.Container {
		return a.Container
	}
	return bi > ai
}

func planSubtractCore(b, core geometry.ScreenRect, opaque bool) []geometry.ScreenRect {
	if !opaque {
		return []geometry.ScreenRect{b}
	}
	x0, y0 := math.Max(b.X0, core.X0), math.Max(b.Y0, core.Y0)
	x1, y1 := math.Min(b.X1, core.X1), math.Min(b.Y1, core.Y1)
	if x0 >= x1 || y0 >= y1 {
		return []geometry.ScreenRect{b}
	}
	var out []geometry.ScreenRect
	for _, r := range []geometry.ScreenRect{{X0: b.X0, Y0: b.Y0, X1: b.X1, Y1: y0}, {X0: b.X0, Y0: y1, X1: b.X1, Y1: b.Y1}, {X0: b.X0, Y0: y0, X1: x0, Y1: y1}, {X0: x1, Y0: y0, X1: b.X1, Y1: y1}} {
		if r.X0 < r.X1 && r.Y0 < r.Y1 {
			out = append(out, r)
		}
	}
	return out
}

func PlanTitleObstacles(index int, rects []geometry.PlanRect, texts []PlanTextLayout, static []PlanTitleObstacle, ox, oy float64) []PlanTitleObstacle {
	out := make([]PlanTitleObstacle, len(static), len(static)+len(rects)*3)
	copy(out, static)
	for i := range out {
		if out[i].Kind == "route" || out[i].Kind == "arrow" {
			out[i].MaskByOwner = !rects[index].Container
		}
	}
	for j, r := range rects {
		if j == index {
			continue
		}
		if planLater(rects[index], r, index, j) {
			x, y, w, d := geometry.SvgCoord(r.X+ox), geometry.SvgCoord(r.Y+oy), geometry.SvgCoord(r.W), geometry.SvgCoord(r.D)
			box := geometry.ScreenRect{X0: x, Y0: y, X1: x + w, Y1: y + d}
			if r.Boundary {
				// Dashed outline gaps are conservatively filled; its interior is
				// still empty, so a boundary cannot become a solid occluder.
				for _, b := range []geometry.ScreenRect{{X0: x, Y0: y, X1: x + w, Y1: y}, {X0: x, Y0: y + d, X1: x + w, Y1: y + d}, {X0: x, Y0: y, X1: x, Y1: y + d}, {X0: x + w, Y0: y, X1: x + w, Y1: y + d}} {
					out = append(out, PlanTitleObstacle{Kind: "body", Index: j, Box: b.Inflate(style.PlanLineW(r) / 2)})
				}
			} else {
				out = append(out, PlanTitleObstacle{Kind: "body", Index: j, Box: box.Inflate(style.PlanLineW(r) / 2)})
			}
		}
		for _, b := range texts[j].InkRects() {
			out = append(out, PlanTitleObstacle{Kind: "title", Index: j, Box: b, MaskByOwner: planLater(r, rects[index], j, index)})
		}
	}
	return out
}

func planTitleShortfall(ink geometry.ScreenRect, o PlanTitleObstacle, core geometry.ScreenRect, opaque bool) float64 {
	pieces := []geometry.ScreenRect{ink}
	if o.MaskByOwner {
		pieces = planSubtractCore(ink, core, opaque)
	}
	depth := 0.
	for _, b := range pieces {
		v := 0.
		if o.Stroke != nil {
			v = ConnectorTextStrokeShortfall(b, *o.Stroke)
		} else {
			v = ConnectorTextRectShortfall(b, o.Box)
		}
		depth = math.Max(depth, v)
	}
	return depth
}

// A negative work budget means observation, not a bounded candidate query.
func planTitleClear(p PlanTextLayout, obstacles []PlanTitleObstacle, core geometry.ScreenRect, opaque bool, work *int) bool {
	for _, b := range p.InkRects() {
		for _, o := range obstacles {
			if *work == 0 {
				return false
			}
			if *work > 0 {
				*work--
			}
			if planTitleShortfall(b, o, core, opaque) > 0 {
				return false
			}
		}
	}
	return true
}

func planShiftTitle(p PlanTextLayout, dx, dy float64) PlanTextLayout {
	q := p
	q.Ink = nil
	q.Record.Lines = append([]PlanLabelLine(nil), p.Record.Lines...)
	for i := range q.Record.Lines {
		l := &q.Record.Lines[i]
		x, y := geometry.SvgCoord(l.X+dx), geometry.SvgCoord(l.Baseline+dy)
		if l.InkBounds != nil {
			b := *l.InkBounds
			b.X += x - l.X
			b.Y += y - l.Baseline
			l.InkBounds = &b
		}
		l.X, l.Baseline = x, y
	}
	q.Ink = q.InkRects()
	return q
}

func planTitleCandidates(p PlanTextLayout, obs []PlanTitleObstacle) [][2]float64 {
	ink := p.InkRects()
	if len(ink) == 0 {
		return nil
	}
	b := ink[0]
	for _, r := range ink[1:] {
		b.X0 = math.Min(b.X0, r.X0)
		b.Y0 = math.Min(b.Y0, r.Y0)
		b.X1 = math.Max(b.X1, r.X1)
		b.Y1 = math.Max(b.Y1, r.Y1)
	}
	budget := p.Record.Budget
	minX, maxX := budget.X-b.X0, budget.X+budget.Width-b.X1
	minY, maxY := budget.Y-b.Y0, budget.Y+budget.Height-b.Y1
	xs, ys := []float64{0, minX, maxX}, []float64{0, minY, maxY}
	for _, o := range obs {
		r := o.Box
		if o.Stroke != nil {
			s := o.Stroke
			r = geometry.ScreenRect{X0: math.Min(s.A[0], s.B[0]), Y0: math.Min(s.A[1], s.B[1]), X1: math.Max(s.A[0], s.B[0]), Y1: math.Max(s.A[1], s.B[1])}.Inflate(s.Radius)
		}
		for _, line := range ink {
			if len(xs) >= 255 {
				break
			}
			xs = append(xs, r.X0-line.X1-6.03, r.X1-line.X0+6.03)
			ys = append(ys, r.Y0-line.Y1-6.03, r.Y1-line.Y0+6.03)
		}
		// Candidate construction is bounded independently of predicates.
		if len(xs) >= 255 {
			break
		}
	}
	axis := func(values []float64, lo, hi float64) []float64 {
		set := map[float64]bool{}
		var out []float64
		for _, v := range values {
			v = geometry.SvgCoord(v)
			if v >= lo && v <= hi && !set[v] {
				set[v] = true
				out = append(out, v)
			}
		}
		sort.Slice(out, func(i, j int) bool {
			if math.Abs(out[i]) != math.Abs(out[j]) {
				return math.Abs(out[i]) < math.Abs(out[j])
			}
			return out[i] < out[j]
		})
		if len(out) > 32 {
			out = out[:32]
		}
		return out
	}
	xs, ys = axis(xs, minX, maxX), axis(ys, minY, maxY)
	var out [][2]float64
	for _, x := range xs {
		for _, y := range ys {
			if x != 0 || y != 0 {
				out = append(out, [2]float64{x, y})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		da, db := a[0]*a[0]+a[1]*a[1], b[0]*b[0]+b[1]*b[1]
		if da != db {
			return da < db
		}
		if a[1] != b[1] {
			return a[1] < b[1]
		}
		return a[0] < b[0]
	})
	if len(out) > 512 {
		out = out[:512]
	}
	return out
}

func PlanTitleConflicts(p PlanTextLayout, obs []PlanTitleObstacle, rects []geometry.PlanRect, core geometry.ScreenRect, opaque bool) []PlanLabelConflict {
	type key struct {
		kind  string
		index int
	}
	depths := map[key]float64{}
	for _, b := range p.InkRects() {
		for _, o := range obs {
			v := planTitleShortfall(b, o, core, opaque)
			k := key{o.Kind, o.Index}
			depths[k] = math.Max(depths[k], v)
		}
	}
	var out []PlanLabelConflict
	for k, v := range depths {
		if v <= 0 {
			continue
		}
		i := k.index
		c := PlanLabelConflict{Kind: k.kind, ClearanceShortfall: v}
		if k.kind == "body" || k.kind == "title" {
			c.PartID = rects[i].Id
			c.PartIndex = &i
		} else {
			c.ConnectorIndex = &i
		}
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		if a.PartIndex != nil {
			return *a.PartIndex < *b.PartIndex
		}
		return *a.ConnectorIndex < *b.ConnectorIndex
	})
	return out
}

// Reposition only obstructed titles. Bodies, routes, all pills and previously
// Clear titles are fixed. Each move clears every known counterpart and remains
// inside its own budget. Unknown text disables moves, not truthful observation.
func RefinePlanTitles(rects []geometry.PlanRect, texts []PlanTextLayout, static []PlanTitleObstacle, ox, oy float64, uncertain, details bool) bool {
	return RefinePlanTitlesWithBudget(rects, texts, static, ox, oy, uncertain, details, 65536)
}

func RefinePlanTitlesWithBudget(rects []geometry.PlanRect, texts []PlanTextLayout, static []PlanTitleObstacle, ox, oy float64, uncertain, details bool, work int) bool {
	for i, r := range rects {
		if r.Label != "" && texts[i].Font == nil {
			uncertain = true
		}
	}
	moved := false
	for i := range texts {
		p := texts[i]
		if p.Font == nil {
			continue
		}
		core, opaque := planOpaqueCore(rects[i], ox, oy)
		obs := PlanTitleObstacles(i, rects, texts, static, ox, oy)
		unlimited := -1
		if planTitleClear(p, obs, core, opaque, &unlimited) {
			texts[i].Record.Placement = &PlanLabelPlacement{Status: "clear-within-scope", Scope: planTitlePlacementScope}
			continue
		}
		reason := "no-safe-candidate"
		if uncertain {
			reason = "unmeasured-text"
		} else if p.Record.Status != "within-budget" {
			reason = "infeasible-budget"
		} else {
			for _, delta := range planTitleCandidates(p, obs) {
				if work <= 0 {
					reason = "search-budget"
					break
				}
				q := planShiftTitle(p, delta[0], delta[1])
				fits := true
				b := q.Record.Budget
				for _, r := range q.InkRects() {
					if r.X0 < b.X || r.Y0 < b.Y || r.X1 > b.X+b.Width || r.Y1 > b.Y+b.Height {
						fits = false
						break
					}
				}
				if fits && planTitleClear(q, obs, core, opaque, &work) {
					q.Record.Placement = &PlanLabelPlacement{Offset: delta, Status: "clear-within-scope", Scope: planTitlePlacementScope}
					texts[i] = q
					moved = true
					reason = ""
					break
				}
			}
		}
		if reason != "" {
			texts[i].Record.Placement = &PlanLabelPlacement{RetainedReason: reason}
		}
	}
	// Observe final state: a neighbour's accepted move may also clear a title
	// that was blocked earlier. No stale certificate survives the last move.
	for i := range texts {
		p := &texts[i]
		if p.Font == nil {
			continue
		}
		if p.Record.Placement == nil {
			p.Record.Placement = &PlanLabelPlacement{}
		}
		// Every accepted move clears every peer, preserving existing clear
		// certificates. Only unresolved titles need a final neighbour scan.
		if p.Record.Placement.Status == "clear-within-scope" {
			continue
		}
		v := p.Record.Placement
		v.Scope = planTitlePlacementScope
		v.Status = "clear-within-scope"
		core, opaque := planOpaqueCore(rects[i], ox, oy)
		obs := PlanTitleObstacles(i, rects, texts, static, ox, oy)
		unlimited := -1
		if !planTitleClear(*p, obs, core, opaque, &unlimited) {
			v.Status = "blocked"
			if details {
				v.Conflicts = PlanTitleConflicts(*p, obs, rects, core, opaque)
			}
		} else {
			v.RetainedReason = ""
		}
	}
	return moved
}

func AddPlanTitlePlacementDefects(d quality.VisualDefects, texts []PlanTextLayout) {
	for _, p := range texts {
		v := p.Record.Placement
		if v == nil || v.Status != "blocked" {
			continue
		}
		d[quality.VisualDefect{Kind: "plan-title-blocked", A: p.Record.PartID, Edge: p.Record.PartIndex}] = 1
		for _, c := range v.Conflicts {
			peer := 0
			if c.PartIndex != nil {
				peer = *c.PartIndex
			} else if c.ConnectorIndex != nil {
				peer = *c.ConnectorIndex
			}
			d[quality.VisualDefect{Kind: "plan-title-" + c.Kind, A: p.Record.PartID, B: c.PartID, Edge: p.Record.PartIndex, Peer: peer}] = c.ClearanceShortfall
		}
	}
}
