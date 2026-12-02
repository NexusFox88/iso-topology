package editing

import (
	"fmt"
	"math"
	"sort"

	"github.com/MarkovWangRR/iso-topology/internal/diagnostics"
	"github.com/MarkovWangRR/iso-topology/internal/layout"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/quality"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
)

const (
	composeMaxSnap = 150.0 // freehand misalignment is typically 60-150u
	// (measured on scattered-scene fixtures); the collision guard, not a tight
	// radius, is what keeps snapping safe — 48u caught nothing real
	composeTol    = 6.0 // "on a track" tolerance, matches compAlignment
	composePasses = 4
)

// composeCand is a movable leaf: a part with its own explicit offset, plus its
// solved absolute footprint.
type composeCand struct {
	part *model.CompositePart
	rect diagnostics.CompRect
}

// ComposeScene aligns off-track parts in every composite node of the doc,
// mutating offsets in place. Returns a human/agent-readable fix list in the
// RepairAndReport style.
func ComposeScene(doc *model.Document) []string {
	if doc == nil {
		return nil
	}
	var fixes []string
	ids := make([]string, 0, len(doc.Nodes))
	for id := range doc.Nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		n := doc.Nodes[id]
		if n == nil || n.Shape != "composite" {
			continue
		}
		fixes = append(fixes, composeNode(n, doc.Theme, doc.Canvas)...)
	}
	return fixes
}

func composeNode(n *model.Node, theme *model.Theme, canvas *model.Canvas) []string {
	var fixes []string
	var accepted quality.VisualDefects
	for pass := 0; pass < composePasses; pass++ {
		leaves, cands := composeGeometry(n, canvas)
		if len(leaves) < 3 {
			return fixes
		}
		changed := false
		for ci := range cands {
			c := &cands[ci]
			// Re-read the candidate's CURRENT rect: earlier snaps in this same
			// pass may have moved neighbours (or this part's tracks). Working
			// against stale geometry made pairs swap onto each other's old
			// tracks forever — netting zero movement across passes.
			c.rect = leaves[c.rect.Ord]
			if composeOnTrack(c.rect, leaves) {
				continue
			}
			dx, dy := composeNearestTrack(c.rect, leaves)
			// Try the cheaper axis first, fall back to the other; a snap that
			// would collide with any other leaf footprint is reverted.
			order := [][2]float64{{dx, 0}, {0, dy}}
			if math.Abs(dy) < math.Abs(dx) {
				order = [][2]float64{{0, dy}, {dx, 0}}
			}
			for _, mv := range order {
				if mv[0] == 0 && mv[1] == 0 || math.Abs(mv[0])+math.Abs(mv[1]) > composeMaxSnap {
					continue
				}
				moved := c.rect
				moved.X += mv[0]
				moved.Y += mv[1]
				if composeCollides(moved, leaves) {
					continue
				}
				if accepted == nil {
					accepted = diagnostics.SceneVisualDefects(n, theme, canvas)
				}
				saved := *c.part.Offset
				c.part.Offset.WX += mv[0]
				c.part.Offset.WY += mv[1]
				candidate := diagnostics.SceneVisualDefects(n, theme, canvas)
				if !candidate.NoWorseThan(accepted) {
					*c.part.Offset = saved
					continue
				}
				accepted = candidate
				leaves[c.rect.Ord].X += mv[0] // keep the live geometry current
				leaves[c.rect.Ord].Y += mv[1] // so later snaps see the truth
				axis := "x"
				if mv[0] == 0 {
					axis = "y"
				}
				fixes = append(fixes, fmt.Sprintf("aligned %q onto a neighbour's %s-track (moved %.0f)", c.rect.Id, axis, mv[0]+mv[1]))
				changed = true
				break
			}
		}
		if !changed {
			break
		}
	}
	return fixes
}

// composeGeometry solves the node's layout on a clone (never mutating layout
// state on the real doc) and returns the solved absolute leaf rects PLUS the
// movable candidates mapped back to the REAL parts by identity path.
func composeGeometry(n *model.Node, canvas *model.Canvas) (leaves []diagnostics.CompRect, cands []composeCand) {
	clone := scene.CloneSceneForEval(n)
	layout.ApplyLayout(clone, canvas)

	// Walk clone (solved geometry) and the real tree in lockstep — the shapes
	// are identical because cloneSceneForEval copies the parts tree.
	var walk func(cp, rp []*model.CompositePart, bx, by float64)
	walk = func(cp, rp []*model.CompositePart, bx, by float64) {
		for i := range cp {
			c := cp[i]
			if c == nil || i >= len(rp) || rp[i] == nil {
				continue
			}
			x, y := bx, by
			if c.Offset != nil {
				x += c.Offset.WX
				y += c.Offset.WY
			}
			w, d := scene.PartFootprint(c)
			if !model.IsContainerShape(c.Shape) {
				r := diagnostics.CompRect{Ord: len(leaves), Id: c.ID, X: x, Y: y, W: w, D: d}
				leaves = append(leaves, r)
				// Movable = the REAL part carries its own explicit offset.
				if rp[i].Offset != nil && rp[i].Place == nil {
					cands = append(cands, composeCand{part: rp[i], rect: r})
				}
			}
			walk(c.Parts, rp[i].Parts, x, y)
		}
	}
	walk(clone.Parts, n.Parts, 0, 0)
	return leaves, cands
}

func composeOnTrack(r diagnostics.CompRect, leaves []diagnostics.CompRect) bool {
	near := func(a, b float64) bool { return math.Abs(a-b) <= composeTol }
	for _, o := range leaves {
		if o.Ord == r.Ord {
			continue
		}
		if near(r.X, o.X) || near(r.Cx(), o.Cx()) || near(r.X+r.W, o.X+o.W) ||
			near(r.Y, o.Y) || near(r.Cy(), o.Cy()) || near(r.Y+r.D, o.Y+o.D) {
			return true
		}
	}
	return false
}

// composeNearestTrack returns the minimal x and y deltas that would put r on
// some other leaf's track (edge-to-edge or centre-to-centre).
func composeNearestTrack(r diagnostics.CompRect, leaves []diagnostics.CompRect) (dx, dy float64) {
	dx, dy = math.Inf(1), math.Inf(1)
	upd := func(cur *float64, delta float64) {
		if math.Abs(delta) < math.Abs(*cur) {
			*cur = delta
		}
	}
	for _, o := range leaves {
		if o.Ord == r.Ord {
			continue
		}
		upd(&dx, o.X-r.X)
		upd(&dx, o.Cx()-r.Cx())
		upd(&dx, (o.X+o.W)-(r.X+r.W))
		upd(&dy, o.Y-r.Y)
		upd(&dy, o.Cy()-r.Cy())
		upd(&dy, (o.Y+o.D)-(r.Y+r.D))
	}
	if math.IsInf(dx, 1) {
		dx = 0
	}
	if math.IsInf(dy, 1) {
		dy = 0
	}
	return dx, dy
}

// composeCollides reports whether the moved rect would intersect any OTHER
// leaf footprint (small negative margin so kissing edges are allowed).
func composeCollides(moved diagnostics.CompRect, leaves []diagnostics.CompRect) bool {
	const m = 1.0
	for _, o := range leaves {
		if o.Ord == moved.Ord {
			continue
		}
		if moved.X+m < o.X+o.W && o.X+m < moved.X+moved.W &&
			moved.Y+m < o.Y+o.D && o.Y+m < moved.Y+moved.D {
			return true
		}
	}
	return false
}
