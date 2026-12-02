package editing

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strings"

	"github.com/MarkovWangRR/iso-topology/internal/diagnostics"
	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/render"
	scenepkg "github.com/MarkovWangRR/iso-topology/internal/scene"
)

// RepairAndReport runs the projection-repair loop and returns the iteration
// count plus a human/agent-readable list of what it cleared (occlusions that
// vanished, overlap pairs that were separated). Side-effect-free measurement:
// the defect snapshots are taken via the clone-based detectors. This is the L1
// "what I fixed" report of the agent-loop harness plan.
func RepairAndReport(doc *model.Document) (iters int, fixed []string) {
	if doc == nil {
		return 0, nil
	}
	beforeOcc := OcclusionMessages(doc)
	beforeRead := diagnostics.Readability(doc)
	beforeContrast := ContrastIssueCount(doc)
	_, iters = RepairScene(doc)
	afterOcc := OcclusionMessages(doc)
	afterRead := diagnostics.Readability(doc)
	afterContrast := ContrastIssueCount(doc)
	for msg := range beforeOcc {
		if !afterOcc[msg] {
			fixed = append(fixed, "cleared occlusion: "+msg)
		}
	}
	sort.Strings(fixed)
	if d := beforeRead.Overlaps - afterRead.Overlaps; d > 0 {
		fixed = append(fixed, fmt.Sprintf("separated %d overlapping node pair(s)", d))
	}
	if d := beforeContrast - afterContrast; d > 0 {
		fixed = append(fixed, fmt.Sprintf("raised label contrast on %d node(s)", d))
	}
	if d := beforeRead.BodyOcclusions - afterRead.BodyOcclusions; d > 0 {
		fixed = append(fixed, fmt.Sprintf("uncovered %d node(s) hidden behind a nearer body", d))
	}
	if d := beforeRead.Tunnels - afterRead.Tunnels; d > 0 {
		fixed = append(fixed, fmt.Sprintf("rerouted: cleared %d edge(s) tunnelling through nodes", d))
	}
	if d := beforeRead.Crossings - afterRead.Crossings; d > 0 {
		fixed = append(fixed, fmt.Sprintf("rerouted: removed %d edge crossing(s)", d))
	}
	return iters, fixed
}

// ContrastIssueCount counts labels flagged below the text/fill contrast
// threshold — the before/after metric for the contrast-repair pass.
func ContrastIssueCount(doc *model.Document) int {
	n := 0
	for _, is := range diagnostics.VisualContrastIssues(doc) {
		if strings.Contains(is.Message, "low contrast between top fill") {
			n++
		}
	}
	return n
}

// OcclusionMessages snapshots the current label/caption occlusions as a set,
// trimmed to the defect phrase (before the em-dash rationale) so before/after
// comparison is stable.
func OcclusionMessages(doc *model.Document) map[string]bool {
	out := map[string]bool{}
	for _, is := range diagnostics.LabelOcclusionIssues(doc) {
		msg := is.Message
		if i := strings.Index(msg, " — "); i >= 0 {
			msg = msg[:i]
		}
		out[msg] = true
	}
	return out
}

var neighbourOcclRe = regexp.MustCompile(`label "([^"]+)" is covered by node.*adjacent`)

