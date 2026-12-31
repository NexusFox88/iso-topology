package render

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/style"
	"github.com/NexusFox88/iso-topology/internal/svgdoc"
	"github.com/NexusFox88/iso-topology/internal/typography"
	"github.com/NexusFox88/iso-topology/textmetrics"
)

// scaleDashForWidth keeps a dashed/dotted connector legible at thick strokes.
// SVG dash lengths are absolute, so an authored "6 4" smears into a near-solid
// band once the line is wider than its gaps. At or below a baseline width (2px —
// where authored hairline patterns already read fine) the pattern is returned
// byte-identical; above it, every length scales with the width so the on/off
// rhythm survives (e.g. "6 4" at width 14 → "42 28"). Non-numeric patterns are
// left untouched.
func scaleDashForWidth(dash string, width float64) string {
	factor := width / 2.0
	if factor <= 1 {
		return dash
	}
	parts := strings.Fields(dash)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		v, err := strconv.ParseFloat(p, 64)
		if err != nil {
			return dash
		}
		out = append(out, strconv.FormatFloat(v*factor, 'f', -1, 64))
	}
	if len(out) == 0 {
		return dash
	}
	return strings.Join(out, " ")
}

// InjectCompositeConnectors emits paths, arrows and labels from routing results,
// retaining the submitted geometry for diagnostics and Studio interaction.
// rc is the WS-E in-memory route collector (routecollect.go): when non-nil,
// every emitted connector's real pre-clip geometry is recorded so evaluators
// can consume structured routes instead of regexing data-route out of the
// SVG. Collection is pure observation — a non-nil collector never changes a
// single output byte (straight edges, by contract, still emit NO data-route).
// depthSort is the WS-A canvas.depthSort flag: routes are layered by endpoint
// depth instead of pinned under all bodies.
func InjectCompositeConnectors(svg string, conns []*model.Connector, infos []scene.PartInfo, sceneParts []*model.CompositePart, nSubstrates int, rc *RouteCollector, depthSort bool, protection *routing.ScreenLabelProtection, bodySources ...routing.ConnectorTextBodySource) (string, []geometry.ScreenRect) {
	return injectCompositeConnectors(svg, conns, infos, sceneParts, nSubstrates, rc, depthSort, protection, nil, bodySources...)
}
func injectCompositeConnectors(svg string, conns []*model.Connector, infos []scene.PartInfo, sceneParts []*model.CompositePart, nSubstrates int, rc *RouteCollector, depthSort bool, protection *routing.ScreenLabelProtection, canvas *model.Canvas, bodySources ...routing.ConnectorTextBodySource) (string, []geometry.ScreenRect) {
	paths := routing.NewIsoRouterForCanvas(conns, infos, sceneParts, canvas)
	// PolicyConnectors provides request-owned copies. Resolve implicit type
	// size before both routing and paint, preserving authored sizes.
	if canvas != nil && canvas.Routing == "negotiated" && model.RoutingDisplayWidth(canvas) > 0 && len(infos) > 0 {
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, part := range infos {
			b := geometry.RegionBounds(routing.PartBodyRegion(part, paths.Anchors.Tx, paths.Anchors.Ty))
			lo = math.Min(lo, b.X0)
			hi = math.Max(hi, b.X1)
		}
		size := math.Min(30, math.Max(13, math.Ceil(11*(hi-lo)/model.RoutingDisplayWidth(canvas))))
		for _, c := range conns {
			if c != nil && c.Label != "" && c.LabelFontSize == 0 {
				c.LabelFontSize = size
			}
		}
	}
	var bodySource routing.ConnectorTextBodySource
	if len(bodySources) > 0 && bodySources[0] != nil {
		var body routing.ConnectorTextBodies
		loaded, supported := false, false
		bodySource = func() (routing.ConnectorTextBodies, bool) {
			if !loaded {
				body, supported = bodySources[0]()
				loaded = true
			}
			return body, supported
		}
	}
	paths.PrepareNegotiated(conns, infos, canvas, bodySource)
	if rc != nil {
		rc.Negotiation = paths.Negotiation
	}
	ar := paths.Anchors
	effFrom, effTo := paths.From, paths.To
	tx, ty := ar.Tx, ar.Ty
	var reader *routing.ReadingRouter
	if model.UsesReadingGrid(canvas) {
		reader = routing.NewReadingRouter(infos, tx, ty)
		if model.UsesAutomaticPorts(canvas) {
			reader.ReserveCaptions(paths.CaptionRegions())
			reader.PlanPorts(conns)
			reader.PreferRoutes(conns, model.CanvasRoutePreferences(canvas))
		}
	}
	paintIndexes := map[string]int{}
	for i, p := range infos {
		if p.Id != "" {
			paintIndexes[p.Id] = i
		}
	}

	// v2.3 — connector geometry participates in the viewBox. The part
	// bbox alone is NOT enough: orthogonal stubs/staggers and bezier
	// control points can swing past the lowest part and get clipped at
	// the SVG edge. Track the extremes of every emitted waypoint and
	// grow the viewBox afterwards.
	cMinX, cMinY := math.Inf(1), math.Inf(1)
	cMaxX, cMaxY := math.Inf(-1), math.Inf(-1)
	trackPt := func(x, y float64) {
		cMinX = math.Min(cMinX, x)
		cMinY = math.Min(cMinY, y)
		cMaxX = math.Max(cMaxX, x)
		cMaxY = math.Max(cMaxY, y)
	}
	ink := svgdoc.MinSvgRect{MinX: math.Inf(1), MinY: math.Inf(1), MaxX: math.Inf(-1), MaxY: math.Inf(-1)}
	trackInk := func(b svgdoc.MinSvgRect) {
		ink.MinX, ink.MinY = math.Min(ink.MinX, b.MinX), math.Min(ink.MinY, b.MinY)
		ink.MaxX, ink.MaxY = math.Max(ink.MaxX, b.MaxX), math.Max(ink.MaxY, b.MaxY)
	}

	var sb strings.Builder
	var overlay strings.Builder
	// v5.2 — sb holds ONLY the route markup (no <g data-layer> wrapper);
	// connStart[ci] records where connector ci's markup begins so the
	// depthSort mode can re-bucket individual routes into depth layers.
	// The default mode wraps the whole builder in the single legacy
	// layer, producing byte-identical output to the pre-v5.2 renderer.
	connStart := make([]int, len(conns)+1)

	// Obstacles for pill placement + segment rects handed back to later
	// layers. Substrate slabs are not pill obstacles — a pill ON a slab
	// is fine; bodies are not.
	var bodyRects []geometry.ScreenRect
	var bodyRegions []geometry.ScreenRegion
	allRects := routing.PartScreenRects(infos)
	for i, p := range infos {
		if !p.IsSubstrate {
			bodyRects = append(bodyRects, allRects[i])
			bodyRegions = append(bodyRegions, routing.PartBodyRegion(p, tx, ty))
		}
	}
	if model.UsesAutomaticPorts(canvas) {
		// A group floor can carry labels, but its title is occupied ink.
		bodyRegions = append(bodyRegions, paths.CaptionRegions()...)
	}
	var segRects []geometry.ScreenRect
	var placedPills []geometry.ScreenRect
	var labelExclusions []geometry.ScreenRect
	var wires []bridgeWire
	var legacyLabels []func()
	var measuredLabels []routing.ConnectorTextRequest
	var measuredRecords []routing.ConnectorLabelRecord
	var labelObstacles []routing.ConnectorTextObstacle
	var labelStrokes []routing.ConnectorTextStroke
	var labelTargets []routing.ConnectorTextRectTarget
	collectLabelConflicts := rc != nil && !rc.PreClipOnly && rc.LabelConflicts
	measureLabels := false
	for _, c := range conns {
		measureLabels = measureLabels || c.LabelFontFamily != "" || strings.TrimSpace(c.Label) != ""
	}
	if measureLabels && collectLabelConflicts {
		for i, p := range infos {
			if !p.IsSubstrate {
				labelTargets = append(labelTargets, routing.ConnectorTextBodyTarget(p.Id, i, allRects[i]))
			}
		}
	}
	var drawnLines []drawnLine
	for ci, c := range conns {
		connStart[ci] = sb.Len()
		stroke, width, dash := "#7A8390", 1.4, ""
		if c.Stroke != nil {
			if c.Stroke.Color != "" {
				stroke = c.Stroke.Color
			}
			if c.Stroke.Width != nil && *c.Stroke.Width > 0 {
				width = *c.Stroke.Width
			}
			dash, _ = style.ConnectorDash(c.Stroke.Dash)
		}
		dashAttr := ""
		if dash != "" {
			dashAttr = fmt.Sprintf(` stroke-dasharray="%s"`, svgdoc.EscAttr(scaleDashForWidth(dash, width)))
		}

		var path routing.IsoPath
		var ok bool
		if reader != nil {
			path, ok = reader.Resolve(c)
			if ok {
				effFrom[ci], effTo[ci] = c.From, c.To
			}
		}
		if !ok {
			path, ok = paths.Resolve(ci, c, rc != nil, rc != nil && !rc.PreClipOnly)
		}
		if !ok {
			continue
		}
		pts, curved, pathTrace := path.Points, path.Curved, path.Trace
		routeWorld, routeScreen := path.RouteWorld, path.RouteScreen
		collWorld, collScreen := path.ObservedWorld, path.ObservedScreen
		world3D := path.World3D

		// Coincident-line de-dup: if an earlier connector with the SAME style key
		// traces the same polyline (every vertex within eps), reuse its exact
		// coordinates so the two render perfectly on top of each other instead of
		// a few px apart (which reads as one fat line). Path elements stay
		// separate, so data-connector / Studio hit-testing is unaffected.
		styleKey := stroke + "|" + fmt.Sprintf("%.2f", width) + "|" + dash
		coincidenceTolerance := 4.0
		if canvas != nil && canvas.Routing == "negotiated" {
			// Negotiation owns lane geometry; rendering must not merge near lanes.
			coincidenceTolerance = 1e-6
		}
		if curved {
			// A control triple must never be reused as a three-point polyline,
			// nor snapped off its curve to a merely nearby control triple.
			styleKey += "|quadratic"
			coincidenceTolerance = 1e-6
		}
		if routing.IsFixedPortRef(c.From) || routing.IsFixedPortRef(c.To) {
			// Never let a later legacy edge adopt this fixed path under its
			// looser coincidence tolerance (or the reverse).
			styleKey += "|fixed-port"
			coincidenceTolerance = 1e-6
		}
		if c.Stroke != nil && c.Stroke.Gradient != nil {
			styleKey += "|grad:" + c.Stroke.Gradient.From + ">" + c.Stroke.Gradient.To
		}
		matched := false
		for _, dl := range drawnLines {
			if dl.key == styleKey && coincidentFwd(pts, dl.pts, coincidenceTolerance) {
				pathTrace.Reuse(pts, dl.pts)
				pts = dl.pts
				matched = true
				break
			}
		}
		if !matched {
			drawnLines = append(drawnLines, drawnLine{styleKey, pts})
		}

		// Labels and occupied rectangles follow the actual visible curve;
		// its off-curve control point is only for Q emission and the tangent.
		visibleRoute := pts
		if curved {
			samples := (geometry.Quadratic{pts[0], pts[1], pts[2]}).Samples(.1)
			visibleRoute = make([][2]float64, len(samples))
			for i, sample := range samples {
				visibleRoute[i] = sample.P
			}
		}
		for _, p := range visibleRoute {
			trackPt(p[0], p[1])
		}

		// Emit path. Bezier routing emits a single quadratic curve
		// (M start Q ctrl end); everything else lays down a polyline.
		// Arrow + label still consume `pts[0]` and `pts[len-1]` so they
		// stay correct in both modes.
		var d strings.Builder
		if c.Routing == "bezier" && len(pts) == 3 {
			fmt.Fprintf(&d, "M %.2f,%.2f Q %.2f,%.2f %.2f,%.2f",
				pts[0][0], pts[0][1], pts[1][0], pts[1][1], pts[2][0], pts[2][1])
		} else {
			for i, p := range pts {
				if i == 0 {
					fmt.Fprintf(&d, "M %.2f,%.2f", p[0], p[1])
				} else {
					fmt.Fprintf(&d, " L %.2f,%.2f", p[0], p[1])
				}
			}
		}
		// data-route = "sx,sy,wx,wy sx,sy,wx,wy ..." — each rendered corner in
		// pre-clip SCREEN-user and WORLD coords, source→target. Studio reads it
		// to move one segment at a time (see wireDrag/editSegment).
		var routeAttr string
		if len(routeScreen) == len(routeWorld) && len(routeWorld) >= 2 {
			var rb strings.Builder
			for i := range routeWorld {
				if i > 0 {
					rb.WriteByte(' ')
				}
				fmt.Fprintf(&rb, "%.2f,%.2f,%.3f,%.3f",
					routeScreen[i][0], routeScreen[i][1], routeWorld[i][0], routeWorld[i][1])
			}
			routeAttr = fmt.Sprintf(` data-route="%s"`, rb.String())
		}
		// data-from / data-to = the connected part ids, so Studio can live-
		// follow a dragged node: the endpoint docked to that node tracks it
		// during the drag (intermediate consistency), not just on drop.
		fromID, _ := ar.Parse(c.From)
		toID, _ := ar.Parse(c.To)
		// WS-E — record this connector's real route (pure observation; the
		// SVG bytes below are untouched). Recording sits HERE, at the same
		// gate the <path> emission passes, so the collector's coverage is
		// exactly "connectors that actually got drawn": for orthogonal edges
		// that means the very corners serialized as data-route — the legacy
		// regex evaluator's coverage — while straight/bezier edges add the
		// geometry the regex path never saw.
		var collected *routing.ConnectorRoute
		submittedPoints := routing.SvgPoints(pts)
		trackInk(ConnectorStrokeBounds(submittedPoints, curved, geometry.SvgCoord(width)))
		if measureLabels {
			labelStrokes = append(labelStrokes, routing.ConnectorTextStrokes(ci, submittedPoints, curved, geometry.SvgCoord(width))...)
			labelObstacles = append(labelObstacles, routing.ConnectorTextStrokeObstacles(ci, submittedPoints, curved, geometry.SvgCoord(width))...)
		}
		if protection != nil {
			if protection.ModelPrecise {
				protection.ModelStrokes = append(protection.ModelStrokes, routing.ConnectorTextStrokes(ci, submittedPoints, curved, geometry.SvgCoord(width)+6)...)
			}
			if curved {
				b := ConnectorStrokeBounds(submittedPoints, true, geometry.SvgCoord(width))
				protection.Rects = append(protection.Rects, geometry.ScreenRect{X0: b.MinX, Y0: b.MinY, X1: b.MaxX, Y1: b.MaxY})
			} else {
				for j := 1; j < len(submittedPoints); j++ {
					b := ConnectorStrokeBounds(submittedPoints[j-1:j+1], false, geometry.SvgCoord(width))
					protection.Rects = append(protection.Rects, geometry.ScreenRect{X0: b.MinX, Y0: b.MinY, X1: b.MaxX, Y1: b.MaxY})
				}
			}
		}
		if rc != nil {
			switch c.Routing {
			case "orthogonal", "orthogonal2":
				// orthogonal2 must record its REAL routed corners: dropping it to
				// the straight default made the evaluator score the plan router's
				// (crossing-avoiding) fallback instead of the drawn route, so a
				// repair could "clear" a crossing that was still on screen.
				collected = rc.add(ci, fromID, toID, c.Routing, routeWorld, routeScreen)
			case "bezier":
				collected = rc.add(ci, fromID, toID, "bezier", collWorld, collScreen)
			default:
				collected = rc.add(ci, fromID, toID, "straight", collWorld, collScreen)
			}
			if collected != nil && !rc.PreClipOnly {
				kind := "polyline"
				if curved {
					kind = "quadratic"
				}
				resolvedSource, resolvedTarget := c.From, c.To
				if c.Routing == "orthogonal" || c.Routing == "orthogonal2" {
					resolvedSource, resolvedTarget = effFrom[ci], effTo[ci]
				}
				collected.World3D = world3D
				collected.Drawing = &routing.ConnectorDrawing{
					Kind: kind, Points: submittedPoints, SourceRef: c.From, TargetRef: c.To,
					ResolvedSource: resolvedSource, ResolvedTarget: resolvedTarget,
					ProjectionOrigin: [2]float64{tx, ty}, StrokeWidth: geometry.SvgCoord(width),
					PaintBeforePart: routing.ConnectorPaintLayer(effFrom[ci], effTo[ci], paintIndexes, nSubstrates, depthSort, infos),
				}
				collected.Drawing.Coverage = routing.ObserveConnectorCoverage(collected.Drawing, rc.Paint)
				collected.Drawing.Provenance = pathTrace.Finish(collected.Drawing)
				collected.Drawing.Attachments = routing.ResolveConnectorAttachments(ar, collected.Drawing)
				collected.Drawing.Editable = routing.ConnectorEditSpans(collected)
			}
		}
		// Connector gradient: a userSpaceOnUse linear gradient laid along the
		// route (source endpoint -> target endpoint). Stroke then references it,
		// so the line (and its dash segments + arrowhead) fade source->target.
		if c.Stroke != nil && c.Stroke.Gradient != nil && c.Stroke.Gradient.To != "" {
			// Gradient "to" alone is enough: the stroke color doubles as the
			// start, so the editor offers one "stroke color + optional gradient
			// to" model (matching node faces).
			gfrom := c.Stroke.Gradient.From
			if gfrom == "" {
				gfrom = stroke
			}
			gradID := fmt.Sprintf("conn-grad-%d", ci)
			fmt.Fprintf(&sb,
				`<linearGradient id="%s" gradientUnits="userSpaceOnUse" x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient>`,
				gradID, pts[0][0], pts[0][1], pts[len(pts)-1][0], pts[len(pts)-1][1],
				svgdoc.EscAttr(gfrom), svgdoc.EscAttr(c.Stroke.Gradient.To),
			)
			stroke = "url(#" + gradID + ")"
		}
		if model.UsesAutomaticPorts(canvas) && !curved && len(submittedPoints) >= 2 {
			wire := bridgeWire{ci, routing.ConnectorPaintLayer(effFrom[ci], effTo[ci], paintIndexes, nSubstrates, depthSort, infos), width, submittedPoints}
			if dashAttr == "" {
				wire.separate(&sb, wires, canvas.Background, c.LabelFontSize/13)
			}
			wires = append(wires, wire)
		}
		fmt.Fprintf(&sb,
			`<path data-connector="%d" data-from="%s" data-to="%s"%s d="%s" fill="none" stroke="%s" stroke-width="%.2f" stroke-linecap="round" stroke-linejoin="round"%s/>`,
			ci, svgdoc.EscAttr(fromID), svgdoc.EscAttr(toID), routeAttr, d.String(), svgdoc.EscAttr(stroke), width, dashAttr,
		)

		// Record inflated segment rects (route obstacles for later layers).
		for i := 1; i < len(visibleRoute); i++ {
			inf := width/2 + 3
			segRects = append(segRects, geometry.ScreenRect{
				X0: math.Min(visibleRoute[i-1][0], visibleRoute[i][0]) - inf, Y0: math.Min(visibleRoute[i-1][1], visibleRoute[i][1]) - inf,
				X1: math.Max(visibleRoute[i-1][0], visibleRoute[i][0]) + inf, Y1: math.Max(visibleRoute[i-1][1], visibleRoute[i][1]) + inf,
			})
		}

		// Arrow on last segment — painted in the top overlay so an
		// occluded entry face still shows its tip.
		if c.Arrow == "triangle" && len(pts) >= 2 {
			end := pts[len(pts)-1]
			prev := pts[len(pts)-2]
			markerWidth := width
			if reader != nil {
				markerWidth = max(width, 3.55*width-6)
				if model.UsesAutomaticPorts(canvas) {
					markerWidth = max(markerWidth, c.LabelFontSize*.54-6)
				}
			}
			triangle := geometry.ConnectorArrowTriangle(end, prev, markerWidth)
			tipX, tipY := triangle[0][0], triangle[0][1]
			b1x, b1y := triangle[1][0], triangle[1][1]
			b2x, b2y := triangle[2][0], triangle[2][1]
			arrowPoints := routing.SvgPoints(triangle)
			arrowBounds := geometry.ScreenRect{X0: math.Inf(1), Y0: math.Inf(1), X1: math.Inf(-1), Y1: math.Inf(-1)}
			for _, p := range arrowPoints {
				trackInk(svgdoc.MinSvgRect{MinX: p[0] - 1, MinY: p[1] - 1, MaxX: p[0] + 1, MaxY: p[1] + 1})
				arrowBounds.X0, arrowBounds.Y0 = math.Min(arrowBounds.X0, p[0]), math.Min(arrowBounds.Y0, p[1])
				arrowBounds.X1, arrowBounds.Y1 = math.Max(arrowBounds.X1, p[0]), math.Max(arrowBounds.Y1, p[1])
			}
			if model.UsesAutomaticPorts(canvas) {
				labelExclusions = append(labelExclusions, arrowBounds)
			}
			if measureLabels {
				labelObstacles = append(labelObstacles, routing.ConnectorTextObstacle{Owner: -1, Rect: arrowBounds})
				if collectLabelConflicts {
					labelTargets = append(labelTargets, routing.ConnectorTextRectTarget{Kind: "arrow", Index: ci, Rect: arrowBounds})
				}
			}
			if protection != nil {
				protection.Rects = append(protection.Rects, arrowBounds)
				protection.ModelRects = append(protection.ModelRects, arrowBounds)
			}
			if collected != nil && !rc.PreClipOnly {
				collected.Drawing.Arrow = arrowPoints
			}
			markup := fmt.Sprintf(
				`<polygon points="%.2f,%.2f %.2f,%.2f %.2f,%.2f" fill="%s"/>`,
				tipX, tipY, b1x, b1y, b2x, b2y, svgdoc.EscAttr(stroke),
			)
			if collected != nil && !rc.PreClipOnly {
				rc.ArrowFragments = append(rc.ArrowFragments, ConnectorArrowFragment{ci, overlay.Len(), markup})
			}
			overlay.WriteString(markup)
		}

		// v3.0 — label pill slides along the polyline to a body-free
		// segment (longest first); a midpoint that lands inside a part's
		// projection swallowed the pill entirely under the old rule.
		if strings.TrimSpace(c.Label) != "" && len(pts) >= 2 {
			block := routing.LayoutConnectorText(c, 13)
			if block.Font != nil {
				req := routing.ConnectorTextRequest{Index: ci, C: c, Block: block, Points: submittedPoints, Curved: curved}
				if collected != nil && !rc.PreClipOnly {
					req.Drawn = collected.Drawing
				}
				measuredLabels = append(measuredLabels, req)
				continue
			}
			// Connector labels still use an unbound browser font; a pill alone
			// cannot certify their glyph envelope for new caption placements.
			if protection != nil {
				protection.Uncertain = true
			}
			// Wait for all submitted routes before repairing detached labels.
			legacyLabels = append(legacyLabels, func() {
				bg := c.LabelBg
				if bg == "" {
					bg = "#FFFFFFEE"
				}
				ink := c.LabelColor
				if ink == "" {
					ink = "#1F2433"
				}
				lfs := c.LabelFontSize
				if lfs <= 0 {
					lfs = 13
				}
				textW := typography.TextWidthPx(c.Label, lfs, textmetrics.NarrowConnectorLabel) + 12

				type seg struct{ mx, my, length, fromMid float64 }
				total := 0.0
				for i := 1; i < len(visibleRoute); i++ {
					total += math.Hypot(visibleRoute[i][0]-visibleRoute[i-1][0], visibleRoute[i][1]-visibleRoute[i-1][1])
				}
				segs := make([]seg, 0, len(visibleRoute)-1)
				walked := 0.0
				for i := 1; i < len(visibleRoute); i++ {
					l := math.Hypot(visibleRoute[i][0]-visibleRoute[i-1][0], visibleRoute[i][1]-visibleRoute[i-1][1])
					segs = append(segs, seg{
						(visibleRoute[i-1][0] + visibleRoute[i][0]) / 2, (visibleRoute[i-1][1] + visibleRoute[i][1]) / 2,
						l, math.Abs(walked + l/2 - total/2),
					})
					walked += l
				}
				// v3.1 — candidates ordered by closeness to the route's VISUAL
				// midpoint (then by length); a dogleg's pill used to teleport
				// to whichever segment happened to be longest.
				sort.Slice(segs, func(a, b int) bool {
					if math.Abs(segs[a].fromMid-segs[b].fromMid) > 1 {
						return segs[a].fromMid < segs[b].fromMid
					}
					return segs[a].length > segs[b].length
				})
				mx, my := segs[0].mx, segs[0].my
				for _, sg := range segs {
					r := geometry.ScreenRect{X0: sg.mx - textW/2 - 2, Y0: sg.my - 12, X1: sg.mx + textW/2 + 2, Y1: sg.my + 12}
					if !geometry.Collides(r, bodyRects) && !geometry.Collides(r, placedPills) {
						mx, my = sg.mx, sg.my
						break
					}
				}
				mx, my = routing.KeepShortRouteVisible(visibleRoute, mx, my, textW, bodyRects, placedPills)
				var otherStrokes []routing.ConnectorTextStroke
				for _, stroke := range labelStrokes {
					if stroke.Owner != ci {
						otherStrokes = append(otherStrokes, stroke)
					}
				}
				if nx, ny, ok := routing.NearbyIsoLabel(visibleRoute, textW, mx, my, bodyRegions, placedPills, otherStrokes...); ok {
					mx, my = nx, ny
				}
				lines := []string{c.Label}
				h := 20.0
				if reader != nil {
					h = max(20, math.Ceil(lfs*1.25))
					taken := placedPills
					if model.UsesAutomaticPorts(canvas) {
						// Match the measured four-pixel caption clearance. The
						// font tracks viewBox scale in the automatic presentation.
						taken = labelExclusions[:len(labelExclusions):len(labelExclusions)]
						for _, pill := range placedPills {
							taken = append(taken, pill.Inflate(max(0, lfs/3-2)))
						}
					}
					if rx, ry, found := routing.FitReadingLabel(visibleRoute, textW, max(20, lfs*1.25), bodyRegions, taken, otherStrokes, model.UsesAutomaticPorts(canvas)); found {
						mx, my = rx, ry
					} else if model.UsesAutomaticPorts(canvas) {
						if split := typography.DivideCaption(c.Label); len(split) == 2 {
							w := max(typography.TextWidthPx(split[0], lfs, textmetrics.NarrowConnectorLabel), typography.TextWidthPx(split[1], lfs, textmetrics.NarrowConnectorLabel)) + 12
							if x, y, ok := routing.FitReadingLabel(visibleRoute, w, 2*h, bodyRegions, taken, otherStrokes, true); ok {
								lines, mx, my, textW, h = split, x, y, w, 2*h
							}
						}
					}
				}
				if collected != nil && !rc.PreClipOnly {
					collected.Drawing.Label = &routing.ConnectorLabel{Text: c.Label, Rect: [4]float64{geometry.SvgCoord(mx - textW/2), geometry.SvgCoord(my - h/2), geometry.SvgCoord(textW), h}, Anchor: [2]float64{geometry.SvgCoord(mx), geometry.SvgCoord(my)}}
				}
				placedPills = append(placedPills, geometry.ScreenRect{X0: mx - textW/2, Y0: my - h/2, X1: mx + textW/2, Y1: my + h/2})
				if measureLabels && collectLabelConflicts {
					x, y, w := geometry.SvgCoord(mx-textW/2), geometry.SvgCoord(my-h/2), geometry.SvgCoord(textW)
					labelTargets = append(labelTargets, routing.ConnectorTextRectTarget{Kind: "label", Index: ci, Rect: geometry.ScreenRect{X0: x, Y0: y, X1: x + w, Y1: y + h}})
				}
				trackPt(mx-textW/2, my-h/2)
				trackPt(mx+textW/2, my+h/2)
				fmt.Fprintf(&overlay,
					`<rect x="%.2f" y="%.2f" width="%.2f" height="%.0f" rx="4" ry="4" fill="%s"/>`,
					mx-textW/2, my-h/2, textW, h, svgdoc.EscAttr(bg),
				)
				family, weight := routing.ConnectorFont(c)
				if len(lines) > 1 {
					fmt.Fprintf(&overlay, `<g aria-label="%s">`, svgdoc.EscAttr(c.Label))
				}
				for row, line := range lines {
					y := my + (float64(row)-float64(len(lines)-1)/2)*h/float64(len(lines))
					fmt.Fprintf(&overlay,
						`<text x="%.2f" y="%.2f" dy=".35em" font-family="%s" font-size="%.1f" font-weight="%s" fill="%s" text-anchor="middle">%s</text>`,
						mx, y, svgdoc.EscAttr(family), lfs, svgdoc.EscAttr(weight), svgdoc.EscAttr(ink), svgdoc.EscapeXML(line),
					)
				}
				if len(lines) > 1 {
					overlay.WriteString("</g>")
				}
			})
		}
	}
	connStart[len(conns)] = sb.Len()
	for _, place := range legacyLabels {
		place()
	}
	// Append only after all arrows have been emitted: their recorded overlay
	// byte offsets stay valid, and a late route cannot run through an early pill.
	fonts := map[string]bool{}
	for _, f := range textmetrics.FontsInSVG(svg) {
		fonts[f.Hash()] = true
	}
	placements := routing.ResolveConnectorText(measuredLabels, bodyRects, placedPills, labelObstacles, labelStrokes)
	var refined []bool
	if bodySource != nil {
		refined = routing.RefineConnectorTextBodies(placements, measuredLabels, placedPills, labelObstacles, labelStrokes, bodySource)
	}
	routing.RefineConnectorTextJoint(placements, measuredLabels, bodyRects, placedPills, labelObstacles, labelStrokes, bodySource)
	modelRefined := routing.RefineModelConnectorText(placements, measuredLabels, placedPills, labelObstacles, labelStrokes, bodySource)
	paths.Negotiation.ObservePlacements(placements)
	if len(refined) == 0 {
		refined = make([]bool, len(placements))
	}
	for i, changed := range modelRefined {
		refined[i] = refined[i] || changed
	}
	for i, req := range measuredLabels {
		bg, ink := req.C.LabelBg, req.C.LabelColor
		if bg == "" {
			bg = "#FFFFFFEE"
		}
		if ink == "" {
			ink = "#1F2433"
		}
		bodyRefined := len(refined) > i && refined[i]
		label := emitConnectorText(&overlay, req, placements[i], bg, ink, fonts, bodyRefined)
		measuredRecords = append(measuredRecords, routing.ConnectorLabelRecord{ConnectorIndex: req.Index, Label: label})
		if req.Drawn != nil {
			req.Drawn.Label = &label
		}
		r := routing.ConnectorLabelRect(label)
		placedPills = append(placedPills, r)
		segRects = append(segRects, r)
		if protection != nil {
			protection.Rects = append(protection.Rects, r)
			protection.ModelRects = append(protection.ModelRects, r)
			protection.Uncertain = protection.Uncertain || label.Typography.Placement == "blocked"
		}
		trackPt(r.X0, r.Y0)
		trackPt(r.X1, r.Y1)
	}

	// Keep the established layout margin, expanding only when actual submitted
	// stroke/arrow ink exceeds it. Fixed padding alone clips wide connectors.
	if cMinX <= cMaxX {
		const pad = 16.0
		svg = svgdoc.GrowViewBoxAround(svg, svgdoc.MinSvgRect{
			MinX: math.Min(cMinX-pad, ink.MinX), MinY: math.Min(cMinY-pad, ink.MinY),
			MaxX: math.Max(cMaxX+pad, ink.MaxX), MaxY: math.Max(cMaxY+pad, ink.MaxY),
		})
	}

	// v3.0 — splice the route layer above the substrate block: after the
	// nSubstrates-th <g data-part=…> group (substrates are partitioned to
	// the front of the painter order by renderComposite). Routes still
	// Paint under every BODY part — iso silhouettes occlude crossing
	// lines — but group slabs no longer swallow them. With nSubstrates ==
	// 0 this degrades to the v1.6.5 behaviour (just after the <svg> tag).
	//
	// v5.2 — canvas.depthSort layers routes by endpoint depth instead:
	// each connector is spliced just BELOW its back-most endpoint part
	// (paint index min(from, to) in the depth-sorted order, clamped to
	// stay above the substrate block). Parts strictly behind both
	// endpoints can no longer swallow a route between two foreground
	// parts, while parts in front still occlude it — the 2.5D depth cue.
	spliceAfterParts := func(svg, layer string, nParts int) string {
		start := strings.Index(svg, "<svg")
		if start < 0 {
			return svg
		}
		tagEnd := strings.Index(svg[start:], ">")
		if tagEnd < 0 {
			return svg
		}
		insertAt := start + tagEnd + 1
		for k := 0; k < nParts; k++ {
			end, ok := PartGroupEnd(svg, insertAt)
			if !ok {
				break
			}
			insertAt = end
		}
		return svg[:insertAt] + layer + svg[insertAt:]
	}
	needsLayers := depthSort
	for ci := range conns {
		needsLayers = needsLayers || routing.ConnectorPaintLayer(effFrom[ci], effTo[ci], paintIndexes, nSubstrates, depthSort, infos) != nSubstrates
	}
	if !needsLayers {
		svg = spliceAfterParts(svg, `<g data-layer="connectors">`+sb.String()+`</g>`, nSubstrates)
	} else {
		layerOf := func(ci int) int {
			return routing.ConnectorPaintLayer(effFrom[ci], effTo[ci], paintIndexes, nSubstrates, depthSort, infos)
		}
		routes := sb.String()
		layers := map[int]string{nSubstrates: ""} // base layer always exists (Studio parity)
		for ci := range conns {
			m := routes[connStart[ci]:connStart[ci+1]]
			if m == "" {
				continue
			}
			layers[layerOf(ci)] += m
		}
		ks := make([]int, 0, len(layers))
		for k := range layers {
			ks = append(ks, k)
		}
		sort.Ints(ks)
		// Each splice recounts <g data-part=…> groups from the top, and a
		// route layer contains none, so earlier splices never skew later
		// insertion points.
		for _, k := range ks {
			svg = spliceAfterParts(svg, `<g data-layer="connectors">`+layers[k]+`</g>`, k)
		}
	}

	// Arrowheads and label pills go in a top overlay so a tip landing on
	// a part's projection (occluded entry face) stays visible.
	if overlay.Len() > 0 {
		if closeIdx := strings.LastIndex(svg, "</svg>"); closeIdx >= 0 {
			svg = svg[:closeIdx] + `<g data-layer="connector-overlay">` + FinishConnectorText(overlay.String(), measuredRecords) + `</g>` + svg[closeIdx:]
			if collectLabelConflicts {
				routing.ObserveConnectorTextConflicts(measuredRecords, labelTargets, labelStrokes)
			}
		}
	}
	return svg, segRects
}

