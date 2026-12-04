package diagnostics

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/style"
)

// LabelOcclusionIssues warns when text is covered by a later-painted node in
// the rendered view. It covers three kinds of text:
//
//   - group labels, whose silent auto-lift (resolveGroupLabelOcclusion) would
//     otherwise swallow the defect — a caption floating over a node body still
//     reads as cramped;
//   - iso_text titles;
//   - ordinary node face labels (the default top-face label), which have no
//     auto-lift at all: a node painted in front simply hides them.
//
// Labels with text.orient: screen are drawn on the top screen layer and can
// never be occluded by a node body, so they are skipped — which is why the
// theme is threaded through (orient is often set theme-wide).
func LabelOcclusionIssues(doc *model.Document) []model.Issue {
	if doc == nil || (doc.Canvas != nil && doc.Canvas.Projection == "top") {
		return nil
	}
	var issues []model.Issue
	for nodeID, n := range doc.Nodes {
		if n == nil || n.Shape != "composite" {
			continue
		}
		issues = append(issues, labelOcclusionComposite(n, doc.Theme, doc.Canvas, nodeID)...)
	}
	return issues
}

func labelOcclusionComposite(n *model.Node, theme *model.Theme, canvas *model.Canvas, nodeID string) []model.Issue {
	// Solve + lower on a clone (Validate must never mutate the doc) to get the
	// same paint-ordered flat parts, solved offsets, and groupLabel/substrate
	// flags the renderer's occlusion resolver sees.
	clone := scene.CloneSceneForEval(n)
	layout.ApplyLayout(clone, canvas)
	flat := scene.LowerCompositeParts(clone.Parts, 0, 0, 0, clone.GridStep)
	// Keep captions at their pre-lift positions so cramped labels are still
	// diagnosed, but test face labels in the same paint order as the SVG.
	flat, _ = render.OrderCompositeParts(flat, canvas, clone.GridStep)
	return LabelOcclusionInFlat(flat, theme, nodeID)
}

// LabelOcclusionInFlat queries the actual resolved text-line regions against
// filled faces in painter order. Glyph extents are estimates; positions,
// wrapping, icon displacement and font sizes share the renderer's layout.
func LabelOcclusionInFlat(flat []*model.CompositePart, theme *model.Theme, nodeID string) []model.Issue {
	var issues []model.Issue
	regions := scene.OccPaintRegions(flat, theme).Regions
	for i, lb := range flat {
		if lb == nil {
			continue
		}

		if (*model.CompositePartGroupLabel(lb)) || lb.Shape == "iso_text" {
			issues = append(issues, captionOcclusionIssues(flat, i, lb, regions, theme, nodeID)...)
			continue
		}

		// Ordinary node face label. Containers/substrates carry their caption as
		// a separate group label, and screen-oriented labels paint on top — both
		// are out of scope here.
		if (*model.CompositePartIsSubstrate(lb)) || model.IsContainerShape(lb.Shape) {
			continue
		}
		if merged := style.ResolveStyleWithRole(theme, lb.Shape, lb.Role, lb.Preset, lb.Style); merged != nil &&
			merged.Text != nil && merged.Text.Orient == "screen" {
			continue
		}
		label := lb.Label
		if label == "" && lb.Content != nil {
			label = lb.Content.Header
			if label == "" {
				label = "structured content"
			}
		}
		text := scene.PartContentRegions(lb, theme, "text")
		if len(text) == 0 {
			continue
		}
		for j := i + 1; j < len(flat); j++ {
			q := flat[j]
			if !occludingSolid(q) || scene.StackBase(q.ID) == scene.StackBase(lb.ID) {
				continue // not a solid, or a replica of the label's own stack
			}
			if geometry.ContentCovered(text, regions[q], captionRideThreshold) {
				issues = append(issues, model.Issue{
					Severity: model.SeverityWarning,
					Path:     fmt.Sprintf("nodes.%s", nodeID),
					Message: fmt.Sprintf("label %q on node %q is hidden by node %q in the rendered view — %q is painted in front and covers the label; raise the place gap or reorder so it isn't in front",
						label, lb.ID, q.ID, q.ID),
					Suggest: "raise the place gap or move the occluding node so it doesn't cover the label",
				})
				break
			}
		}
	}
	sort.Slice(issues, func(i, j int) bool { return issues[i].Message < issues[j].Message })
	return issues
}