// RepairScene is the Phase-1 projection-repair loop (docs/design/layout-engine-
// master-plan.md): it measures the rendered scene and locally repairs the
// defects that only exist in the projected output, re-checking each round until
// the scene is clean or a budget is hit — "optimize in the space you render".
// Repaired defect classes:
//   - caption clearance: a group label ridden by its front-most child → widen
//     the group's front padding;
//   - node overlap: two sibling footprints collide — at the top level AND
//     (WS-G) inside each group — → push them apart;
//   - routing (WS-G): an orthogonal connector crossing another edge or
//     tunnelling a node → escalate it to routing:"orthogonal2", kept only on
//     strict measured improvement (repair_routing.go).
//
// It is a strict no-op on an already-clean scene (0 iterations, byte-identical
// output), so it is safe to run unconditionally. Returns the doc and iteration
// count.
func RepairScene(doc *model.Document) (*model.Document, int) {
	if doc == nil {
		return doc, 0
	}
	// Headroom: separating one genuine overlap can cascade into neighbours, so a
	// dense scene may need several passes to reach the no-change fixpoint. The
	// loop breaks early the instant nothing changes, so this only costs
	// iterations on scenes that genuinely need them.
	const maxIters = 16
	iters := 0
	for ; iters < maxIters; iters++ {
		changed := repairCaptions(doc)
		if repairNeighbourLabels(doc) {
			changed = true
		}
		if repairContrast(doc) {
			changed = true
		}
		if scene := doc.Scene(); scene != nil {
			if repairOverlaps(doc, scene) {
				changed = true
			}
			// WS-H: uncover bodies buried behind a nearer node — measured,
			// kept only on strict improvement (repair_bodyocc.go).
			if RepairBodyOcclusion(doc, scene) {
				changed = true
			}
			// Routing last: it measures the routes AROUND the positions the
			// passes above just settled.
			if RepairRouting(doc, scene) {
				changed = true
			}
			if RepairIsoRouteCrowding(doc, scene) {
				changed = true
			}
		}
		if !changed {
			break // converged (or nothing left we can fix)
		}
	}
	return doc, iters
}

// repairNeighbourLabels raises a standalone label/title that a node from another
// module covers in the projected view — the screen-space neighbour-label class
// (e.g. a wide heading whose tail projects over a node). It moves the label's
// owner back (−wy = up the screen), away from the content covering it, stepping
// until that label clears or a bounded number of steps (so a label that can't be
// cleared this way doesn't drift off-canvas). Returns whether anything moved.
func repairNeighbourLabels(doc *model.Document) bool {
	const (
		step     = 40.0
		maxSteps = 9
	)
	coveredNow := func() map[string]bool {
		m := map[string]bool{}
		for _, is := range diagnostics.LabelOcclusionIssues(doc) {
			if mm := neighbourOcclRe.FindStringSubmatch(is.Message); mm != nil {
				m[mm[1]] = true
			}
		}
		return m
	}
	covered := coveredNow()
	if len(covered) == 0 {
		return false
	}
	moved := false
	for label := range covered {
		owner := findOwnerByLabel(doc, label)
		// Only relocate a STANDALONE label (e.g. an iso_text title). Never move a
		// group/container by this path: a group caption "covered" by its own
		// child is a caption-ride (fixed by padding, repairCaptions) — sometimes
		// misclassified as a neighbour when the child overflows the group's
		// declared footprint. Moving the whole group can't clear it (the child
		// moves too) and would fling the layout instead.
		if owner == nil || len(owner.Parts) > 0 || model.IsContainerShape(owner.Shape) {
			continue
		}
		for s := 0; s < maxSteps && coveredNow()[label]; s++ {
			if owner.Offset == nil {
				owner.Offset = &model.WorldPoint{}
			}
			owner.Offset.WY -= step
			moved = true
		}
	}
	return moved
}

// findOwnerByLabel returns the first part carrying the given label.
func findOwnerByLabel(doc *model.Document, label string) *model.CompositePart {
	var found *model.CompositePart
	scenepkg.WalkParts(doc, func(p *model.CompositePart) {
		if found == nil && p.Label == label {
			found = p
		}
	})
	return found
}

// repairCaptions widens the front padding of every group whose caption is ridden
// by its own child. One pass; returns whether anything was bumped.
func repairCaptions(doc *model.Document) bool {
	const (
		step   = 0.5
		capPad = 8.0
	)
	occluded := map[string]bool{}
	for _, is := range diagnostics.LabelOcclusionIssues(doc) {
		if m := diagnostics.CaptionOcclRe.FindStringSubmatch(is.Message); m != nil {
			occluded[m[1]] = true
		}
	}
	if len(occluded) == 0 {
		return false
	}
	bumped := false
	scenepkg.WalkParts(doc, func(p *model.CompositePart) {
		if p.Layout == nil || p.Label == "" || len(p.Parts) == 0 || !occluded[p.Label] {
			return
		}
		if cur := groupPadding(p); cur < capPad {
			np := math.Min(cur+step, capPad)
			p.Layout.Padding = &np
			bumped = true
		}
	})
	return bumped
}

