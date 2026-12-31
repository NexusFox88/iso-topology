package render

import (
	"math"
	"sort"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/routing"
	scenepkg "github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/style"
	"github.com/NexusFox88/iso-topology/internal/svgdoc"
	"github.com/NexusFox88/iso-topology/internal/typography"
	"github.com/NexusFox88/iso-topology/iso25d"
)

func Render(n *model.Node, theme *model.Theme) string {
	return RenderWithCanvas(n, theme, nil, nil)
}

// RenderWithCanvas is Render plus document-level canvas + annotations:
// the canvas controls the iso-aware background (ground grid / dots /
// hatch); the annotations are screen-space callouts pinned to specific
// composite parts via leader lines. Both layers are optional — passing
// nil produces exactly what Render does.
func RenderWithCanvas(n *model.Node, theme *model.Theme, canvas *model.Canvas, anns []*model.Annotation) string {
	if n == nil {
		return ""
	}
	if needsStandaloneScene(n, canvas) {
		n = standaloneModelScene(n)
	}
	// v0.8 — flat top-down plan view is a separate renderer (planview.go);
	// it shares the layout solver and style cascade but never touches the
	// isometric path, so iso output is byte-for-byte unchanged.
	if canvas != nil && canvas.Projection == "top" {
		return RenderPlan(n, theme, canvas, anns)
	}
	if n.Shape == "composite" {
		return RenderComposite(n, theme, canvas, anns, nil)
	}
	shape, opts := style.Flatten(n, theme)
	// Same integral-dimension contract as the composite path (v3.0):
	// fractional root width/height grows scrollbars in 1:1 captures.
	return svgdoc.CeilOuterDims(iso25d.Convert2DTo25D(shape, opts))
}

// RenderWithRouteInfo is RenderWithCanvas plus WS-E's in-memory record of
// every rendered connector's pre-clip tracks and final submitted path/opaque body coverage (see
// ConnectorRoute in routecollect.go). The SVG string is byte-for-byte
// identical to RenderWithCanvas — collection is pure observation — so this
// is the structured replacement for regexing data-route out of the output.
// Non-composite nodes and the top-down plan projection carry no iso
// connector layer and return nil routes.
func RenderWithRouteInfo(n *model.Node, theme *model.Theme, canvas *model.Canvas, anns []*model.Annotation) (string, []routing.ConnectorRoute) {
	return RenderWithRouteObservation(n, theme, canvas, anns, false)
}

func RenderWithRouteObservation(n *model.Node, theme *model.Theme, canvas *model.Canvas, anns []*model.Annotation, preClipOnly bool) (string, []routing.ConnectorRoute) {
	if n == nil {
		return "", nil
	}
	if n.Shape == "composite" && (canvas == nil || canvas.Projection != "top") {
		rc := &RouteCollector{PreClipOnly: preClipOnly}
		svg := RenderComposite(n, theme, canvas, anns, rc)
		return svg, rc.Routes
	}
	return RenderWithCanvas(n, theme, canvas, anns), nil
}

// RenderComposite walks a composite node's parts, calls the lowering
// pass to expand groups and stacks, delegates the iso geometry to
// iso25d.RenderComposite, then layers in canvas / connectors / screen
// labels / annotations through the injectors in inject.go. rc, when
// non-nil, collects each connector's real route in memory (WS-E) and is
// forbidden from altering the output bytes.
func RenderComposite(n *model.Node, theme *model.Theme, canvas *model.Canvas, anns []*model.Annotation, rc *RouteCollector) string {
	return RenderCompositeWithVisibility(n, theme, canvas, anns, rc, false)
}

