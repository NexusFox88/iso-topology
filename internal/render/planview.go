package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	"github.com/MarkovWangRR/iso-topology/internal/layout"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/quality"
	"github.com/MarkovWangRR/iso-topology/internal/routing"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
	"github.com/MarkovWangRR/iso-topology/internal/style"
	"github.com/MarkovWangRR/iso-topology/internal/svgdoc"
)

// BuildPlanModel resolves a scene to its flat geometry with the scorecard-
// guided router (the better out-of-box default).
func BuildPlanModel(n *model.Node, theme *model.Theme, canvas *model.Canvas) (rects []geometry.PlanRect, byID map[string]geometry.PlanRect, edges []scene.PlanEdge) {
	return BuildPlanModelOpt(n, theme, canvas, true)
}

// BuildPlanModelOpt resolves footprint rects (planCollect order, containers
// before children), an id index, and the routed edges. With optimize=false it
// uses the baseline dominant-axis router; with optimize=true it picks, per edge,
// the candidate route that minimises the scorecard cost (tunnelling, crossings,
// bends, length) against the nodes and the edges placed so far. The two modes
// share everything else, so an A/B holds node positions fixed and varies only
// the routing decision.
func ResolvedPlanGeometry(n *model.Node, theme *model.Theme, canvas *model.Canvas) (*model.Node, []geometry.PlanRect) {
	n = layout.ResolvedLayout(n, canvas)
	var rects []geometry.PlanRect
	if n.Shape == "composite" {
		planCollect(n.Parts, 0, 0, 0, theme, &rects, n.GridStep)
	} else {
		st := style.ResolveStyleWithRole(theme, n.Shape, n.Role, n.Preset, n.Style)
		w, d, h := PlanDims(n.Shape, n.Geom)
		rects = append(rects, PlanRectFor(n.Label, n.Label, 0, 0, 0, w, d, h, n.Shape, st, false))
	}
	return n, rects
}

func BuildPlanModelOpt(n *model.Node, theme *model.Theme, canvas *model.Canvas, optimize bool) (rects []geometry.PlanRect, byID map[string]geometry.PlanRect, edges []scene.PlanEdge) {
	p := ResolvePlanScene(n, theme, canvas, optimize, false)
	return p.Rects, p.byID, p.Edges
}

// Keep the original router available as the complete compatibility baseline.
// Refinement only replaces fully verified automatic routes.
func BuildPlanModelBase(n *model.Node, theme *model.Theme, canvas *model.Canvas, optimize bool) (rects []geometry.PlanRect, byID map[string]geometry.PlanRect, edges []scene.PlanEdge) {
	n, rects = ResolvedPlanGeometry(n, theme, canvas)
	byID, edges = routePlanGeometry(n, rects, optimize)
	return
}

func routePlanGeometry(n *model.Node, rects []geometry.PlanRect, optimize bool) (byID map[string]geometry.PlanRect, edges []scene.PlanEdge) {
	byID = map[string]geometry.PlanRect{}
	var leaves []geometry.PlanRect
	for _, r := range rects {
		if r.Id != "" {
			byID[r.Id] = r
		}
		if !r.Container {
			leaves = append(leaves, r)
		}
	}
	var placed [][][2]float64
	for ci, c := range n.Connectors {
		if c == nil {
			continue
		}
		fr, okF := byID[model.ConnectorTarget(c.From)]
		to, okT := byID[model.ConnectorTarget(c.To)]
		// Plan collapses the displayed stack, but replica references still
		// connect to that footprint instead of silently losing the edge.
		if !okF {
			fr, okF = byID[scene.StackBase(model.ConnectorTarget(c.From))]
		}
		if !okT {
			to, okT = byID[scene.StackBase(model.ConnectorTarget(c.To))]
		}
		if !okF || !okT {
			continue // dangling endpoint — Validate already flags it
		}
		var pts [][2]float64
		switch {
		case len(c.Waypoints3D) > 0 && (c.Routing == "orthogonal" || c.Routing == "orthogonal2"):
			a, b := routing.PlanConnectionPort(fr, to, c.From), routing.PlanConnectionPort(to, fr, c.To)
			path := [][3]float64{{a.WX, a.WY, 0}}
			for _, wp := range c.Waypoints3D {
				path = append(path, [3]float64{wp.WX, wp.WY, 0})
			}
			path = append(path, [3]float64{b.WX, b.WY, 0})
			for _, p := range routing.OrthogonalThread3D(path) {
				pts = append(pts, [2]float64{p[0], p[1]})
			}
		case routing.IsFixedPortRef(c.From) || routing.IsFixedPortRef(c.To):
			pts = routing.PlanFixedPortRoute(fr, to, c, leaves, placed)
		case c.Routing == "straight":
			// A straight connector renders as a direct line, so it must be
			// SCORED as one — not the orthogonal staircase the router would pick.
			// Otherwise two crossing straight diagonals (or a line tunnelling a
			// node) read as clean, because the staircase avoids what the straight
			// line does not.
			pts = [][2]float64{
				{fr.X + fr.W/2, fr.Y + fr.D/2},
				{to.X + to.W/2, to.Y + to.D/2},
			}
		case optimize:
			pts = SelectRoute(fr, to, leaves, placed)
		default:
			pts = planRoute(fr, to)
		}
		placed = append(placed, pts)
		edges = append(edges, scene.PlanEdge{Ci: ci, C: c, From: fr, To: to, Pts: pts})
	}
	return
}

