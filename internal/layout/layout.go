package layout

import (
	"fmt"
	"math"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	scenepkg "github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/textmetrics"
)

const defaultCellSize = 40.0

// Default footprints, mirroring render.go's fallback geometry.
const (
	defaultPartW  = 140.0
	defaultPartD  = 140.0
	defaultPartH  = 80.0
	defaultGroupW = 360.0
	defaultGroupD = 240.0
)

func LayoutCell(n *model.Node, canvas *model.Canvas) float64 {
	if n != nil && n.GridStep > 0 {
		return n.GridStep
	}
	if canvas != nil && canvas.GridStep > 0 {
		return canvas.GridStep
	}
	return defaultCellSize
}

// ApplyLayout solves every layout/place declaration in a composite
// node, mutating part Offsets in place. Returned issues are advisory
// for render callers (Validate surfaces the same issues to agents).
func ApplyLayout(n *model.Node, canvas *model.Canvas) []model.Issue {
	return applyLayout(n, canvas, false)
}

func applyLayout(n *model.Node, canvas *model.Canvas, modelAppearance bool, nativeClearance ...bool) []model.Issue {
	strict := len(nativeClearance) > 0 && nativeClearance[0]
	// Coordinated routing uses the existing scoped, clearance-aware layout
	// for automatic groups. In particular, an isolated vertex must not drift
	// arbitrarily far under cyclic force placement. Authored pins/layout modes
	// remain constraints, and ordinary documents keep their existing solver.
	if n != nil && canvas != nil && canvas.Routing == "negotiated" && hasNestedParts(n.Parts) {
		modelAppearance = true
		strict = true
	}
	if n == nil || n.Shape != "composite" {
		return nil
	}
	// Every layout calculation (including pins, relative placement and group
	// fitting) sees effective local coordinates. Restore the separate grid
	// representation on return so render/edit callers do not add it twice.
	defer scenepkg.IncludeGridOffsets(n.Parts, n.GridStep)()
	cell := LayoutCell(n, canvas)
	isoClearance := canvas == nil || canvas.Projection != "top"
	var issues []model.Issue
	// v4.2 (M6) — connector-driven auto-layout at the root: the engine
	// positions every part from the connector graph (no place/coords),
	// while per-part style (faces / prisms / effects) stays authored.
	// Child containers are solved depth-first first so their footprints
	// are final before the auto pass arranges them.
	if n.Layout != nil && n.Layout.Mode == "auto" {
		for i, p := range n.Parts {
			if p != nil && model.IsContainerShape(p.Shape) && len(p.Parts) > 0 {
				solveContainer(p.Parts, p.Layout, p, cell, fmt.Sprintf("nodes.scene.parts[%d]", i), &issues, isoClearance, n.Connectors, modelAppearance, strict)
				p.Layout = nil
			}
		}
		connectors := n.Connectors
		if modelAppearance {
			connectors = scopeConnectors(n.Parts, n.Connectors)
		}
		if modelAppearance {
			arrangeSeparatedGraph(n.Parts, connectors, n.Layout, cell, "nodes.scene", &issues, strict)
		} else {
			arrangeScopedGraph(n.Parts, connectors, n.Layout, cell, "nodes.scene", &issues)
		}

		checkSiblingOverlaps(n.Parts, "nodes.scene", &issues)
		n.Layout = nil
		return issues
	}
	solveContainer(n.Parts, n.Layout, nil, cell, "nodes.scene", &issues, isoClearance, n.Connectors, modelAppearance, strict)
	n.Layout = nil
	return issues
}