// PartGroupEnd finds the index just past the closing </g> of the next
// <g data-part="..."> group at or after `from`. Part markup nests <g>
// elements freely, so the close is found by depth-counting, not by the
// first </g>.
func PartGroupEnd(svg string, from int) (int, bool) {
	g := strings.Index(svg[from:], `<g data-part="`)
	if g < 0 {
		return 0, false
	}
	i := from + g
	depth := 0
	for i < len(svg) {
		open := strings.Index(svg[i:], "<g")
		close := strings.Index(svg[i:], "</g>")
		if close < 0 {
			return 0, false
		}
		if open >= 0 && open < close {
			depth++
			i += open + 2
			continue
		}
		depth--
		i += close + len("</g>")
		if depth == 0 {
			return i, true
		}
	}
	return 0, false
}

type drawnLine struct {
	key string
	pts [][2]float64
}

// coincidentFwd reports whether two equal-length polylines are within eps at
// every vertex, in the same direction.
func coincidentFwd(a, b [][2]float64, eps float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if math.Abs(a[i][0]-b[i][0]) > eps || math.Abs(a[i][1]-b[i][1]) > eps {
			return false
		}
	}
	return true
}

// ConnectorStrokeBounds adapts shared ink geometry to viewport expansion.
func ConnectorStrokeBounds(points [][2]float64, curved bool, width float64) svgdoc.MinSvgRect {
	b := geometry.ConnectorStrokeBounds(points, curved, width)
	return svgdoc.MinSvgRect{MinX: b.X0, MinY: b.Y0, MaxX: b.X1, MaxY: b.Y1}
}