// SelectRoute picks the candidate route with the lowest scorecard cost given
// the node obstacles and the routes already placed this pass.
func SelectRoute(fr, to geometry.PlanRect, nodes []geometry.PlanRect, placed [][][2]float64) [][2]float64 {
	best := planRoute(fr, to)
	bestCost := math.Inf(1)
	if routing.PlanAttachmentsValid(best, fr, to) {
		bestCost = routing.RouteCost(best, fr, to, nodes, placed)
	}
	for _, cand := range routing.PlanRouteCandidates(fr, to) {
		if !routing.PlanAttachmentsValid(cand, fr, to) {
			continue
		}
		if cost := routing.RouteCost(cand, fr, to, nodes, placed); cost < bestCost {
			best, bestCost = cand, cost
		}
	}
	return best
}

// RenderPlan emits the top-down plan SVG for a scene. A nil or empty scene
// yields "". Non-composite single nodes render as a single footprint.
func RenderPlan(n *model.Node, theme *model.Theme, canvas *model.Canvas, _ []*model.Annotation) string {
	return RenderPlanWithDiagnostics(n, theme, canvas, nil)
}

// RenderPlan does the work; a non-nil report overlays its findings (crossings,
// Edges through nodes) in red on top of the diagram.
func RenderPlanWithDiagnostics(n *model.Node, theme *model.Theme, canvas *model.Canvas, hl *quality.PlanReport) string {
	return renderPlanObserved(n, theme, canvas, hl, nil)
}

func renderPlanObserved(n *model.Node, theme *model.Theme, canvas *model.Canvas, hl *quality.PlanReport, labels *[]routing.ConnectorLabelRecord, conflicts ...bool) string {
	return renderPlanContentObserved(n, theme, canvas, hl, labels, nil, conflicts...)
}

func renderPlanContentObserved(n *model.Node, theme *model.Theme, canvas *model.Canvas, hl *quality.PlanReport, labels *[]routing.ConnectorLabelRecord, titles *[]routing.PlanLabel, conflicts ...bool) string {
	collectConflicts := labels != nil && len(conflicts) > 0 && conflicts[0]
	if n == nil {
		return ""
	}
	p := ResolvePlanScene(n, theme, canvas, true, collectConflicts)
	return RenderResolvedPlan(p, canvas, hl, labels, titles)
}