// arrangeAuto positions parts by layering the connector graph
// (Sugiyama-lite): longest-path rank from sources becomes the world +x
// column; parts within a rank stack along world +y and are centred so
// the flow is balanced. Shared ranks keep connected parts on aligned
// grid tracks, so orthogonal routes stay axis-flush. Parts touched by
// no connector trail into rank 0 with the sources. Deterministic: ties
// break by declared order; positions snap to the cell lattice.
func arrangeAuto(parts []*model.CompositePart, conns []*model.Connector, lay *model.Layout, cell float64, path string, issues *[]model.Issue) {
	idx := map[string]int{}
	order := []string{}
	for _, p := range parts {
		if p == nil || p.ID == "" {
			continue
		}
		if _, dup := idx[p.ID]; !dup {
			idx[p.ID] = len(order)
			order = append(order, p.ID)
		}
	}
	if len(order) == 0 {
		return
	}

	// v4.4 — pins: a part that already carries an explicit offset (an
	// author coordinate, or one written by a Studio drag) is honoured
	// as-is. It still ranks in the graph so neighbours flow around it,
	// but the auto pass never overwrites its position. This is what
	// makes "drag a node in auto-layout and it stays put" work.
	pinned := map[string]bool{}
	for _, id := range order {
		if parts[idx[id]].Offset != nil {
			pinned[id] = true
		}
	}

	target := func(ref string) string {
		return model.ConnectorTarget(ref)
	}
	indeg := map[string]int{}
	adj := map[string][]string{}
	for _, c := range conns {
		u, v := target(c.From), target(c.To)
		if _, ok := idx[u]; !ok {
			continue
		}
		if _, ok := idx[v]; !ok {
			continue
		}
		if u == v {
			continue
		}
		adj[u] = append(adj[u], v)
		indeg[v]++
	}

	rank := map[string]int{}
	deg := map[string]int{}
	queue := []string{}
	for _, id := range order {
		rank[id] = 0
		deg[id] = indeg[id]
		if deg[id] == 0 {
			queue = append(queue, id)
		}
	}
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		for _, v := range adj[u] {
			if rank[u]+1 > rank[v] {
				rank[v] = rank[u] + 1
			}
			deg[v]--
			if deg[v] == 0 {
				queue = append(queue, v)
			}
		}
	}

	maxRank := 0
	for _, r := range rank {
		if r > maxRank {
			maxRank = r
		}
	}
	ranks := make([][]string, maxRank+1)
	for _, id := range order {
		ranks[rank[id]] = append(ranks[rank[id]], id)
	}

	gap := 2.0
	if lay != nil && lay.Gap != nil && *lay.Gap >= 0 {
		gap = *lay.Gap
	}
	gapW := gap * cell

	fw := map[string]float64{}
	fd := map[string]float64{}
	fh := map[string]float64{}
	for _, id := range order {
		w, d := scenepkg.PartFootprint(parts[idx[id]])
		fw[id], fd[id] = w, d
		fh[id] = scenepkg.PartHeight(parts[idx[id]])
	}

	// World +x projects DOWN-right on screen and a part's extrusion
	// projects UP, so two parts one rank apart visually collide unless
	// the column advance clears the taller part's height too. Advance =
	// widest part in the rank + gap + a height-clearance term, so big or
	// tall nodes (hexprism gateways, stacked decks) never crowd the next
	// column and connectors keep clear air to run through.
	rankX := make([]float64, len(ranks))
	x := 0.0
	for r := range ranks {
		rankX[r] = x
		maxW, maxH := 0.0, 0.0
		for _, id := range ranks[r] {
			if fw[id] > maxW {
				maxW = fw[id]
			}
			if fh[id] > maxH {
				maxH = fh[id]
			}
		}
		x += maxW + gapW + maxH*0.6
	}

	// Undirected neighbour map for crossing reduction + median alignment.
	nbr := map[string][]string{}
	for u, vs := range adj {
		for _, v := range vs {
			nbr[u] = append(nbr[u], v)
			nbr[v] = append(nbr[v], u)
		}
	}

	// y-CENTRE of each part, packed within its rank in current order.
	cy := map[string]float64{}
	maxExtent := 0.0
	for r := range ranks {
		ext := 0.0
		for i, id := range ranks[r] {
			if i > 0 {
				ext += gapW
			}
			ext += fd[id]
		}
		if ext > maxExtent {
			maxExtent = ext
		}
	}
	packRank := func(r int) {
		y := (maxExtent - rankSpan(ranks[r], fd, gapW)) / 2
		for _, id := range ranks[r] {
			cy[id] = y + fd[id]/2
			y += fd[id] + gapW
		}
	}
	for r := range ranks {
		packRank(r)
	}

	// Crossing reduction: order each rank by the barycentre of its
	// neighbours' y in the adjacent rank, alternating sweep direction.
	for sweep := 0; sweep < 4; sweep++ {
		down := sweep%2 == 0
		seq := make([]int, len(ranks))
		for i := range seq {
			if down {
				seq[i] = i
			} else {
				seq[i] = len(ranks) - 1 - i
			}
		}
		for _, r := range seq {
			bc := map[string]float64{}
			for _, id := range ranks[r] {
				sum, cnt := 0.0, 0
				for _, m := range nbr[id] {
					if _, ok := cy[m]; ok {
						sum += cy[m]
						cnt++
					}
				}
				if cnt > 0 {
					bc[id] = sum / float64(cnt)
				} else {
					bc[id] = cy[id]
				}
			}
			sortByKeyStable(ranks[r], bc)
			packRank(r)
		}
	}

	// Median alignment: pull each node toward the median y of its
	// neighbours, then resolve overlaps within the rank in order. A few
	// down+up passes straighten chains so most edges collapse to a
	// single on-axis segment (the router merges collinear endpoints).
	for pass := 0; pass < 6; pass++ {
		down := pass%2 == 0
		seq := make([]int, len(ranks))
		for i := range seq {
			if down {
				seq[i] = i
			} else {
				seq[i] = len(ranks) - 1 - i
			}
		}
		for _, r := range seq {
			want := make([]float64, len(ranks[r]))
			for i, id := range ranks[r] {
				ys := []float64{}
				for _, m := range nbr[id] {
					if y, ok := cy[m]; ok {
						ys = append(ys, y)
					}
				}
				if len(ys) > 0 {
					want[i] = medianOf(ys)
				} else {
					want[i] = cy[id]
				}
			}
			resolveRank(ranks[r], want, fd, gapW, cy)
		}
	}

	snap := func(v float64) float64 { return math.Round(v/cell) * cell }
	for r := range ranks {
		maxW := 0.0
		for _, id := range ranks[r] {
			if fw[id] > maxW {
				maxW = fw[id]
			}
		}
		for _, id := range ranks[r] {
			if pinned[id] {
				continue // honour the explicit/dragged offset
			}
			p := parts[idx[id]]
			if p.Offset == nil {
				p.Offset = &model.WorldPoint{}
			}
			p.Offset.WX = snap(rankX[r] + (maxW-fw[id])/2)
			p.Offset.WY = snap(cy[id] - fd[id]/2)
		}
	}
}

func rankSpan(ids []string, fd map[string]float64, gapW float64) float64 {
	ext := 0.0
	for i, id := range ids {
		if i > 0 {
			ext += gapW
		}
		ext += fd[id]
	}
	return ext
}