// repairOverlaps pushes genuinely-colliding SIBLING parts apart along their
// axis of least penetration by nudging each side's offset. One pass; returns
// whether anything moved. It runs in two scopes:
//   - the scene's top level (the historical pass, unchanged behaviour);
//   - (WS-G) each group's direct children, in the group's own frame, under a
//     conservative measured-improvement guard (repairGroupOverlaps).
//
// It uses the evaluator's OWN overlap test (rectsOverlap on the plan model) —
// an (x,y) collision that ALSO shares a vertical band — instead of a naive
// footprint test. Parts stacked on different floors (place: above — a chip on a
// plate, a stacked board) deliberately share a footprint and must NOT be pushed
// apart; a naive test shreds such a clean Z-stack and never converges. Positions
// come from a clone so the source declarations are untouched; the push lands as
// an offset delta on the real parts (offset is a fine-tune on top of place).
func repairOverlaps(doc *model.Document, scene *model.Node) bool {
	rects, _, _ := render.BuildPlanModel(scenepkg.CloneSceneForEval(scene), doc.Theme, doc.Canvas)
	moved := pushApart(SiblingCollisions(scene.Parts, rects))
	if repairGroupOverlaps(doc, scene, rects) {
		moved = true
	}
	return moved
}

// sibCollision is one genuinely-colliding pair within a sibling scope: the two
// colliding footprints plus, for each, the ancestor that is a DIRECT child of
// the scope — the part the actuator can actually relocate by nudging its
// offset. (A collision between a loose node and another group's *child* is
// resolved by pushing the two siblings apart.)
type sibCollision struct {
	ra, rb geometry.PlanRect
	pa, pb *model.CompositePart
}

// SiblingCollisions detects the colliding pairs among one scope's direct
// children (the scene's top level, or one group's parts). The collision set is
// every leaf under the scope, PLUS each sibling group's own slab — so two
// category trays whose slabs collide (even when no leaf inside them does) are
// paired, not just leaf-vs-leaf. Pairs sharing the same direct-child owner
// (intra-sibling) are skipped; rects from outside the scope have no owner here
// and are skipped too.
func SiblingCollisions(siblings []*model.CompositePart, rects []geometry.PlanRect) []sibCollision {
	descOwner := map[string]*model.CompositePart{}
	var mark func(owner, p *model.CompositePart)
	mark = func(owner, p *model.CompositePart) {
		if p.ID != "" {
			descOwner[p.ID] = owner
		}
		for _, c := range p.Parts {
			if c != nil {
				mark(owner, c)
			}
		}
	}
	sibIDs := map[string]bool{}
	for _, p := range siblings {
		if p != nil {
			mark(p, p)
			if p.ID != "" {
				sibIDs[p.ID] = true
			}
		}
	}
	var boxes []geometry.PlanRect
	for _, r := range rects {
		if !r.Container || sibIDs[r.Id] {
			boxes = append(boxes, r)
		}
	}
	var out []sibCollision
	for a := 0; a < len(boxes); a++ {
		for b := a + 1; b < len(boxes); b++ {
			ra, rb := boxes[a], boxes[b]
			pa, pb := descOwner[ra.Id], descOwner[rb.Id]
			if pa == nil || pb == nil || pa == pb {
				continue // same sibling owner or outside this scope — skip
			}
			if !geometry.RectsOverlap(ra, rb) {
				continue // no real collision (e.g. Z-stacked) — leave it alone
			}
			out = append(out, sibCollision{ra: ra, rb: rb, pa: pa, pb: pb})
		}
	}
	return out
}

// pushApart separates each colliding pair: half the penetration (+margin) to
// each side, along the axis of least penetration. Returns whether anything
// moved.
func pushApart(cols []sibCollision) bool {
	const margin = 10.0
	for _, c := range cols {
		ra, rb := c.ra, c.rb
		ox := math.Min(ra.X+ra.W, rb.X+rb.W) - math.Max(ra.X, rb.X)
		oy := math.Min(ra.Y+ra.D, rb.Y+rb.D) - math.Max(ra.Y, rb.Y)
		if ox <= oy {
			push := (ox + margin) / 2
			if ra.X <= rb.X {
				nudge(c.pa, -push, 0)
				nudge(c.pb, +push, 0)
			} else {
				nudge(c.pa, +push, 0)
				nudge(c.pb, -push, 0)
			}
		} else {
			push := (oy + margin) / 2
			if ra.Y <= rb.Y {
				nudge(c.pa, 0, -push)
				nudge(c.pb, 0, +push)
			} else {
				nudge(c.pa, 0, +push)
				nudge(c.pb, 0, -push)
			}
		}
	}
	return len(cols) > 0
}