// RenderCompositeWithVisibility keeps the depth compositor under an explicit,
// per-render internal experiment. Public rendering preserves the accepted
// compositor until port semantics, mixed-shape locality and body order pass
// independent verification. Never use a process-global flag for this choice.
func RenderCompositeWithVisibility(n *model.Node, theme *model.Theme, canvas *model.Canvas, anns []*model.Annotation, rc *RouteCollector, spatialVisibility bool) string {
	// v2.2 — solve layout/place declarations into concrete Offsets
	// before lowering. Issues are render-time-silent; Validate surfaces
	// the same list to agents via layoutIssues.
	n = layout.ResolvedLayout(n, canvas)
	flat := scenepkg.LowerCompositeParts(n.Parts, 0, 0, 0, n.GridStep)
	if len(flat) == 0 {
		return ""
	}
	flat, nSubstrates := OrderCompositeParts(flat, canvas, n.GridStep)
	flat = scenepkg.ResolveGroupLabelOcclusion(flat, theme)
	depthSorted := canvas != nil && canvas.DepthSort

	infos := make([]scenepkg.PartInfo, len(flat))
	captionTree := &model.Document{Nodes: map[string]*model.Node{"scene": n}}
	glowPad := 0.0

	parts := make([]iso25d.CompositePart, 0, len(flat))
	mode := ""
	if canvas != nil {
		mode = canvas.IconMode
	}
	for i, p := range flat {
		// v1.6 — screen-orient labels are rendered separately below as
		// SVG-screen-space boxes. Strip Label from the iso flatten so the
		// shape doesn't double-print it on the top face. We must look at
		// the *merged* style (theme → per-shape → part) so theme-level
		// `text.orient: screen` propagates to every part.
		mergedForLabel := style.ResolveStyleWithRole(theme, p.Shape, p.Role, p.Preset, p.Style)
		if mergedForLabel != nil && mergedForLabel.Effects != nil && mergedForLabel.Effects.Backglow != nil {
			// Halo blur extends well past the silhouette; reserve room so
			// the glow gradient never terminates at the canvas edge.
			glowPad = 36
		}
		isoLabel := p.Label
		var screenLabel, labelBg, labelBorder, labelColor string
		var labelFamily, labelWeight string
		var labelSize float64 = 13
		labelText := &model.Text{}
		if mergedForLabel != nil && mergedForLabel.Text != nil {
			labelText = mergedForLabel.Text
		}
		separateIcon := p.Icon != "" && iso25d.ServiceIconOverlay(p.Shape, mode)
		if p.Appearance != nil || labelText.Orient == "screen" || separateIcon {
			screenLabel = p.Label
			// v3.1 — stack clones (id~1, id~2, …) repeat the base part's
			// label; one screen label per stack, on the base copy only.
			if strings.Contains(p.ID, "~") {
				screenLabel = ""
			}
			isoLabel = ""
			labelBg = labelText.BoxBg
			labelBorder = labelText.BoxBorder
			labelColor = labelText.Color
			if mode != "" && p.Appearance == nil {
				labelColor, labelBg = style.ServiceCaption(labelColor, labelBg, canvas.Background)
			}
			if labelColor == "" && p.Appearance != nil && p.Appearance.Assembly != nil {
				labelColor = "#24313D"
			}
			labelFamily = labelText.Family
			if (p.Appearance != nil || separateIcon) && labelFamily == "" {
				labelFamily = "Source Sans Pro"
			}
			labelWeight = labelText.Weight
			if labelText.Size != nil && *labelText.Size > 0 {
				labelSize = *labelText.Size
			}
		}
		sub := &model.Node{
			Shape: p.Shape, Appearance: p.Appearance,
			Geom:    p.Geom,
			Style:   p.Style,
			Preset:  p.Preset,
			Role:    p.Role,
			Label:   isoLabel,
			Icon:    p.Icon,
			Content: p.Content,
		}
		shape, opts := style.Flatten(sub, theme)
		if model.UsesReadingGrid(canvas) && (*model.CompositePartInferredCard(p) || model.UsesAutomaticPorts(canvas)) {
			if opts.Icon != "" {
				opts.IconScale = .34
				if model.UsesAutomaticPorts(canvas) {
					opts.IconScale = .27
					if strings.ContainsAny(opts.Label, "（\n") {
						opts.IconScale = .21
					}
				}
				if *model.ReadingMark(p) && len([]rune(opts.Label)) >= 4 {
					opts.IconScale = .25
				}
				// The middle of a tray belongs to its children and wires.
				// Put the group mark opposite the caption in the outer band.
				// A percentage of a large tray would dwarf the child icons.
				if model.UsesAutomaticPorts(canvas) && *model.CompositePartIsSubstrate(p) && opts.IconAnchor == "" && opts.IconOffX == 0 && opts.IconOffY == 0 {
					if short := math.Min(opts.Width, opts.Depth); short > 0 {
						opts.IconAnchor = "bottomRight"
						opts.IconScale = math.Min(.14, 40/short)
						opts.IconOffX, opts.IconOffY = -8/opts.Width, -8/opts.Depth
					}
				}
			}
			if model.UsesAutomaticPorts(canvas) && shape == "cylinder" && opts.Icon != "" {
				if caption, ok := style.BalanceDiskLabel(opts.Label, p.Geom.W, opts.FontSize); ok {
					opts.Label = caption
					opts.IconScale = .19
				}
			}
			if strings.Contains(opts.Label, "（") && !strings.Contains(opts.Label, "\n") {
				opts.Label = strings.Replace(opts.Label, "（", "\n（", 1)
			}
		}

		ox, oy, oz := 0.0, 0.0, 0.0
		if p.Position != nil && n.GridStep > 0 {
			ox = float64(p.Position.I) * n.GridStep
			oy = float64(p.Position.J) * n.GridStep
		}
		if p.Offset != nil {
			ox += p.Offset.WX
			oy += p.Offset.WY
			oz += p.Offset.WZ
		}

		// v2.10 — an injected group-label (the caption iso_text) is given the
		// PARENT group's id as its SVG data-part-id, so clicking/dragging the
		// caption selects the group in Studio. It is kept OUT of infos (id="")
		// below so the tiny label never overwrites the slab's anchor geometry
		// in the connector/model map.
		svgID := p.ID
		infoID := p.ID
		if (*model.CompositePartGroupLabel(p)) && (*model.CompositePartLabelFor(p)) != "" {
			svgID = (*model.CompositePartLabelFor(p))
			infoID = ""
		}
		cp := iso25d.CompositePart{ID: svgID, Shape: shape, Opts: opts, OffWX: ox, OffWY: oy, OffWZ: oz}
		parts = append(parts, cp)
		if len(n.Connectors) > 0 {
			rc.addPaint(svgID, shape, opts, ox, oy, oz, model.UsesAutomaticPorts(canvas) && *model.CompositePartInferredCard(p))
		}

		// partInfo dims MUST match what RenderComposite draws (p.Opts.*),
		// NOT the raw geom: an auto-sized group/boundary substrate has no
		// geom W/D, so geom would fall back to the 140 default while the
		// renderer uses the true derived footprint. That mismatch makes
		// partsScreenOrigin() compute a different projection origin (tx,ty)
		// than RenderComposite, shifting the ENTIRE connector/label layer
		// off the parts — the cause of edges detaching from their nodes.
		// Resolve shape defaults through the same dimensions as RenderComposite;
		// label-only sub-parts retain their non-solid geometry.
		w, d, h := iso25d.ShapeDimensions(shape, opts)
		var body *iso25d.ProjectedBody
		if (len(n.Connectors) > 0 || mode != "" && (shape == "person" || shape == "circle") || p.Appearance != nil && p.Appearance.Assembly != nil) && infoID != "" {
			resolvedBody := iso25d.ShapeBody(shape, opts)
			body = &resolvedBody
		}
		var captionRegion geometry.ScreenRegion
		if *model.CompositePartGroupLabel(p) {
			captionRegion = scenepkg.PartContentRegions(p, theme, "text")
		}
		infos[i] = scenepkg.PartInfo{
			Id: infoID, ParentID: scenepkg.ParentOf(captionTree, strings.Split(infoID, "~")[0]), Shape: strings.ToLower(strings.TrimSpace(shape)),
			W: w, D: d, H: h, OffWX: ox, OffWY: oy, OffWZ: oz,
			ScreenLabel: screenLabel, LabelBg: labelBg, LabelBorder: labelBorder,
			LabelColor: labelColor, LabelFamily: labelFamily, LabelWeight: labelWeight,
			LabelFontSize: labelSize, CaptionRegion: captionRegion,
			Sides:       sidesOf(p),
			IsSubstrate: (*model.CompositePartIsSubstrate(p)),
			Body:        body,
		}
	}

	svg, renderErr := iso25d.RenderCompositeWithIcons(parts, mode)
	if renderErr != nil {
		if rc != nil {
			rc.Errors = append(rc.Errors, model.Issue{Severity: model.SeverityError, Path: "nodes.scene", Message: renderErr.Error()})
		}
		return ""
	}
	// Paint order matters: each "insert after <svg>" call pushes the
	// previous insertion deeper into the body, so the LAST call ends up
	// first (= behind everything). Connectors must paint UNDER parts but
	// OVER the canvas backdrop, so the order here is:
	//
	//   1. connectors first (will end up just below parts)
	//   2. canvas-bg last  (will end up at the very top of doc order
	//                       = painted first = furthest back)
	var connRects []geometry.ScreenRect
	protection := routing.ScreenLabelProtection{ServiceDiagram: canvas != nil && canvas.IconMode != "", ModelPrecise: scenepkg.HasModelAppearance(n), ModelUncertain: len(anns) > 0 || len(n.Annotations) > 0, Uncertain: len(anns) > 0 || len(n.Annotations) > 0}
	for _, p := range infos {
		if p.ScreenLabel != "" && p.ParentID != "" && (protection.ServiceDiagram || p.LabelBg == "" && p.LabelBorder == "") {
			protection.ModelPrecise = true
		}
	}
	protection.SurfaceLabels = map[string]bool{}
	protection.Icons = map[string]string{}
	for _, p := range flat {
		if p.Appearance != nil && p.Appearance.Assembly != nil {
			protection.SurfaceLabels[p.ID] = p.Appearance.Assembly.Label == "surface"
			protection.Icons[p.ID] = p.Icon
		}
	}
	var labelProtection *routing.ScreenLabelProtection
	for _, p := range infos {
		if p.ScreenLabel != "" || protection.Icons[p.Id] != "" {
			labelProtection = &protection
			break
		}
	}
	if labelProtection != nil && (!protection.Uncertain || protection.ModelPrecise) {
		protection.Prepare = func(p *routing.ScreenLabelProtection) { routing.ProtectScreenLabelContent(parts, infos, p) }
	}
	if len(n.Connectors) > 0 {
		workRC := rc
		var spatial routing.ConnectorSpatialScene
		if depthSorted && spatialVisibility {
			spatial = routing.PrepareConnectorSpatial(parts)
			if spatial.Reason == "" && (rc == nil || rc.PreClipOnly) {
				workRC = &RouteCollector{}
				for _, p := range parts {
					workRC.AddPaint(p.ID, p.Shape, p.Opts, p.OffWX, p.OffWY, p.OffWZ)
				}
			}
		}
		bodySource := func() (routing.ConnectorTextBodies, bool) {
			if len(anns) > 0 || len(n.Annotations) > 0 {
				return routing.ConnectorTextBodies{}, false
			}
			return routing.ModelSceneTextBodyRegions(parts, infos)
		}
		conns := scenepkg.PolicyConnectors(n, canvas)
		svg, connRects = injectCompositeConnectors(svg, conns, infos, n.Parts, nSubstrates, workRC, depthSorted, labelProtection, canvas, bodySource)
		if depthSorted && spatialVisibility {
			svg = ApplyConnectorSpatial(svg, workRC, spatial, len(parts))
		}
		if rc != nil && workRC != rc {
			rc.Routes = workRC.Routes
			rc.Paint, rc.PartPaint = workRC.Paint, workRC.PartPaint
			if rc.PreClipOnly {
				for i := range rc.Routes {
					rc.Routes[i].Drawing = nil
					rc.Routes[i].World3D = nil
				}
			}
		}
	}
	var screenLabels *[]typography.ScreenLabel
	if rc != nil {
		screenLabels = rc.ScreenLabels
		if rc.labelOwners != nil && protection.ServiceDiagram {
			*rc.labelOwners = routing.CaptionScreenRects(infos, true)
		}
	}
	svg, labelRects := injectScreenLabelsProtected(svg, infos, connRects, screenLabels, protection)
	// v3.0 — node-level annotations join the document-level list so
	// `nodes.X.annotations` is honoured instead of silently dropped.
	allAnns := append(append([]*model.Annotation(nil), anns...), n.Annotations...)
	if len(allAnns) > 0 {
		svg = injectAnnotations(svg, allAnns, infos, append(labelRects, connRects...))
	}
	// v3.1 — breathing margin: explicit canvas.padding plus implicit glow
	// reserve, applied uniformly so backglow halos and sparse hero shots
	// don't kiss the frame.
	if canvas != nil && len(canvas.Scopes) > 0 {
		tx, ty := scenepkg.PartsScreenOrigin(infos)
		bodies := make(map[string]scopeBody, len(infos))
		for _, part := range infos {
			bodies[part.Id] = scopeBody{part.OffWX, part.OffWY, part.OffWZ + part.H, part.W, part.D}
		}
		svg = drawScopes(svg, canvas.Scopes, bodies, tx, ty, true)
	}
	pad := glowPad
	if canvas != nil && canvas.Padding > 0 {
		p := canvas.Padding
		if math.IsInf(p, 1) || p > model.MaxGeomDim {
			p = model.MaxGeomDim // clamp a hostile/absurd padding before it overflows the viewBox
		}
		pad = math.Max(pad, p)
	}
	if pad > 0 {
		svg = svgdoc.PadViewBox(svg, pad)
	}
	// Enforce minimum aspect ratio (default 16:10 for Mac displays).
	// canvas.AspectRatio == -1 disables; 0 uses the 16/10 default.
	ar := 16.0 / 10.0
	if canvas != nil && canvas.AspectRatio != 0 {
		ar = canvas.AspectRatio
	}
	svg = svgdoc.EnforceAspectRatio(svg, ar)
	// v3.0 — integer outer dimensions: fractional width/height attrs make
	// 1:1 raster captures grow scrollbars and clip the bottom row.
	svg = svgdoc.CeilOuterDims(svg)
	// Expand the background only after labels, padding and aspect-ratio growth.
	return injectCanvasBackground(svg, canvas)
}