// sortByKeyStable stable-sorts ids ascending by key[id].
func sortByKeyStable(ids []string, key map[string]float64) {
	for i := 1; i < len(ids); i++ {
		for j := i; j > 0 && key[ids[j]] < key[ids[j-1]]-1e-9; j-- {
			ids[j], ids[j-1] = ids[j-1], ids[j]
		}
	}
}

func medianOf(v []float64) float64 {
	s := append([]float64(nil), v...)
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
	n := len(s)
	if n == 0 {
		return 0
	}
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}

// resolveRank sets each node's centre y to its desired value, then
// sweeps to enforce the minimum centre-to-centre spacing (half-depths +
// gap) in BOTH directions so the rank neither overlaps nor drifts.
func resolveRank(ids []string, want []float64, fd map[string]float64, gapW float64, cy map[string]float64) {
	for i, id := range ids {
		cy[id] = want[i]
	}
	// forward: push down to clear overlaps
	for i := 1; i < len(ids); i++ {
		minGap := fd[ids[i-1]]/2 + fd[ids[i]]/2 + gapW
		if cy[ids[i]] < cy[ids[i-1]]+minGap {
			cy[ids[i]] = cy[ids[i-1]] + minGap
		}
	}
	// backward: pull up where the forward pass overshot past desired
	for i := len(ids) - 2; i >= 0; i-- {
		minGap := fd[ids[i]]/2 + fd[ids[i+1]]/2 + gapW
		if cy[ids[i]] > cy[ids[i+1]]-minGap {
			cy[ids[i]] = cy[ids[i+1]] - minGap
		}
	}
}

// solveContainer resolves one sibling set. Child groups are solved
// first (depth-first) so their footprints are final before this level
// arranges or places them. owner is the group that holds these parts
// (nil at the composite root) — it is the auto-size target.
func solveContainer(parts []*model.CompositePart, lay *model.Layout, owner *model.CompositePart, cell float64, path string, issues *[]model.Issue, isoClearance bool, connectors []*model.Connector, modelAppearance bool, nativeClearance ...bool) {
	strict := len(nativeClearance) > 0 && nativeClearance[0]
	for i, p := range parts {
		if p != nil && model.IsContainerShape(p.Shape) && len(p.Parts) > 0 {
			solveContainer(p.Parts, p.Layout, p, cell, fmt.Sprintf("%s.parts[%d]", path, i), issues, isoClearance, connectors, modelAppearance, strict)
			p.Layout = nil
		}
	}
	scoped := scopeConnectors(parts, connectors)
	if lay != nil && lay.Mode == "auto" && len(scoped) > 0 {
		pinned := map[*model.CompositePart]bool{}
		for _, p := range parts {
			if p != nil && p.Offset != nil {
				pinned[p] = true
			}
		}
		if modelAppearance {
			arrangeSeparatedGraph(parts, scoped, lay, cell, path, issues, strict)
		} else {
			arrangeScopedGraph(parts, scoped, lay, cell, path, issues)
		}
		// Automatic rank alignment can leave all children shifted away from
		// the origin. Remove only that shared empty margin. Authored pins and explicit group footprints remain authoritative.
		if modelAppearance && owner != nil && len(pinned) == 0 &&
			(owner.Geom == nil || owner.Geom.W <= 0 && owner.Geom.D <= 0) {
			minX, minY := math.Inf(1), math.Inf(1)
			for _, p := range parts {
				if p != nil && p.Offset != nil {
					minX = math.Min(minX, p.Offset.WX)
					minY = math.Min(minY, p.Offset.WY)
				}
			}
			if !math.IsInf(minX, 1) {
				for _, p := range parts {
					if p != nil && p.Offset != nil {
						p.Offset.WX -= minX
						p.Offset.WY -= minY
					}
				}
			}
		}
		pad := 40.0
		if lay.Padding != nil {
			pad = *lay.Padding * cell
		}
		maxX, maxY := 0.0, 0.0
		for _, p := range parts {
			if p == nil {
				continue
			}
			if p.Offset == nil {
				p.Offset = &model.WorldPoint{}
			}
			if !pinned[p] {
				p.Offset.WX += pad
				p.Offset.WY += pad
			}
			w, d := scenepkg.PartFootprint(p)
			maxX = math.Max(maxX, p.Offset.WX+w)
			maxY = math.Max(maxY, p.Offset.WY+d)
		}
		if owner != nil {
			ensureGroupFootprint(owner, maxX+pad, maxY+pad, pad)
		}
	} else if lay != nil {
		arrangeContainer(parts, lay, owner, cell, path, issues, isoClearance)
	} else {
		placed := placeSiblings(parts, cell, path, issues)
		switch {
		case owner == nil:
			// scene root — never auto-sized
		case placed:
			autosizeGroup(owner, parts, cell)
		case owner.Geom == nil || owner.Geom.W <= 0 || owner.Geom.D <= 0:
			// children positioned by explicit offsets and the group has no
			// authored footprint (e.g. a group frozen by a drag) — still wrap
			// the slab around them so added/dragged nodes never stick out.
			autosizeManualGroup(owner, parts, cell)
		}
	}
	checkSiblingOverlaps(parts, path, issues)
}