// repairGroupOverlaps extends the overlap actuator INTO groups (the master
// plan's "nested overlaps use only the top-level pass" gap): every group's
// direct children get the same push-apart, in the group's own frame — a child
// offset delta moves the child within its parent, and any resulting overflow
// is the existing autosize / validate-fit machinery's business.
//
// Conservative by contract: the whole round is measured. The nudges are kept
// only when the in-group collision count strictly drops AND the scene's
// readability cost does not rise; otherwise every nudge is rolled back and
// the pass reports no change, so a scene this pass cannot strictly improve
// renders byte-for-byte as before.
func repairGroupOverlaps(doc *model.Document, scene *model.Node, rects []geometry.PlanRect) bool {
	var groups []*model.CompositePart
	WalkPartTree(scene.Parts, func(p *model.CompositePart) {
		if len(p.Parts) > 1 {
			groups = append(groups, p)
		}
	})
	if len(groups) == 0 {
		return false
	}
	before := 0
	cols := make([][]sibCollision, len(groups))
	for i, g := range groups {
		cols[i] = SiblingCollisions(g.Parts, rects)
		before += len(cols[i])
	}
	if before == 0 {
		return false
	}
	costBefore := diagnostics.Readability(doc).Cost
	saved := SnapshotOffsetsDeep(scene.Parts)
	moved := false
	for _, c := range cols {
		if pushApart(c) {
			moved = true
		}
	}
	if !moved {
		return false
	}
	rects2, _, _ := render.BuildPlanModel(scenepkg.CloneSceneForEval(scene), doc.Theme, doc.Canvas)
	after := 0
	for _, g := range groups {
		after += len(SiblingCollisions(g.Parts, rects2))
	}
	if after >= before || diagnostics.Readability(doc).Cost > costBefore+1e-9 {
		restoreOffsetsDeep(scene.Parts, saved)
		return false
	}
	return true
}

// SnapshotOffsetsDeep copies every part's Offset (nil included) across the
// WHOLE tree in DFS order — the deep sibling of force_layout.go's top-level
// snapshotOffsets — so a measured-and-rejected round can be rolled back
// exactly.
func SnapshotOffsetsDeep(parts []*model.CompositePart) []*model.WorldPoint {
	var out []*model.WorldPoint
	WalkPartTree(parts, func(p *model.CompositePart) {
		if p.Offset != nil {
			o := *p.Offset
			out = append(out, &o)
		} else {
			out = append(out, nil)
		}
	})
	return out
}

// restoreOffsetsDeep writes a snapshotOffsetsDeep copy back (same DFS order).
func restoreOffsetsDeep(parts []*model.CompositePart, saved []*model.WorldPoint) {
	i := 0
	WalkPartTree(parts, func(p *model.CompositePart) {
		if i < len(saved) {
			p.Offset = saved[i]
		}
		i++
	})
}

// WalkPartTree visits every part under the given slice, depth-first.
func WalkPartTree(parts []*model.CompositePart, fn func(*model.CompositePart)) {
	for _, p := range parts {
		if p == nil {
			continue
		}
		fn(p)
		WalkPartTree(p.Parts, fn)
	}
}

// nudge adds a world (dx,dy) delta to a part's offset, creating it if absent.
func nudge(p *model.CompositePart, dx, dy float64) {
	if p == nil {
		return
	}
	if p.Offset == nil {
		p.Offset = &model.WorldPoint{}
	}
	p.Offset.WX += dx
	p.Offset.WY += dy
}

// groupPadding returns a group's effective front padding in cells (Padding,
// else Gap, else the layout default of 1).
func groupPadding(p *model.CompositePart) float64 {
	if p.Layout != nil {
		if p.Layout.Padding != nil {
			return *p.Layout.Padding
		}
		if p.Layout.Gap != nil {
			return *p.Layout.Gap
		}
	}
	return 1.0
}