// captionRideThreshold is the covered fraction of an estimated rendered
// text-line region required to report a substantial overlap. Each line is
// checked independently so hiding one line of a long block cannot disappear
// in a whole-block average. This is not a glyph legibility proof.
const captionRideThreshold = 0.25

// captionOcclusionIssues checks caption text-line regions against all filled
// bodies, including earlier ones: text lifted over a body may be legible but
// still reads as cramped. Own children and neighbours need different repairs.
func captionOcclusionIssues(flat []*model.CompositePart, i int, lb *model.CompositePart, regions map[*model.CompositePart]geometry.ScreenRegion, theme *model.Theme, nodeID string) []model.Issue {
	text := scene.PartContentRegions(lb, theme, "text")
	if len(text) == 0 {
		return nil
	}
	groupBox, hasGroup := captionGroupFootprint(flat, lb)

	// Test ALL solids, not just later-painted ones: a caption "rides on" a node
	// whenever it shares screen space with that node's painted face — even a node
	// painted BEHIND it (the renderer lifts the caption on top, so it stays
	// legible but reads as cramped). Paint order doesn't change that it's wrong.
	var inGroup, neighbour []string
	seen := map[string]bool{}
	for j := 0; j < len(flat); j++ {
		if j == i {
			continue
		}
		q := flat[j]
		if !occludingSolid(q) || seen[q.ID] {
			continue // labels/slabs/containers don't occlude; need a named solid
		}

		if !geometry.ContentCovered(text, regions[q], captionRideThreshold) {
			continue
		}

		seen[q.ID] = true
		if hasGroup && qInsideFootprint(q, groupBox) {
			inGroup = append(inGroup, q.ID)
		} else {
			neighbour = append(neighbour, q.ID)
		}
	}

	var issues []model.Issue
	if len(inGroup) > 0 {
		issues = append(issues, model.Issue{
			Severity: model.SeverityWarning,
			Path:     fmt.Sprintf("nodes.%s", nodeID),
			Message: fmt.Sprintf("group label %q is covered by its own child node(s) %s — the front-most children sit on the caption row; the renderer lifts the caption onto their face so it reads as cramped",
				lb.Label, fmtIDList(inGroup)),
			Suggest: "raise this group's front padding (increase its layout gap) so its children clear the caption, or move the caption off the children's edge",
		})
	}
	if len(neighbour) > 0 {
		issues = append(issues, model.Issue{
			Severity: model.SeverityWarning,
			Path:     fmt.Sprintf("nodes.%s", nodeID),
			Message: fmt.Sprintf("label %q is covered by node(s) %s from an adjacent module in the rendered view — the caption reads as cramped",
				lb.Label, fmtIDList(neighbour)),
			Suggest: "increase the spacing to the adjacent group/node so it doesn't project over the caption",
		})
	}
	return issues
}

// captionGroupFootprint returns the world top-down box of the group a caption
// belongs to (the part with id == lb.labelFor), so the caption's own children
// can be told apart from neighbouring nodes.
func captionGroupFootprint(flat []*model.CompositePart, lb *model.CompositePart) (geometry.OccRect, bool) {
	if (*model.CompositePartLabelFor(lb)) == "" {
		return geometry.OccRect{}, false
	}
	for _, p := range flat {
		// occTopBox handles a nil offset (group at origin → box at 0,0), so we
		// must NOT require Offset != nil here, or an un-translated group would
		// fall through and mis-classify its own children as neighbours.
		if p != nil && p.ID == (*model.CompositePartLabelFor(lb)) {
			return scene.OccTopBox(p), true
		}
	}
	return geometry.OccRect{}, false
}

// qInsideFootprint reports whether q belongs to the group whose footprint is box.
// It tests footprint OVERLAP, not centre-inside: a child that overflows a
// deliberately-narrow author-fixed group geom still belongs to it (its box
// straddles the slab), so the caption-ride is classified in-group — not
// misread as a neighbour occlusion "from an adjacent module".
func qInsideFootprint(q *model.CompositePart, box geometry.OccRect) bool {
	return geometry.OccOverlap(scene.OccTopBox(q), box)
}