// arrangeContainer lays kids out on row-major tracks. Row and column
// are degenerate grids (cols = n, cols = 1), which makes track packing
// exact for them too: one child per column track means each column is
// exactly that child's width.
func arrangeContainer(parts []*model.CompositePart, lay *model.Layout, owner *model.CompositePart, cell float64, path string, issues *[]model.Issue, isoClearance bool) {
	kids := make([]*model.CompositePart, 0, len(parts))
	for i, p := range parts {
		if p == nil {
			continue
		}
		if p.Place != nil {
			*issues = append(*issues, model.Issue{
				Severity: model.SeverityWarning,
				Path:     fmt.Sprintf("%s.parts[%d].place", path, i),
				Message:  "place is ignored inside a layout container; use offset for fine-tuning",
			})
			p.Place = nil
		}
		kids = append(kids, p)
	}
	if len(kids) == 0 {
		return
	}

	gap := 1.0
	if lay.Gap != nil && *lay.Gap >= 0 {
		gap = *lay.Gap
	}
	pad := gap
	if lay.Padding != nil && *lay.Padding >= 0 {
		pad = *lay.Padding
	}
	gapW, padW := gap*cell, pad*cell
	align := lay.Align
	if align == "" {
		align = "center"
	}

	cols := 0
	switch lay.Mode {
	case "column":
		cols = 1
	case "grid":
		cols = lay.Cols
		if cols <= 0 {
			cols = int(math.Ceil(math.Sqrt(float64(len(kids)))))
		}
	case "ring":
		// v2.4 — hub-and-spoke: kids[0] is the hub at the centre,
		// kids[1..] sit on a world-space circle around it, starting at
		// the back (-y) and proceeding clockwise. The radius keeps one
		// `gap` between the hub's footprint and each satellite's.
		arrangeRing(kids, gapW, padW, owner, path, issues)
		return
	case "row", "", "auto":
		cols = len(kids)
	default:
		*issues = append(*issues, model.Issue{
			Severity: model.SeverityError,
			Path:     path + ".layout.mode",
			Message:  fmt.Sprintf("unknown layout mode %q", lay.Mode),
			Suggest:  model.Nearest(lay.Mode, model.LayoutModes),
		})
		cols = len(kids)
	}
	rows := (len(kids) + cols - 1) / cols

	colW := make([]float64, cols)
	rowD := make([]float64, rows)
	for idx, k := range kids {
		c, r := idx%cols, idx/cols
		w, d := scenepkg.PartFootprint(k)
		if w > colW[c] {
			colW[c] = w
		}
		if d > rowD[r] {
			rowD[r] = d
		}
	}
	colX := make([]float64, cols)
	x := padW
	for c := range colW {
		colX[c] = x
		x += colW[c] + gapW
	}
	rowY := make([]float64, rows)
	y := padW
	for r := range rowD {
		rowY[r] = y
		y += rowD[r] + gapW
	}

	extra := 0.0
	if isoClearance {
		xs, ys := make([]float64, len(kids)), make([]float64, len(kids))
		for idx, k := range kids {
			c, r := idx%cols, idx/cols
			w, d := scenepkg.PartFootprint(k)
			xs[idx] = colX[c] + alignSlack(align, colW[c]-w)
			ys[idx] = rowY[r] + alignSlack(align, rowD[r]-d)
		}
		extra = projectedTrackClearance(kids, xs, ys, cols)
		for c := range colX {
			colX[c] += float64(c) * extra
		}
		for r := range rowY {
			rowY[r] += float64(r) * extra
		}
	}

	for idx, k := range kids {
		c, r := idx%cols, idx/cols
		w, d := scenepkg.PartFootprint(k)
		kx := colX[c] + alignSlack(align, colW[c]-w)
		ky := rowY[r] + alignSlack(align, rowD[r]-d)
		bakeOffset(k, kx, ky)
	}

	if owner != nil {
		contentW := padW*2 - gapW + sumPlusGaps(colW, gapW) + float64(cols-1)*extra
		contentD := padW*2 - gapW + sumPlusGaps(rowD, gapW) + float64(rows-1)*extra
		ensureGroupFootprint(owner, contentW, contentD, padW)
	}
}

// arrangeRing places kids[0] at the centre and kids[1..] on a circle
// with an initial radius (hubSpan + satSpan)/2 + gap, expanded as needed
// to keep every measured footprint pair apart. Satellites are equally spaced,
// first satellite at the back (-y). Positions are normalised so the
// content bbox starts at padding, then the owner auto-sizes.
func arrangeRing(kids []*model.CompositePart, gapW, padW float64, owner *model.CompositePart, path string, issues *[]model.Issue) {
	if len(kids) < 2 {
		*issues = append(*issues, model.Issue{
			Severity: model.SeverityWarning,
			Path:     path + ".layout",
			Message:  "ring layout needs a hub plus at least one satellite; falling back to centre placement",
		})
		if len(kids) == 1 {
			bakeOffset(kids[0], padW, padW)
		}
		return
	}
	hw, hd := scenepkg.PartFootprint(kids[0])
	maxSat := 0.0
	for _, k := range kids[1:] {
		w, d := scenepkg.PartFootprint(k)
		maxSat = math.Max(maxSat, math.Max(w, d))
	}
	radius := ringClearanceRadius(kids, (math.Max(hw, hd)+maxSat)/2+gapW, gapW)
	n := len(kids) - 1

	// Top-left positions relative to the hub centre at (0, 0).
	xs := make([]float64, len(kids))
	ys := make([]float64, len(kids))
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for i, k := range kids {
		w, d := scenepkg.PartFootprint(k)
		cx, cy := 0.0, 0.0
		if i > 0 {
			theta := -math.Pi/2 + 2*math.Pi*float64(i-1)/float64(n)
			cx, cy = radius*math.Cos(theta), radius*math.Sin(theta)
		}
		xs[i], ys[i] = cx-w/2, cy-d/2
		minX, minY = math.Min(minX, xs[i]), math.Min(minY, ys[i])
		maxX, maxY = math.Max(maxX, xs[i]+w), math.Max(maxY, ys[i]+d)
	}
	for i, k := range kids {
		bakeOffset(k, xs[i]-minX+padW, ys[i]-minY+padW)
	}
	if owner != nil {
		ensureGroupFootprint(owner, (maxX-minX)+2*padW, (maxY-minY)+2*padW, padW)
	}
}