// RenderDocument renders every node in a Document and returns a map of
// node-id → SVG string. The scene node (resolved via doc.Scene()) also
// picks up the document's Canvas and Annotations layers; all other
// nodes are rendered without them.
func RenderDocument(doc *model.Document) map[string]string {
	out := make(map[string]string, len(doc.Nodes))
	scene := doc.Scene()
	for id, n := range doc.Nodes {
		if n == scene {
			out[id] = RenderWithCanvas(n, doc.Theme, doc.Canvas, doc.Annotations)
			continue
		}
		out[id] = Render(n, doc.Theme)
	}
	return out
}

// RenderParts produces one standalone SVG per "atomic" element in the
// document — the second tier of the dsl2topo output.
//
// For composite scenes (the canonical case — both .d2 auto-layout and
// most YAML examples produce a single "scene" composite), each
// CompositePart is lifted into its own Node and rendered in isolation
// so callers can embed an individual icon independently. v2 — recurses
// into `group` parts so nested elements get their own per-part output
// too (otherwise grouping would hide individual nodes from the gallery).
//
// For non-composite documents, the top-level Nodes ARE the atomic
// elements and this delegates to RenderDocument.
func RenderParts(doc *model.Document) map[string]string {
	out := make(map[string]string)
	for id, n := range doc.Nodes {
		if n.Shape != "composite" {
			out[id] = Render(n, doc.Theme)
			continue
		}
		scenepkg.WalkAtomicParts(n.Parts, func(p *model.CompositePart) {
			sub := &model.Node{
				Shape: p.Shape, Appearance: p.Appearance,
				Geom:    p.Geom,
				Style:   p.Style,
				Preset:  p.Preset,
				Role:    p.Role,
				Label:   p.Label,
				Icon:    p.Icon,
				Content: p.Content,
			}
			out[p.ID] = Render(sub, doc.Theme)
		})
		_ = id
	}
	return out
}

