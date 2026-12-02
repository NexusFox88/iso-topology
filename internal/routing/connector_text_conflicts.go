package routing

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	"github.com/MarkovWangRR/iso-topology/internal/quality"
)

// ConnectorLabelConflict identifies one counterpart in the submitted
// Placement scope. Shortfall is measured in root SVG user units: the maximum
// over that counterpart's primitives of the L-infinity penetration into the
// forbidden centre region, including the 6-unit clearance gap. It is not
// painted overlap area or a solution for moving the whole label/route.
type ConnectorLabelConflict struct {
	Kind               string  `json:"kind"` // body | route | arrow | label
	PartID             string  `json:"part_id,omitempty"`
	PartIndex          *int    `json:"part_index,omitempty"`
	ConnectorIndex     *int    `json:"connector_index,omitempty"`
	ClearanceShortfall float64 `json:"clearance_shortfall"`
}

type ConnectorTextRectTarget struct {
	Kind  string
	Id    string
	Index int
	Rect  geometry.ScreenRect
}

func ConnectorTextRectShortfall(label, obstacle geometry.ScreenRect) float64 {
	return math.Max(0, math.Min(math.Min(label.X1-obstacle.X0+6, obstacle.X1-label.X0+6), math.Min(label.Y1-obstacle.Y0+6, obstacle.Y1-label.Y0+6)))
}

func ConnectorTextStrokeShortfall(box geometry.ScreenRect, stroke ConnectorTextStroke) float64 {
	if !ConnectorTextStrokeHits(box, []ConnectorTextStroke{stroke}) {
		return 0
	}
	// Remove the root search's extra .03 guard: diagnostics use the final
	// serialized box and exactly the same 6-unit gap as the final predicate.
	var storage [8][2]float64
	poly := stroke.AppendForbidden(storage[:0], box.X1-box.X0-.06, box.Y1-box.Y0-.06)
	x, y := box.Cx(), box.Cy()
	depth := math.Inf(1)
	for i, a := range poly {
		b := poly[(i+1)%len(poly)]
		dx, dy := b[0]-a[0], b[1]-a[1]
		denom := math.Abs(dx) + math.Abs(dy)
		if denom > 0 {
			depth = math.Min(depth, (dx*(y-a[1])-dy*(x-a[0]))/denom)
		}
	}
	if math.IsInf(depth, 0) || math.IsNaN(depth) {
		return 0
	}
	return math.Max(0, depth)
}

// Collinear subdivisions do not add geometry. Merge connected pieces with
// the same owner/radius so inserting a straight waypoint cannot manufacture
// an apparent reduction in obstruction severity. No fuzzy merge is used.
func ConnectorTextConflictStrokes(strokes []ConnectorTextStroke) []ConnectorTextStroke {
	out := make([]ConnectorTextStroke, 0, len(strokes))
	for _, s := range strokes {
		if len(out) > 0 {
			p := &out[len(out)-1]
			if p.Owner == s.Owner && p.Radius == s.Radius {
				dx, dy := p.B[0]-p.A[0], p.B[1]-p.A[1]
				if dx == 0 && dy == 0 {
					dx, dy = s.B[0]-s.A[0], s.B[1]-s.A[1]
				}
				collinear := func(v [2]float64) bool { return dx*(v[1]-p.A[1])-dy*(v[0]-p.A[0]) == 0 }
				axis := 0
				if math.Abs(dy) > math.Abs(dx) {
					axis = 1
				}
				if (dx != 0 || dy != 0 || p.A == s.A) && collinear(s.A) && collinear(s.B) && math.Max(math.Min(p.A[axis], p.B[axis]), math.Min(s.A[axis], s.B[axis])) <= math.Min(math.Max(p.A[axis], p.B[axis]), math.Max(s.A[axis], s.B[axis])) {
					lo, hi := p.A, p.A
					for _, v := range [][2]float64{p.B, s.A, s.B} {
						if v[axis] < lo[axis] {
							lo = v
						}
						if v[axis] > hi[axis] {
							hi = v
						}
					}
					p.A, p.B = lo, hi
					continue
				}
			}
		}
		out = append(out, s)
	}
	return out
}