func sumPlusGaps(tracks []float64, gapW float64) float64 {
	total := 0.0
	for _, t := range tracks {
		total += t + gapW
	}
	return total
}

func alignSlack(align string, slack float64) float64 {
	if slack <= 0 {
		return 0
	}
	switch align {
	case "start":
		return 0
	case "end":
		return slack
	default: // center
		return slack / 2
	}
}

// bakeOffset writes a solved position into the part. The author's own
// Offset (if any) survives as a fine-tune delta on top.
func bakeOffset(p *model.CompositePart, x, y float64) {
	if p.Offset == nil {
		p.Offset = &model.WorldPoint{}
	}
	p.Offset.WX += x
	p.Offset.WY += y
}

// ensureFootprint grows/sets the owner group's Geom so the substrate
// wraps the arranged content. Explicit author dimensions win.
func ensureFootprint(owner *model.CompositePart, w, d float64) {
	if owner.Geom == nil {
		owner.Geom = &model.Geom{}
	}
	if owner.Geom.W <= 0 {
		owner.Geom.W = w
	}
	if owner.Geom.D <= 0 {
		owner.Geom.D = d
	}
}

// ensureGroupFootprint is ensureFootprint after reserving room for the group's
// own caption, so an auto-sized slab grows to fit its label instead of letting
// the caption overrun the slab or sit on the front row of children.
func ensureGroupFootprint(owner *model.CompositePart, w, d, padW float64) {
	w, d = LabelReservedFootprint(owner, w, d, padW)
	ensureFootprint(owner, w, d)
}

// LabelReservedFootprint reserves the same caption style and measured text
// used by lowering and SVG, including explicit multiline and CJK captions.
func LabelReservedFootprint(owner *model.CompositePart, w, d, padW float64) (float64, float64) {
	if owner == nil || strings.TrimSpace(owner.Label) == "" || len(owner.Parts) == 0 {
		return w, d
	}
	text := scenepkg.GroupCaptionText(owner)
	block := textmetrics.LayoutFreeText(owner.Label, text.Family, text.Weight, *text.Size)
	if needW := 28 + block.MaxX - block.MinX; needW > w {
		w = needW
	}
	if band := 14 + block.MaxY - block.MinY; band > padW {
		d += band - padW
	}
	return w, d
}