// fmtIDList renders up to 3 ids quoted and comma-joined, with a "+N more" tail.
func fmtIDList(ids []string) string {
	show := ids
	extra := 0
	if len(show) > 3 {
		extra = len(show) - 3
		show = show[:3]
	}
	quoted := make([]string, len(show))
	for i, id := range show {
		quoted[i] = fmt.Sprintf("%q", id)
	}
	s := strings.Join(quoted, ", ")
	if extra > 0 {
		s += fmt.Sprintf(" +%d more", extra)
	}
	return s
}

// occludingSolid reports whether q is a named, opaque body that can paint over
// text. Labels, substrate slabs, iso_text and containers never occlude.
func occludingSolid(q *model.CompositePart) bool {
	return q != nil && !(*model.CompositePartGroupLabel(q)) && !(*model.CompositePartIsSubstrate(q)) &&
		q.Shape != "iso_text" && !model.IsContainerShape(q.Shape) && q.ID != ""
}

// pointInConvexPoly reports whether (x, y) is inside the convex polygon (edges
// count as inside). Works for either winding: the point must lie on the same
// side of every directed edge.
func pointInConvexPoly(x, y float64, poly [][2]float64) bool {
	if len(poly) < 3 {
		return false
	}
	var sign float64
	for i := range poly {
		a, b := poly[i], poly[(i+1)%len(poly)]
		cr := (b[0]-a[0])*(y-a[1]) - (b[1]-a[1])*(x-a[0])
		if cr == 0 {
			continue
		}
		if sign == 0 {
			sign = cr
		} else if (cr > 0) != (sign > 0) {
			return false
		}
	}
	return true
}

// BodyOcclusion is one body-vs-body occlusion defect: Hidden's projected
// silhouette is painted over by Occluder (drawn later, i.e. in front),
// covering Frac of Hidden's silhouette area.
type BodyOcclusion struct {
	NodeID   string  `json:"node"`     // owning composite document node (e.g. "scene")
	Hidden   string  `json:"hidden"`   // the earlier-painted part being covered
	Occluder string  `json:"occluder"` // the later-painted part in front
	Frac     float64 `json:"frac"`     // covered fraction of Hidden's silhouette (0..1]
	// sep is the screen-space bounds-centre(hidden)−bounds-centre(occluder) vector — the
	// direction that separates the pair — kept for the repair actuator.
	sep [2]float64
}

// BodyOcclusionThreshold retains the existing 0.4 reporting threshold. The
// new measurement uses filled regions rather than box hulls; thresholds are
// not retuned to hide newly detected defects. Coverage remains a lower bound
// for unsupported materials, not a full alpha-compositing visibility metric.
const BodyOcclusionThreshold = 0.4

// BodyOcclusions detects body-vs-body occlusion across the document. It is an
// iso-only, height-induced signal: under projection: top the silhouette IS the
// footprint, and footprint collisions are already the overlap metric's job, so
// top-projection documents report none.
func BodyOcclusions(doc *model.Document) []BodyOcclusion {
	if doc == nil {
		return nil
	}
	if doc.Canvas != nil && doc.Canvas.Projection == "top" {
		return nil
	}
	ids := make([]string, 0, len(doc.Nodes))
	for id := range doc.Nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids) // stable output regardless of map iteration
	var out []BodyOcclusion
	for _, id := range ids {
		n := doc.Nodes[id]
		if n == nil || n.Shape != "composite" {
			continue
		}
		occs := BodyOcclusionsInNode(n, doc.Theme, doc.Canvas, BodyOcclusionThreshold)
		for i := range occs {
			occs[i].NodeID = id
		}
		out = append(out, occs...)
	}
	return out
}

// BodyOcclusionsInNode solves + lowers a CLONE (detection must never mutate
// the doc), replays the renderer's paint order, and runs the pair kernel.
// minFrac lets the repair loop measure sub-threshold progress.
func BodyOcclusionsInNode(n *model.Node, theme *model.Theme, canvas *model.Canvas, minFrac float64) []BodyOcclusion {
	if n == nil {
		return nil
	}
	clone := scene.CloneSceneForEval(n)
	layout.ApplyLayout(clone, canvas)
	flat := scene.LowerCompositeParts(clone.Parts, 0, 0, 0, clone.GridStep)
	flat, _ = render.OrderCompositeParts(flat, canvas, clone.GridStep)
	return BodyOcclusionsInFlat(flat, theme, minFrac)
}