// sidesOf extracts geom.sides for the prism family (0 = unset).
func sidesOf(p *model.CompositePart) int {
	if p.Geom != nil {
		return p.Geom.Sides
	}
	return 0
}

// depthSortParts (v5.2, canvas.depthSort) reorders the lowered parts
// back-to-front by projected depth so the painter order is derived from
// world geometry, not from the author's writing order. The two painter
// partitions renderComposite already established are preserved — the
// substrate/platform block [0:nSubstrates) and the body block
// [nSubstrates:) each sort independently, so slabs always stay under
// bodies. sort.SliceStable keeps equal-depth parts in author order, so
// the output stays deterministic (contract: same input, same bytes).
func depthSortParts(flat []*model.CompositePart, nSubstrates int, gridStep float64) {
	sortSeg := func(seg []*model.CompositePart) {
		sort.SliceStable(seg, func(i, j int) bool {
			return partDepthKey(seg[i], gridStep) < partDepthKey(seg[j], gridStep)
		})
	}
	if nSubstrates > len(flat) {
		nSubstrates = len(flat)
	}
	sortSeg(flat[:nSubstrates])
	sortSeg(flat[nSubstrates:])
}

// partDepthKey is the painter depth of one lowered part: the corner sum
// x+y+z of its world back-bottom-left origin. Under this iso camera the
// view axis is (1, 1, 1) — for two axis-aligned boxes with disjoint
// footprints, the one with the LARGER origin corner sum is the one that
// can occlude, so ascending corner sum is a valid back-to-front order
// (and it naturally interleaves parts from different groups). Injected
// group captions pin to +Inf so they keep painting above the children
// they caption, exactly as the lowering pass intended.
func partDepthKey(p *model.CompositePart, gridStep float64) float64 {
	if *model.CompositePartGroupLabel(p) {
		return math.Inf(1)
	}
	x, y, z := 0.0, 0.0, 0.0
	if p.Position != nil && gridStep > 0 {
		x = float64(p.Position.I) * gridStep
		y = float64(p.Position.J) * gridStep
	}
	if p.Offset != nil {
		x += p.Offset.WX
		y += p.Offset.WY
		z += p.Offset.WZ
	}
	return x + y + z
}