// placeSiblings solves the place graph for one sibling set. Returns
// whether any part used place (callers auto-size groups only then, so
// pure-offset legacy documents render byte-identically).
func placeSiblings(parts []*model.CompositePart, cell float64, path string, issues *[]model.Issue) bool {
	any := false
	for _, p := range parts {
		if p != nil && p.Place != nil {
			any = true
		}
	}
	if !any {
		return false
	}

	byID := map[string]*model.CompositePart{}
	idxOf := map[*model.CompositePart]int{}
	for i, p := range parts {
		if p == nil {
			continue
		}
		idxOf[p] = i
		if p.ID != "" {
			byID[p.ID] = p
		}
	}

	// DFS solve with memo + on-stack cycle detection. pos holds each
	// part's FINAL position (solved constraint + author delta), so
	// dependents follow when the author fine-tunes a reference part.
	pos := map[*model.CompositePart][3]float64{}
	const (
		stUnseen = 0
		stOnPath = 1
		stDone   = 2
	)
	state := map[*model.CompositePart]int{}

	var solve func(p *model.CompositePart) [3]float64
	solve = func(p *model.CompositePart) [3]float64 {
		if state[p] == stDone {
			return pos[p]
		}
		ppath := fmt.Sprintf("%s.parts[%d].place", path, idxOf[p])
		dx, dy, dz := 0.0, 0.0, 0.0
		if p.Offset != nil {
			dx, dy, dz = p.Offset.WX, p.Offset.WY, p.Offset.WZ
		}
		if p.Place == nil {
			pos[p] = [3]float64{dx, dy, dz}
			state[p] = stDone
			return pos[p]
		}
		if state[p] == stOnPath {
			*issues = append(*issues, model.Issue{
				Severity: model.SeverityError,
				Path:     ppath,
				Message:  "place relations form a cycle; falling back to offset for this part",
			})
			pos[p] = [3]float64{dx, dy, dz}
			state[p] = stDone
			return pos[p]
		}
		state[p] = stOnPath

		pl := p.Place
		gap := 1.0
		if pl.Gap != nil && *pl.Gap >= 0 {
			gap = *pl.Gap
		}
		gapX, gapY := gap, gap
		if pl.GapX != nil && *pl.GapX >= 0 {
			gapX = *pl.GapX
		}
		if pl.GapY != nil && *pl.GapY >= 0 {
			gapY = *pl.GapY
		}
		gapXW, gapYW := gapX*cell, gapY*cell
		align := pl.Align
		if align == "" {
			align = "center"
		}

		if pl.RightOf != "" && pl.LeftOf != "" {
			*issues = append(*issues, model.Issue{
				Severity: model.SeverityError,
				Path:     ppath,
				Message:  "rightOf and leftOf are mutually exclusive; using rightOf",
			})
			pl.LeftOf = ""
		}
		if pl.InFrontOf != "" && pl.Behind != "" {
			*issues = append(*issues, model.Issue{
				Severity: model.SeverityError,
				Path:     ppath,
				Message:  "inFrontOf and behind are mutually exclusive; using inFrontOf",
			})
			pl.Behind = ""
		}

		resolveRef := func(field, ref string) *model.CompositePart {
			r, ok := byID[ref]
			if !ok {
				*issues = append(*issues, model.Issue{
					Severity: model.SeverityError,
					Path:     ppath + "." + field,
					Message:  fmt.Sprintf("place.%s references %q which is not a sibling part id", field, ref),
					Suggest:  nearestSibling(ref, byID),
				})
				return nil
			}
			if r == p {
				*issues = append(*issues, model.Issue{
					Severity: model.SeverityError,
					Path:     ppath + "." + field,
					Message:  fmt.Sprintf("place.%s references the part itself", field),
				})
				return nil
			}
			return r
		}

		w, d := scenepkg.PartFootprint(p)
		x, y, z := 0.0, 0.0, 0.0
		xConstrained, yConstrained, zConstrained := false, false, false
		var xRef, yRef, zRef *model.CompositePart

		if pl.RightOf != "" {
			if r := resolveRef("rightOf", pl.RightOf); r != nil {
				rp := solve(r)
				rw, _ := scenepkg.PartFootprint(r)
				x = rp[0] + rw + gapXW
				xConstrained, xRef = true, r
			}
		} else if pl.LeftOf != "" {
			if r := resolveRef("leftOf", pl.LeftOf); r != nil {
				rp := solve(r)
				x = rp[0] - gapXW - w
				xConstrained, xRef = true, r
			}
		}
		if pl.InFrontOf != "" {
			if r := resolveRef("inFrontOf", pl.InFrontOf); r != nil {
				rp := solve(r)
				_, rd := scenepkg.PartFootprint(r)
				y = rp[1] + rd + gapYW
				yConstrained, yRef = true, r
			}
		} else if pl.Behind != "" {
			if r := resolveRef("behind", pl.Behind); r != nil {
				rp := solve(r)
				y = rp[1] - gapYW - d
				yConstrained, yRef = true, r
			}
		}
		// v2.4 — above: sit flush ON TOP of the sibling (z = its top).
		if pl.Above != "" {
			if r := resolveRef("above", pl.Above); r != nil {
				rp := solve(r)
				z = rp[2] + scenepkg.PartHeight(r)
				zConstrained, zRef = true, r
			}
		}

		// Unpinned ground axes align to a reference: prefer the
		// same-plane constraint's ref, else the above-ref (so a bare
		// `above:` centres the part on its base).
		if !xConstrained {
			if ref := firstRef(yRef, zRef); ref != nil {
				rp := solve(ref)
				rw, _ := scenepkg.PartFootprint(ref)
				x = rp[0] + alignTrack(align, rw, w)
			}
		}
		if !yConstrained {
			if ref := firstRef(xRef, zRef); ref != nil {
				rp := solve(ref)
				_, rd := scenepkg.PartFootprint(ref)
				y = rp[1] + alignTrack(align, rd, d)
			}
		}

		// Author offset degrades to a fine-tune delta on top of the
		// solved (or aligned) position. An axis with no constraint and
		// no alignment falls back to the delta alone, matching the
		// pre-place behavior.
		x += dx
		y += dy
		z += dz
		_ = zConstrained

		pos[p] = [3]float64{x, y, z}
		state[p] = stDone
		p.Offset = &model.WorldPoint{WX: x, WY: y, WZ: z}
		p.Place = nil
		return pos[p]
	}

	for _, p := range parts {
		if p != nil {
			solve(p)
		}
	}
	return true
}

func firstRef(refs ...*model.CompositePart) *model.CompositePart {
	for _, r := range refs {
		if r != nil {
			return r
		}
	}
	return nil
}

func alignTrack(align string, refSpan, span float64) float64 {
	switch align {
	case "start":
		return 0
	case "end":
		return refSpan - span
	default: // center
		return (refSpan - span) / 2
	}
}

func nearestSibling(bad string, byID map[string]*model.CompositePart) string {
	cand := make([]string, 0, len(byID))
	for id := range byID {
		cand = append(cand, id)
	}
	return model.Nearest(bad, cand)
}

// autosizeGroup wraps a place-arranged group around its children: the
// content bbox is normalised to start at one padding cell from the
// substrate edge, and missing Geom dimensions are derived. Explicit
// author dimensions are respected (no shrink, no shift skip — children
// still normalise so place chains that went negative stay on-board).
func autosizeGroup(owner *model.CompositePart, parts []*model.CompositePart, cell float64) {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, p := range parts {
		if p == nil {
			continue
		}
		x, y := 0.0, 0.0
		if p.Offset != nil {
			x, y = p.Offset.WX, p.Offset.WY
		}
		w, d := scenepkg.PartFootprint(p)
		minX, minY = math.Min(minX, x), math.Min(minY, y)
		maxX, maxY = math.Max(maxX, x+w), math.Max(maxY, y+d)
	}
	if math.IsInf(minX, 1) {
		return
	}
	padW := cell
	for _, p := range parts {
		if p == nil {
			continue
		}
		bakeOffset(p, padW-minX, padW-minY)
	}
	ensureGroupFootprint(owner, (maxX-minX)+2*padW, (maxY-minY)+2*padW, padW)
}

