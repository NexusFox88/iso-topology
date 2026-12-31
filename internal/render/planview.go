package render

import (
	"fmt"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/quality"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/style"
	"github.com/NexusFox88/iso-topology/internal/svgdoc"
	"github.com/NexusFox88/iso-topology/iso25d"
)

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
	return renderResolvedPlan(p, canvas, hl, labels, titles, nil)
}

func renderResolvedPlan(p *resolvedPlanScene, canvas *model.Canvas, hl *quality.PlanReport, labels *[]routing.ConnectorLabelRecord, titles *[]routing.PlanLabel, errors *[]model.Issue) string {
	return drawPlan(p, canvas, hl, labels, titles, errors, false)
}

// ReviewPlan identifies the actual routed strokes on non-service drawings
// too. Ordinary SVG exports retain their existing attributes and ordering.
func ReviewPlan(doc *model.Document) string {
	if doc == nil || doc.Scene() == nil {
		return ""
	}
	p := ResolvePlanScene(doc.Scene(), doc.Theme, doc.Canvas, true, true)
	var issues []model.Issue
	svg := drawPlan(p, doc.Canvas, nil, nil, nil, &issues, true)
	if len(issues) > 0 {
		return ""
	}
	return svg
}

func drawPlan(p *resolvedPlanScene, canvas *model.Canvas, hl *quality.PlanReport, labels *[]routing.ConnectorLabelRecord, titles *[]routing.PlanLabel, errors *[]model.Issue, review bool) string {
	rects, edges := p.Rects, p.Edges
	if len(rects) == 0 {
		return ""
	}

	ox, oy, W, H := p.ox, p.oy, p.width, p.height
	tx := func(x float64) float64 { return x + ox }
	ty := func(y float64) float64 { return y + oy }
	content := p.LayoutContent()
	p.Routing.ObservePlacements(content.Placements)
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
	service := canvas != nil && canvas.IconMode != ""
	if !service {
		fmt.Fprintf(&sb, `<rect x="0" y="0" width="%.2f" height="%.2f" fill="%s" stroke="none"/>`, W, H, svgdoc.PlanEsc(bg))
	}
	fmt.Fprintf(&sb, `<defs><marker id="planarrow" viewBox="0 0 10 10" refX="8.5" refY="5" markerWidth="9" markerHeight="9" orient="auto-start-reverse"><path d="M0,0 L10,5 L0,10 z" fill="%s"/></marker></defs>`, edgeInk)

	models := map[string]*model.Appearance{}
	if p.node != nil {
		if p.node.Appearance != nil {
			models[p.node.Label] = p.node.Appearance
		}
		scene.WalkAtomicParts(p.node.Parts, func(part *model.CompositePart) {
			if part.Appearance != nil {
				models[part.ID] = part.Appearance
			}
		})
	}
	texts := content.Texts
	fonts := map[string]bool{}
	failed := false
	drawRect := func(i int, r geometry.PlanRect) {
		if failed {
			return
		}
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
		if appearance := models[r.Id]; appearance != nil {
			full, err := iso25d.RenderModelPlan(iso25d.ConvertOpts{Model: model.AppearanceMeshAt(appearance, r.W, r.D, r.H), Width: r.W, Depth: r.D, Height: r.H, Margin: 24})
			if err != nil {
				failed = true
				if errors != nil {
					*errors = append(*errors, model.Issue{Severity: model.SeverityError, Path: "nodes.scene", Message: fmt.Sprintf("node %q appearance: %v", r.Id, err)})
				}
				return
			}
			fmt.Fprintf(&sb, `<g transform="translate(%.4f %.4f)">%s</g>`, px-24, py-24, full)
		} else {
			fmt.Fprintf(&sb,
				`<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="%.1f" ry="%.1f" fill="%s" stroke="%s" stroke-width="%.1f"%s/>`,
				px, py, r.W, r.D, style.PlanRadius, style.PlanRadius, svgdoc.PlanEsc(fill), svgdoc.PlanEsc(r.Stroke), style.PlanLineW(r), dash)
		}
		size, reserve := style.PlanIcon(r)
		if size > 0 {
			cy := py + r.D/2
			if r.Label != "" {
				cy = py + 6 + size/2
			}
			href := svgdoc.EscAttr(style.ResolveIcon(r.ServiceIcon))
			fmt.Fprintf(&sb, `<image data-service-icon="plan" x="%.2f" y="%.2f" width="%.2f" height="%.2f" href="%s" preserveAspectRatio="xMidYMid meet"/>`, px+(r.W-size)/2, cy-size/2, size, size, href)
		}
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
		if p.reading {
			if r.Container {
				fmt.Fprintf(&sb, `<text x="%.2f" y="%.2f" font-size="18" font-weight="600" fill="%s">%s</text>`, tx(routing.ReadingTitleX(r, edges)), py+25, svgdoc.PlanEsc(r.TextColor), svgdoc.PlanEsc(r.Label))
			} else {
				fmt.Fprintf(&sb, `<text x="%.2f" y="%.2f" font-size="%.2f" font-weight="600" text-anchor="middle" dominant-baseline="central" fill="%s">%s</text>`, readingCoordinate(px+r.W/2), readingCoordinate(py+(r.D+reserve)/2), texts[i].Record.FontSize, svgdoc.PlanEsc(r.TextColor), svgdoc.PlanEsc(r.Label))
			}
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
				px+r.W/2, py+(r.D+reserve)/2, style.PlanFontLabel, svgdoc.PlanEsc(r.TextColor), svgdoc.PlanEsc(r.Label))
		}
	}

	// Paint order: substrates → connectors → leaf boxes → connector labels, so
	// Routes tuck BEHIND the node boxes (no lines crossing labels) while the
	// pills stay on top. Containers come first in `rects` (planCollect order).
	background := make([]bool, len(rects))
	for i, r := range rects {
		background[i] = r.Container
		for _, e := range edges {
			// Flat boards underneath both connected parts are substrates even
			// when authored as ordinary rectangles rather than group nodes.
			if r.Id != e.From.Id && r.Id != e.To.Id && geometry.EnclosesBoth(r, e.From, e.To) &&
				r.Z+r.H <= e.From.Z && r.Z+r.H <= e.To.Z {
				background[i] = true
			}
		}
		if background[i] {
			drawRect(i, r)
		}
	}

	for _, e := range edges {
		stroke, casing, sw, dash := style.PlanEdgeStyle(e.C)
		dashAttr := ""
		if dash != "" {
			dashAttr = fmt.Sprintf(` stroke-dasharray="%s"`, svgdoc.EscAttr(dash))
		}
		path := PlanPathStr(e.Pts, tx, ty)
		head := ` marker-end="url(#planarrow)"`
		if canvas != nil && canvas.IconMode != "" {
			if e.C.Arrow == "triangle" {
				fmt.Fprintf(&sb, `<defs><marker id="service-arrow-%d" viewBox="0 0 10 10" refX="9.5" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M0,0 L10,5 L0,10 z" fill="%s"/></marker></defs>`, e.Ci, svgdoc.PlanEsc(stroke))
				head = fmt.Sprintf(` marker-end="url(#service-arrow-%d)"`, e.Ci)
			} else {
				head = ""
			}
			head += fmt.Sprintf(` data-connector="%d" data-from="%s" data-to="%s"`, e.Ci, svgdoc.EscAttr(e.From.Id), svgdoc.EscAttr(e.To.Id))
		}
		if e.C.Arrow == "none" && (canvas == nil || canvas.IconMode == "") {
			head = ""
		}
		if review && !service {
			head += fmt.Sprintf(` data-connector="%d" data-from="%s" data-to="%s"`, e.Ci, svgdoc.EscAttr(e.From.Id), svgdoc.EscAttr(e.To.Id))
		}
		if dash == "" {
			fmt.Fprintf(&sb, `<path d="%s" fill="none" stroke="%s" stroke-width="%.2f" stroke-linecap="round" stroke-linejoin="round"/>`, path, svgdoc.PlanEsc(casing), sw+3)
		}
		fmt.Fprintf(&sb, `<path d="%s" fill="none" stroke="%s" stroke-width="%.2f" stroke-linecap="round" stroke-linejoin="round"%s%s/>`, path, svgdoc.PlanEsc(stroke), sw, dashAttr, head)
	}
	for i, r := range rects {
		if !background[i] {
			drawRect(i, r)
		}
	}
	if failed {
		return ""
	}
	for _, pill := range content.Pills {
		// Expose the owning edge just as measured captions do. Readers and
		// visibility checks can then distinguish its own backing from an obstruction.
		if p.reading {
			fmt.Fprintf(&sb, `<g data-connector-label="%d">`, pill.Index)
		}
		emitPlanLegacyPill(&sb, pill)
		if p.reading {
			sb.WriteString("</g>")
		}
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
	if canvas != nil && len(canvas.Scopes) > 0 {
		bodies := make(map[string]scopeBody, len(rects))
		for _, r := range rects {
			bodies[r.Id] = scopeBody{r.X, r.Y, 0, r.W, r.D}
		}
		svg = drawScopes(svg, canvas.Scopes, bodies, ox, oy, false)
	}
	ar := 16.0 / 10.0
	if canvas != nil && canvas.AspectRatio != 0 {
		ar = canvas.AspectRatio
	}
	svg = svgdoc.CeilOuterDims(svgdoc.EnforceAspectRatio(svg, ar))
	if service {
		// Paint the final viewport, including margins added for labels,
		// overlays or aspect ratio. The isometric grid stays in the iso view.
		svg = injectCanvasBackground(svg, &model.Canvas{Background: bg})
	}
	return svg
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