// Observe after final status and all measured pills are known. Existing clear
// certificates (including exact curve AABBs) remain authoritative. A rich
// body-region refinement only returns clear placements; it cannot silently
// turn into an AABB diagnostic. No positions or status are changed here.
func ObserveConnectorTextConflicts(records []ConnectorLabelRecord, targets []ConnectorTextRectTarget, strokes []ConnectorTextStroke) {
	needed := false
	for _, r := range records {
		if r.Label.Typography != nil {
			r.Label.Typography.Conflicts = nil
		}
		needed = needed || r.Label.Typography != nil && r.Label.Typography.Placement == "blocked"
	}
	if !needed {
		return
	}
	strokes = ConnectorTextConflictStrokes(strokes)
	for _, r := range records {
		targets = append(targets, ConnectorTextRectTarget{Kind: "label", Index: r.ConnectorIndex, Rect: ConnectorLabelRect(r.Label)})
	}
	for _, r := range records {
		typography := r.Label.Typography
		if typography == nil || typography.Placement != "blocked" {
			continue
		}
		box := ConnectorLabelRect(r.Label)
		var conflicts []ConnectorLabelConflict
		for _, target := range targets {
			if target.Kind == "body" && strings.Contains(typography.Scope, "body-region") {
				continue
			}
			if target.Kind == "label" && target.Index == r.ConnectorIndex {
				continue
			}
			depth := ConnectorTextRectShortfall(box, target.Rect)
			if depth <= 0 {
				continue
			}
			c := ConnectorLabelConflict{Kind: target.Kind, ClearanceShortfall: depth}
			index := target.Index
			if target.Kind == "body" {
				c.PartID = target.Id
				c.PartIndex = &index
			} else {
				c.ConnectorIndex = &index
			}
			conflicts = append(conflicts, c)
		}
		// A bent or subdivided route is still one semantic counterpart.
		depths := map[int]float64{}
		for _, s := range strokes {
			if s.Owner == r.ConnectorIndex {
				continue
			}
			if depth := ConnectorTextStrokeShortfall(box, s); depth > depths[s.Owner] {
				depths[s.Owner] = depth
			}
		}
		for owner, depth := range depths {
			index := owner
			conflicts = append(conflicts, ConnectorLabelConflict{Kind: "route", ConnectorIndex: &index, ClearanceShortfall: depth})
		}
		sort.Slice(conflicts, func(i, j int) bool {
			a, b := conflicts[i], conflicts[j]
			if a.Kind != b.Kind {
				return a.Kind < b.Kind
			}
			if a.PartID != b.PartID {
				return a.PartID < b.PartID
			}
			if a.PartIndex != nil && b.PartIndex != nil {
				return *a.PartIndex < *b.PartIndex
			}
			return *a.ConnectorIndex < *b.ConnectorIndex
		})
		typography.Conflicts = conflicts
	}
}

func ConnectorTextBodyTarget(id string, index int, rect geometry.ScreenRect) ConnectorTextRectTarget {
	if id == "" {
		id = fmt.Sprintf("#part:%d", index)
	}
	return ConnectorTextRectTarget{Kind: "body", Id: id, Index: index, Rect: rect}
}

func AddConnectorTextConflictDefects(out quality.VisualDefects, records []ConnectorLabelRecord) {
	for _, record := range records {
		if record.Label.Typography == nil || record.Label.Typography.Placement != "blocked" {
			continue
		}
		for _, conflict := range record.Label.Typography.Conflicts {
			key := quality.VisualDefect{Kind: "connector-label-" + conflict.Kind, Edge: record.ConnectorIndex, A: conflict.PartID}
			if conflict.ConnectorIndex != nil {
				key.Peer = *conflict.ConnectorIndex
			}
			out[key] = math.Max(out[key], conflict.ClearanceShortfall)
		}
	}
}

func ConnectorTextConflictMessage(conflicts []ConnectorLabelConflict) string {
	if len(conflicts) == 0 {
		return "Final inline label clearance is unresolved within the declared body/route/arrow/pill envelopes; full text retained. Increase spacing or adjust the route."
	}
	var names []string
	for _, c := range conflicts {
		if len(names) == 3 {
			break
		}
		if c.Kind == "body" {
			names = append(names, fmt.Sprintf("body %q", c.PartID))
		} else {
			names = append(names, fmt.Sprintf("connector[%d] %s", *c.ConnectorIndex, c.Kind))
		}
	}
	summary := strings.Join(names, ", ")
	if len(conflicts) > len(names) {
		summary += fmt.Sprintf(" and %d other counterparts", len(conflicts)-len(names))
	}
	return "Final inline label violates the declared 6-unit clearance around " + summary + "; full text retained. Increase spacing or adjust the route."
}