// BodyOcclusionsInFlat is the pair kernel over paint-ordered parts. For each
// ordered pair (p earlier, q later = in front) of named opaque bodies whose
// top-down FOOTPRINTS are disjoint — footprint contact is either the overlap
// metric's defect or a deliberate Z-stack, never this signal — it intersects their
// filled polygon unions and reports the covered area fraction. Unknown paint
// coverage is excluded rather than promoted to an opaque semantic envelope.
func BodyOcclusionsInFlat(flat []*model.CompositePart, theme *model.Theme, minFrac float64) []BodyOcclusion {
	var out []BodyOcclusion
	regions := scene.OccPaintRegions(flat, theme).Regions
	type prepared struct {
		part              *model.CompositePart
		region            geometry.ScreenRegion
		bounds, footprint geometry.OccRect
		area              float64
		base              string
	}
	var bodies []prepared
	for _, p := range flat {
		if !occludingSolid(p) || len(regions[p]) == 0 {
			continue
		}
		r := regions[p]
		area := geometry.RegionArea(r)
		if area > 0 {
			bodies = append(bodies, prepared{p, r, geometry.RegionBounds(r), scene.OccTopBox(p), area, scene.StackBase(p.ID)})
		}
	}
	for i, p := range bodies {
		for _, q := range bodies[i+1:] {
			if p.base == q.base || !geometry.OccOverlap(p.bounds, q.bounds) {
				continue
			}
			if geometry.OccOverlap(p.footprint, q.footprint) {
				continue // footprint contact belongs to overlap / deliberate stack logic
			}
			frac := math.Min(1, geometry.RegionIntersectionArea(p.region, q.region)/p.area)
			if frac < minFrac {
				continue
			}
			bp, bq := p.bounds, q.bounds
			out = append(out, BodyOcclusion{
				Hidden: p.part.ID, Occluder: q.part.ID, Frac: frac,
				sep: [2]float64{(bp.X0 + bp.X1 - bq.X0 - bq.X1) / 2, (bp.Y0 + bp.Y1 - bq.Y0 - bq.Y1) / 2},
			})
		}
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Hidden != out[j].Hidden {
			return out[i].Hidden < out[j].Hidden
		}
		return out[i].Occluder < out[j].Occluder
	})
	return out
}

// BodyOccTotalFrac is the progress measure: the sum of covered-silhouette
// fractions over every pair above the measurement floor. Measuring each
// candidate reveals sub-threshold progress that a bare defect COUNT misses;
// the separate defect gate prevents trading it for a different visible fault.
func BodyOccTotalFrac(scene *model.Node, theme *model.Theme, canvas *model.Canvas) float64 {
	total := 0.0
	for _, oc := range BodyOcclusionsInNode(scene, theme, canvas, bodyOccMeasureFloor) {
		total += oc.Frac
	}
	return total
}

// bodyOcclusionIssues (WS-H) surfaces body-vs-body occlusion — a node whose
// projected silhouette is substantially painted over by a nearer node (see
// BodyOcclusions in occlusion.go) — as validation warnings. It rides the same
// wired entry point as cloudFaceIssues so the check reaches Validate without a
// new aggregation seam. The path points at the HIDDEN node (the one the reader
// can no longer see).
func bodyOcclusionIssues(doc *model.Document) []model.Issue {
	var issues []model.Issue
	for _, oc := range BodyOcclusions(doc) {
		issues = append(issues, model.Issue{
			Severity: model.SeverityWarning,
			Path:     fmt.Sprintf("nodes.%s.parts[%s]", oc.NodeID, oc.Hidden),
			Message: fmt.Sprintf("node %q is hidden behind node %q in the rendered view — %q is painted in front and covers %.0f%% of its silhouette",
				oc.Hidden, oc.Occluder, oc.Occluder, oc.Frac*100),
			Suggest: "move the pair apart with place/offset so the silhouettes separate, or enable canvas.depthSort if the paint order (not the geometry) is what buries it",
		})
	}
	return issues
}

func BodyOcclusionSep(value *BodyOcclusion) *[2]float64 { return &value.sep }

const (
	// bodyOccMeasureFloor is the fraction floor for the PROGRESS measure: the
	// acceptance sum includes sub-threshold residues (so 0.45 → 0.30 counts as
	// progress) but ignores numeric dust from hulls that merely graze.
	bodyOccMeasureFloor = 0.01
)