func RenderResolvedPlan(p *resolvedPlanScene, canvas *model.Canvas, hl *quality.PlanReport, labels *[]routing.ConnectorLabelRecord, titles *[]routing.PlanLabel) string {
	rects, edges := p.Rects, p.Edges
	if len(rects) == 0 {
		return ""
	}

	ox, oy, W, H := p.ox, p.oy, p.width, p.height
	tx := func(x float64) float64 { return x + ox }
	ty := func(y float64) float64 { return y + oy }
	content := p.LayoutContent()
	collectConflicts := p.details

	var sb strings.Builder
	fmt.Fprintf(&sb,
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.2f %.2f" width="%.2f" height="%.2f" font-family="Inter,system-ui,sans-serif" data-projection="top" data-scene-tx="%.4f" data-scene-ty="%.4f">`,
		W, H, W, H, tx(0), ty(0))

	// Background + arrowhead marker.
	bg := "#ffffff"
	if canvas != nil && canvas.Background != "" {
		bg = canvas.Background
	}
	// Connector ink is a saturated dark slate that pops on the light lane
	// substrates and white boxes; a light CASING (drawn under each line, see
	// below) carries it across the dark gaps between lanes. This dark-line +
	// light-halo pair stays legible on every background the route crosses —
	// the iso author stroke colours, tuned for 3D faces, would vanish on one.
	edgeInk := "#27364b"
	fmt.Fprintf(&sb, `<rect x="0" y="0" width="%.2f" height="%.2f" fill="%s"/>`, W, H, svgdoc.PlanEsc(bg))
	fmt.Fprintf(&sb, `<defs><marker id="planarrow" viewBox="0 0 10 10" refX="8.5" refY="5" markerWidth="9" markerHeight="9" orient="auto-start-reverse"><path d="M0,0 L10,5 L0,10 z" fill="%s"/></marker></defs>`, edgeInk)

	texts := content.Texts
	fonts := map[string]bool{}
	drawRect := func(i int, r geometry.PlanRect) {
		if r.Id != "" {
			fmt.Fprintf(&sb, `<g data-part-id="%s">`, svgdoc.PlanEsc(r.Id))
			defer sb.WriteString(`</g>`)
		}
		px, py := tx(r.X), ty(r.Y)
		fill := r.Fill
		dash := ""
		if r.Boundary {
			dash = ` stroke-dasharray="6 4"`
			fill = "none"
		}
		fmt.Fprintf(&sb,
			`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="%.1f" ry="%.1f" fill="%s" stroke="%s" stroke-width="%.1f"%s/>`,
			px, py, r.W, r.D, style.PlanRadius, style.PlanRadius, svgdoc.PlanEsc(fill), svgdoc.PlanEsc(r.Stroke), style.PlanLineW(r), dash)
		if r.Label == "" {
			return
		}
		if titles != nil {
			record := texts[i].Record
			// Routing gates need detailed conflicts even for a light preview.
			// Preserve that internal proof without publishing report-only data.
			if !collectConflicts && record.Placement != nil && len(record.Placement.Conflicts) > 0 {
				placement := *record.Placement
				placement.Conflicts = nil
				record.Placement = &placement
			}
			*titles = append(*titles, record)
		}
		if texts[i].Font != nil {
			emitPlanLabel(&sb, texts[i], r.TextColor, fonts)
			return
		}
		if r.Container {
			// lane label hugs the top-left, inside the child-free padding strip.
			fmt.Fprintf(&sb,
				`<text x="%.2f" y="%.2f" font-size="%.1f" font-weight="600" fill="%s">%s</text>`,
				px+8, py+16, style.PlanFontTitle, svgdoc.PlanEsc(r.TextColor), svgdoc.PlanEsc(r.Label))
		} else {
			fmt.Fprintf(&sb,
				`<text x="%.2f" y="%.2f" font-size="%.1f" text-anchor="middle" dominant-baseline="central" fill="%s">%s</text>`,
				px+r.W/2, py+r.D/2, style.PlanFontLabel, svgdoc.PlanEsc(r.TextColor), svgdoc.PlanEsc(r.Label))
		}
	}

	// Paint order: substrates → connectors → leaf boxes → connector labels, so
	// Routes tuck BEHIND the node boxes (no lines crossing labels) while the
	// pills stay on top. Containers come first in `rects` (planCollect order).
	for i, r := range rects {
		if r.Container {
			drawRect(i, r)
		}
	}

	for _, e := range edges {
		stroke, casing, sw, dash := routing.PlanEdgeStyle(e.C)
		path := PlanPathStr(e.Pts, tx, ty)
		head := ` marker-end="url(#planarrow)"`
		if e.C.Arrow == "none" {
			head = ""
		}
		if dash == "" {
			fmt.Fprintf(&sb, `<path d="%s" fill="none" stroke="%s" stroke-width="%.2f" stroke-linecap="round" stroke-linejoin="round"/>`, path, svgdoc.PlanEsc(casing), sw+3)
		}
		fmt.Fprintf(&sb, `<path d="%s" fill="none" stroke="%s" stroke-width="%.2f" stroke-linecap="round" stroke-linejoin="round"%s%s/>`, path, svgdoc.PlanEsc(stroke), sw, dash, head)
	}
	for i, r := range rects {
		if !r.Container {
			drawRect(i, r)
		}
	}
	for _, p := range content.Pills {
		emitPlanLegacyPill(&sb, p)
	}
	measuredBounds := content.Bounds
	var measuredRecords []routing.ConnectorLabelRecord
	for i, req := range content.Requests {
		bg, ink := req.C.LabelBg, req.C.LabelColor
		if bg == "" {
			bg = "#ffffff"
		}
		if ink == "" {
			ink = "#334155"
		}
		label := emitConnectorText(&sb, req, content.Placements[i], bg, ink, fonts)
		if content.HasTitleInk {
			label.Typography.Scope += ",plan-title-ink-aabb"
		}
		measuredRecords = append(measuredRecords, routing.ConnectorLabelRecord{ConnectorIndex: req.Index, Label: label})
		if labels != nil {
			*labels = append(*labels, routing.ConnectorLabelRecord{ConnectorIndex: req.Index, Label: label})
		}
		measuredBounds = append(measuredBounds, routing.ConnectorLabelRect(label))
	}

	// Evaluation overlay: redraw each through-node edge in red, then mark every
	// crossing with a red ✕, so layout problems jump out on the diagram.
	if hl != nil {
		for _, pe := range hl.ProblemEdges {
			fmt.Fprintf(&sb,
				`<path d="%s" fill="none" stroke="#e11d48" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" stroke-dasharray="5 4"/>`,
				PlanPathStr(pe.Pts, tx, ty))
		}
		for _, x := range hl.CrossingsAt {
			cx, cy := tx(x.X), ty(x.Y)
			fmt.Fprintf(&sb,
				`<path d="M%.2f %.2f L%.2f %.2f M%.2f %.2f L%.2f %.2f" stroke="#e11d48" stroke-width="2.4" stroke-linecap="round"/>`,
				cx-5, cy-5, cx+5, cy+5, cx-5, cy+5, cx+5, cy-5)
		}
	}

	sb.WriteString(`</svg>`)
	svg := FinishConnectorText(sb.String(), measuredRecords)
	if collectConflicts {
		routing.ObserveConnectorTextConflicts(measuredRecords, content.Targets, content.Strokes)
	}
	if len(measuredBounds) > 0 {
		// Let viewport growth resize the existing backdrop, including dark canvases.
		svg = strings.Replace(svg, `<rect x="0" y="0"`, `<rect data-layer="canvas-bg" x="0" y="0"`, 1)
	}
	for _, r := range measuredBounds {
		svg = svgdoc.GrowViewBoxAround(svg, svgdoc.MinSvgRect{MinX: r.X0 - 16, MinY: r.Y0 - 16, MaxX: r.X1 + 16, MaxY: r.Y1 + 16})
	}
	ar := 16.0 / 10.0
	if canvas != nil && canvas.AspectRatio != 0 {
		ar = canvas.AspectRatio
	}
	return svgdoc.CeilOuterDims(svgdoc.EnforceAspectRatio(svg, ar))
}