// autosizeManualGroup wraps a group whose children are positioned by explicit
// offsets (no layout/place) — typically a group frozen by a drag. Like
// autosizeGroup it normalises children to a padding inset and derives the
// footprint, but it ALSO shifts the owner's own offset by the inverse, so the
// children don't move on screen — the frozen group stays put and its slab just
// grows to contain them. Only called when the owner has no authored geom.w/d.
func autosizeManualGroup(owner *model.CompositePart, parts []*model.CompositePart, cell float64) {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, p := range parts {
		if p == nil {
			continue
		}
		x, y := 0.0, 0.0
		if p.Offset != nil {
			x, y = p.Offset.WX, p.Offset.WY
		}
		w, d := scenepkg.PartFootprint(p)
		minX, minY = math.Min(minX, x), math.Min(minY, y)
		maxX, maxY = math.Max(maxX, x+w), math.Max(maxY, y+d)
	}
	if math.IsInf(minX, 1) {
		return
	}
	pad := cell
	sx, sy := pad-minX, pad-minY
	for _, p := range parts {
		if p != nil {
			bakeOffset(p, sx, sy)
		}
	}
	if owner.Offset != nil { // keep an already-positioned (frozen) group put
		owner.Offset.WX -= sx
		owner.Offset.WY -= sy
	}
	ensureGroupFootprint(owner, (maxX-minX)+2*pad, (maxY-minY)+2*pad, pad)
}

// checkSiblingOverlaps warns when two siblings' boxes intersect in
// BOTH the ground plane and the z extent (ground overlap alone is fine
// — stacking a part on top of another is a legitimate composition).
func checkSiblingOverlaps(parts []*model.CompositePart, path string, issues *[]model.Issue) {
	type box struct {
		idx            int
		id             string
		x0, y0, x1, y1 float64
		z0, z1         float64
	}
	boxes := make([]box, 0, len(parts))
	for i, p := range parts {
		if p == nil || scenepkg.IsGhostPart(p) {
			continue
		}
		x, y, z := 0.0, 0.0, 0.0
		if p.Offset != nil {
			x, y, z = p.Offset.WX, p.Offset.WY, p.Offset.WZ
		}
		w, d := scenepkg.PartFootprint(p)
		name := p.ID
		if name == "" {
			name = fmt.Sprintf("parts[%d]", i)
		}
		boxes = append(boxes, box{
			idx: i, id: name,
			x0: x, y0: y, x1: x + w, y1: y + d,
			z0: z, z1: z + scenepkg.PartHeight(p),
		})
	}
	const eps = 0.01
	for i := 0; i < len(boxes); i++ {
		for j := i + 1; j < len(boxes); j++ {
			a, b := boxes[i], boxes[j]
			ox := math.Min(a.x1, b.x1) - math.Max(a.x0, b.x0)
			oy := math.Min(a.y1, b.y1) - math.Max(a.y0, b.y0)
			oz := math.Min(a.z1, b.z1) - math.Max(a.z0, b.z0)
			if ox > eps && oy > eps && oz > eps {
				*issues = append(*issues, model.Issue{
					Severity: model.SeverityWarning,
					Path:     fmt.Sprintf("%s.parts[%d]", path, b.idx),
					Message: fmt.Sprintf("%q overlaps sibling %q by %.0f×%.0f world units; increase gap or move it",
						b.id, a.id, ox, oy),
				})
			}
		}
	}
}

// LayoutIssues runs the solver against a throwaway clone of the node's
// parts tree so Validate can report layout errors/warnings without
// mutating the author's document.
func LayoutIssues(n *model.Node, canvas *model.Canvas) []model.Issue {
	if n == nil || n.Shape != "composite" {
		return nil
	}
	clone := scenepkg.CloneSceneForEval(n)
	return ApplyLayout(clone, canvas)
}

// ResolvePartOffset returns the solved parent-relative Offset, excluding the
// separately authored grid Position. Text edits can add a drag/duplicate delta
// without baking the grid or parent's transform twice. Operates on a clone.
func ResolvePartOffset(doc *model.Document, id string) (wx, wy, wz float64, ok bool) {
	if doc == nil {
		return 0, 0, 0, false
	}
	scene := doc.Scene()
	if scene == nil {
		return 0, 0, 0, false
	}
	scene = ResolvedLayout(scene, doc.Canvas)
	var found *model.CompositePart
	var walk func(ps []*model.CompositePart)
	walk = func(ps []*model.CompositePart) {
		for _, p := range ps {
			if p == nil || found != nil {
				continue
			}
			if p.ID == id {
				found = p
				return
			}
			walk(p.Parts)
		}
	}
	walk(scene.Parts)
	if found == nil {
		return 0, 0, 0, false
	}
	if found.Offset == nil {
		return 0, 0, 0, true
	}
	return found.Offset.WX, found.Offset.WY, found.Offset.WZ, true
}

// ResolvePartGeom returns the part's resolved width/depth/height AFTER layout.
// For an auto-sized container (a group with no authored geom.w/d) this is the
// size the solver computed to wrap its children — what the canvas actually
// draws — so Studio can show "auto 380" instead of a bare blank that reads as
// "missing". Returns ok=false if the part isn't found.
func ResolvePartGeom(doc *model.Document, id string) (w, d, h float64, ok bool) {
	if doc == nil {
		return 0, 0, 0, false
	}
	scene := doc.Scene()
	if scene == nil {
		return 0, 0, 0, false
	}
	scene = ResolvedLayout(scene, doc.Canvas)
	var found *model.CompositePart
	var walk func(ps []*model.CompositePart)
	walk = func(ps []*model.CompositePart) {
		for _, p := range ps {
			if p == nil || found != nil {
				continue
			}
			if p.ID == id {
				found = p
				return
			}
			walk(p.Parts)
		}
	}
	walk(scene.Parts)
	if found == nil {
		return 0, 0, 0, false
	}
	w, d, h = scenepkg.PartDimensions(found)
	return w, d, h, true
}

// ConnectorBend returns the current bend of the ci-th connector on the
// document's scene (0,0 if unset). Used to accumulate edge drags.
func ConnectorBend(doc *model.Document, ci int) (wx, wy float64) {
	if doc == nil {
		return 0, 0
	}
	scene := doc.Scene()
	if scene == nil || ci < 0 || ci >= len(scene.Connectors) {
		return 0, 0
	}
	if b := scene.Connectors[ci].Bend; b != nil {
		return b.WX, b.WY
	}
	return 0, 0
}

// SceneIsAuto reports whether the document's scene is still under
// connector-driven auto-layout (layout: {mode: auto}). The Studio drag
// endpoint uses this to decide whether a manual move must first FREEZE
// the scene into explicit coordinates (drawio model: once the user
// takes manual control, the engine stops deciding positions).
func SceneIsAuto(doc *model.Document) bool {
	if doc == nil {
		return false
	}
	s := doc.Scene()
	return s != nil && s.Layout != nil && s.Layout.Mode == "auto"
}

// SceneNeedsFreeze reports whether the engine still decides any
// root-part position — a root layout of ANY mode (auto / ring / grid /
// row / column) or any root part positioned by `place`. The Studio
// drag endpoint freezes such a scene into explicit coordinates on the
// first manual move. A scene with no root layout and no root place is
// already manual — nothing to freeze.
func SceneNeedsFreeze(doc *model.Document) bool {
	if doc == nil {
		return false
	}
	s := doc.Scene()
	if s == nil {
		return false
	}
	if s.Layout != nil {
		return true
	}
	for _, p := range s.Parts {
		if p != nil && p.Place != nil {
			return true
		}
	}
	return false
}

// ResolveChildOffsets runs layout and returns the resolved offsets (relative to
// the group) of a group's DIRECT children, keyed by id — the nested analogue of
// ResolveAllOffsets, used to freeze a layout group when one of its children is
// dragged so the rest keep their spots.
func ResolveChildOffsets(doc *model.Document, groupID string) map[string][3]float64 {
	out := map[string][3]float64{}
	if doc == nil {
		return out
	}
	scene := doc.Scene()
	if scene == nil {
		return out
	}
	scene = ResolvedLayout(scene, doc.Canvas)
	var grp *model.CompositePart
	var walk func(ps []*model.CompositePart)
	walk = func(ps []*model.CompositePart) {
		for _, p := range ps {
			if p == nil || grp != nil {
				continue
			}
			if p.ID == groupID {
				grp = p
				return
			}
			walk(p.Parts)
		}
	}
	walk(scene.Parts)
	if grp == nil {
		return out
	}
	for _, c := range grp.Parts {
		if c == nil || c.ID == "" {
			continue
		}
		if c.Offset != nil {
			out[c.ID] = [3]float64{c.Offset.WX, c.Offset.WY, c.Offset.WZ}
		} else {
			out[c.ID] = [3]float64{0, 0, 0}
		}
	}
	return out
}

// GroupHasLayout reports whether the named container arranges its children with
// a layout (so a child drag must first freeze that group).
func GroupHasLayout(doc *model.Document, groupID string) bool {
	if doc == nil {
		return false
	}
	scene := doc.Scene()
	if scene == nil {
		return false
	}
	var found bool
	var walk func(ps []*model.CompositePart)
	walk = func(ps []*model.CompositePart) {
		for _, p := range ps {
			if p == nil || found {
				continue
			}
			if p.ID == groupID {
				found = p.Layout != nil
				return
			}
			walk(p.Parts)
		}
	}
	walk(scene.Parts)
	return found
}

// ResolveAllOffsets runs layout on the scene and returns every
// ROOT-level part's resolved world (wx, wy) keyed by id. Used to bake
// an auto-layout scene into explicit per-node coordinates on the first
// manual drag, so subsequent renders never re-flow.
func ResolveAllOffsets(doc *model.Document) map[string][3]float64 {
	out := map[string][3]float64{}
	if doc == nil {
		return out
	}
	s := doc.Scene()
	if s == nil {
		return out
	}
	s = ResolvedLayout(s, doc.Canvas)
	for _, p := range s.Parts {
		if p == nil || p.ID == "" {
			continue
		}
		if p.Offset != nil {
			out[p.ID] = [3]float64{p.Offset.WX, p.Offset.WY, p.Offset.WZ}
		} else {
			out[p.ID] = [3]float64{0, 0, 0}
		}
	}
	return out
}

func hasNestedParts(parts []*model.CompositePart) bool {
	for _, p := range parts {
		if p != nil && len(p.Parts) > 0 {
			return true
		}
	}
	return false
}