// planCollect walks the part tree, accumulating each part's ABSOLUTE world
// corner (parent corner + own resolved offset). applyLayout has already filled
// in computed footprints (auto-sized containers included) and parent-relative
// offsets, so a plain accumulation is exact.
func planCollect(parts []*model.CompositePart, ox, oy, oz float64, theme *model.Theme, out *[]geometry.PlanRect, grid ...float64) {
	gridStep := 0.0
	if len(grid) > 0 {
		gridStep = grid[0]
	}
	planCollectAt(parts, ox, oy, oz, theme, out, gridStep, -1)
}

func planCollectAt(parts []*model.CompositePart, ox, oy, oz float64, theme *model.Theme, out *[]geometry.PlanRect, gridStep float64, parent int) {
	for _, p := range parts {
		if p == nil {
			continue
		}
		x, y, z := scene.PartLocalOffset(p, gridStep)
		x, y, z = x+ox, y+oy, z+oz
		w, d, h := PlanDims(p.Shape, p.Geom)
		container := model.IsContainerShape(p.Shape) || len(p.Parts) > 0
		st := style.ResolveStyleWithRole(theme, p.Shape, p.Role, p.Preset, p.Style)
		i := len(*out)
		r := PlanRectFor(p.ID, p.Label, x, y, z, w, d, h, p.Shape, st, container)
		r.Parent = parent
		*out = append(*out, r)
		if len(p.Parts) > 0 {
			childZ := z
			if model.IsContainerShape(p.Shape) {
				childZ += scene.GroupSubstrateHeight(p)
			}
			planCollectAt(p.Parts, x, y, childZ, theme, out, gridStep, i)
		}
	}
}

func PlanDims(shape string, g *model.Geom) (w, d, h float64) {
	return scene.PartDimensions(&model.CompositePart{Shape: shape, Geom: g})
}

func PlanRectFor(id, label string, x, y, z, w, d, h float64, shape string, st *model.Style, container bool) geometry.PlanRect {
	r := geometry.PlanRect{Id: id, Label: label, X: x, Y: y, Z: z, W: w, D: d, H: h, Container: container, Parent: -1}
	r.FontSize, r.Weight = style.PlanFontLabel, "400"
	if container {
		r.FontSize, r.Weight = style.PlanFontTitle, "600"
	}
	if st != nil && st.Text != nil {
		r.Family = st.Text.Family
		if st.Text.Weight != "" {
			r.Weight = st.Text.Weight
		}
		if st.Text.Size != nil {
			r.FontSize = *st.Text.Size
		}
	}
	r.Boundary = shape == "boundary"
	// Fill from the resolved top face (gradient → its start colour).
	fill := "#cfd8e3"
	if st != nil && st.Palette != nil {
		if st.Palette.Top != "" {
			fill = st.Palette.Top
		} else if st.Palette.TopGradient != nil && st.Palette.TopGradient.From != "" {
			fill = st.Palette.TopGradient.From
		}
	}
	r.Fill = fill
	r.Stroke = "#334155"
	if st != nil && st.Stroke != nil && st.Stroke.Color != "" {
		r.Stroke = st.Stroke.Color
	}
	if container && !r.Boundary {
		// translucent substrate so children read on top; lane label stays dark.
		r.Fill = planTint(fill)
		r.TextColor = "#475569"
	} else {
		// Leaf label: pick black/white by the footprint's luminance. The
		// theme's own text colour is tuned for the iso TOP face (often a dark
		// slab), so honouring it here would print invisible light-on-light.
		if style.PlanIsDark(r.Fill) {
			r.TextColor = "#f1f5f9"
		} else {
			r.TextColor = "#0f172a"
		}
	}
	return r
}

// planRoute builds an orthogonal route between two footprints along the
// dominant axis and returns its corner points in WORLD coords, source→target.
// Both the renderer and the layout evaluator read these same points, so the
// metrics measure exactly what is drawn.
func planRoute(fr, to geometry.PlanRect) [][2]float64 {
	fcx, fcy := fr.X+fr.W/2, fr.Y+fr.D/2
	tcx, tcy := to.X+to.W/2, to.Y+to.D/2
	if math.Abs(tcx-fcx) >= math.Abs(tcy-fcy) {
		// horizontal-dominant: exit left/right faces, elbow at mid-x.
		sx, ex := fr.X+fr.W, to.X
		if tcx < fcx {
			sx, ex = fr.X, to.X+to.W
		}
		midx := (sx + ex) / 2
		return [][2]float64{{sx, fcy}, {midx, fcy}, {midx, tcy}, {ex, tcy}}
	}
	// vertical-dominant: exit top/bottom faces, elbow at mid-y.
	sy, ey := fr.Y+fr.D, to.Y
	if tcy < fcy {
		sy, ey = fr.Y, to.Y+to.D
	}
	midy := (sy + ey) / 2
	return [][2]float64{{fcx, sy}, {fcx, midy}, {tcx, midy}, {tcx, ey}}
}

// PlanPathStr renders a world-space polyline to an SVG path in screen coords.
func PlanPathStr(pts [][2]float64, tx, ty func(float64) float64) string {
	var b strings.Builder
	for i, p := range pts {
		cmd := "L"
		if i == 0 {
			cmd = "M"
		}
		fmt.Fprintf(&b, "%s%.2f %.2f ", cmd, tx(p[0]), ty(p[1]))
	}
	return strings.TrimSpace(b.String())
}

// planTint lightens a hex colour toward white for substrate fills; non-hex
// inputs pass through (the renderer falls back to the raw value).
func planTint(hex string) string {
	r, g, b, ok := style.ParseHex6(hex)
	if !ok {
		return hex
	}
	mix := func(c int) int { return c + (255-c)*72/100 } // 72% toward white
	return fmt.Sprintf("#%02X%02X%02X", mix(r), mix(g), mix(b))
}
