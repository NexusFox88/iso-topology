package routing

import (
	"math"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
	"github.com/MarkovWangRR/iso-topology/internal/style"
	"github.com/MarkovWangRR/iso-topology/internal/typography"
	"github.com/MarkovWangRR/iso-topology/textmetrics"
)

type PlanPill struct {
	X, Y, W        float64
	Bg, Ink, Label string
	C              *model.Connector
	Index          int
}

type PlanContentLayout struct {
	Texts       []PlanTextLayout
	Pills       []PlanPill
	Requests    []ConnectorTextRequest
	Placements  []ConnectorTextPlacement
	Targets     []ConnectorTextRectTarget
	Strokes     []ConnectorTextStroke
	Bounds      []geometry.ScreenRect
	HasTitleInk bool
}

func PlanFrame(rects []geometry.PlanRect, edges []scene.PlanEdge, canvas *model.Canvas) (float64, float64, float64, float64) {
	// World bbox over every footprint.
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, r := range rects {
		minX, minY = math.Min(minX, r.X), math.Min(minY, r.Y)
		maxX, maxY = math.Max(maxX, r.X+r.W), math.Max(maxY, r.Y+r.D)
	}
	for _, e := range edges {
		if len(e.C.Waypoints3D) > 0 || IsFixedPortRef(e.C.From) || IsFixedPortRef(e.C.To) {
			points := e.Pts
			if e.Refined {
				points = e.FramePts
			}
			for _, p := range points {
				minX, minY = math.Min(minX, p[0]), math.Min(minY, p[1])
				maxX, maxY = math.Max(maxX, p[0]), math.Max(maxY, p[1])
			}
		}
	}
	pad := style.PlanPad
	if canvas != nil && canvas.Padding > 0 {
		pad = canvas.Padding
	}
	tx := -minX + pad
	ty := -minY + pad
	W := (maxX - minX) + 2*pad
	H := (maxY - minY) + 2*pad

	return tx, ty, W, H
}

func PlanEdgeStyle(c *model.Connector) (string, string, float64, string) {
	stroke := "#27364b"
	casing := "#eef2f8"
	if c.Stroke != nil && c.Stroke.Color != "" {
		stroke = c.Stroke.Color
		// keep the halo opposite the ink so a custom colour still pops.
		if style.PlanIsDark(stroke) {
			casing = "#f1f5f9"
		} else {
			casing = "#1e293b"
		}
	}
	sw := 2.4 // bolder than iso hairlines so the flow reads at a glance
	if c.Stroke != nil && c.Stroke.Width != nil && *c.Stroke.Width > 0 {
		sw = *c.Stroke.Width
	}
	dash := ""
	if c.Stroke != nil && c.Stroke.Dash == "dashed" {
		dash = ` stroke-dasharray="6 5"`
	} else if c.Stroke != nil && c.Stroke.Dash == "dotted" {
		dash = ` stroke-dasharray="2 4"`
	}
	return stroke, casing, sw, dash
}

// planPillLayout is shared geometry for route clearance and SVG emission.
// The routing pass computes it without constructing markup.
type planPillLayout struct {
	X, Y, W, H, Size float64
	Family, Weight   string
	obstacle, ink    geometry.ScreenRect
	Custom           bool
}

func MeasurePlanPill(p PlanPill) planPillLayout {
	if p.C.LabelFontFamily != "" || p.C.LabelFontWeight != "" || p.C.LabelFontSize > 0 {
		size := p.C.LabelFontSize
		if size <= 0 {
			size = 10
		}
		family, weight := ConnectorFont(p.C)
		w := typography.TextWidthPx(p.Label, size, textmetrics.NarrowConnectorLabel) + 12
		h := math.Max(16, size+8)
		x, y := p.X+p.W/2, p.Y+8
		r := geometry.ScreenRect{X0: geometry.SvgCoord(x - w/2), Y0: geometry.SvgCoord(y - h/2), X1: geometry.SvgCoord(x-w/2) + geometry.SvgCoord(w), Y1: geometry.SvgCoord(y-h/2) + geometry.SvgCoord(h)}.Inflate(.5)
		return planPillLayout{X: x, Y: y, W: w, H: h, Size: size, Family: family, Weight: weight, obstacle: r, ink: r, Custom: true}
	}
	obstacle := geometry.ScreenRect{X0: p.X, Y0: p.Y, X1: p.X + p.W, Y1: p.Y + 16}.Inflate(.51)
	x, y, w := geometry.SvgCoord(p.X), geometry.SvgCoord(p.Y), geometry.SvgCoord(p.W)
	box := geometry.ScreenRect{X0: x, Y0: y, X1: x + w, Y1: y + 16}.Inflate(.5)
	return planPillLayout{X: p.X, Y: p.Y, W: p.W, H: 16, Size: 10, obstacle: obstacle, ink: box}
}

func planPillBounds(p PlanPill) (geometry.ScreenRect, geometry.ScreenRect, bool) {
	g := MeasurePlanPill(p)
	return g.obstacle, g.ink, g.Custom
}

func ResolvePlanContent(rects []geometry.PlanRect, edges []scene.PlanEdge, ox, oy float64, collectConflicts bool) PlanContentLayout {
	tx := func(x float64) float64 { return x + ox }
	ty := func(y float64) float64 { return y + oy }
	texts := LayoutPlanLabels(rects, ox, oy)
	// Connectors: orthogonal face-to-face routes between footprints. Collect the
	// Label placements to emit after the leaf boxes.

	var pills []PlanPill
	var measuredLabels []ConnectorTextRequest
	var labelObstacles []ConnectorTextObstacle
	var labelStrokes []ConnectorTextStroke
	var bodyRects []geometry.ScreenRect
	var labelTargets []ConnectorTextRectTarget
	var titleObstacles []PlanTitleObstacle
	var measuredBounds []geometry.ScreenRect
	var titleBounds *geometry.ScreenRect
	for i, r := range rects {
		if !r.Container {
			box := geometry.ScreenRect{X0: tx(r.X), Y0: ty(r.Y), X1: tx(r.X + r.W), Y1: ty(r.Y + r.D)}.Inflate(style.PlanLineW(r) / 2)
			bodyRects = append(bodyRects, box)
			if collectConflicts {
				labelTargets = append(labelTargets, ConnectorTextBodyTarget(r.Id, i, box))
			}
		}
		for _, box := range texts[i].InkRects() {
			bodyRects = append(bodyRects, box)
			if titleBounds == nil {
				copy := box
				titleBounds = &copy
			} else {
				titleBounds.X0, titleBounds.Y0 = math.Min(titleBounds.X0, box.X0), math.Min(titleBounds.Y0, box.Y0)
				titleBounds.X1, titleBounds.Y1 = math.Max(titleBounds.X1, box.X1), math.Max(titleBounds.Y1, box.Y1)
			}
			if collectConflicts {
				labelTargets = append(labelTargets, ConnectorTextBodyTarget(r.Id, i, box))
			}
		}
	}
	if titleBounds != nil {
		measuredBounds = append(measuredBounds, *titleBounds)
	}
	measureLabels := false
	for _, edge := range edges {
		measureLabels = measureLabels || edge.C.LabelFontFamily != "" && edge.C.Label != ""
	}

	for _, e := range edges {
		c := e.C
		var points [][2]float64
		if measureLabels || titleBounds != nil || e.Refined {
			points = PlanRouteScreenPoints(e, ox, oy)
			obstacleWidth := PlanRouteWidth(c)
			strokes := ConnectorTextStrokes(e.Ci, points, false, obstacleWidth)
			if e.Refined {
				// Grow the final export around detours without changing the
				// coordinate origin used to certify the content arrangement.
				for _, s := range strokes {
					measuredBounds = append(measuredBounds, planStrokeBox(s))
				}
			}
			labelStrokes = append(labelStrokes, strokes...)
			for _, s := range ConnectorTextConflictStrokes(strokes) {
				copy := s
				titleObstacles = append(titleObstacles, PlanTitleObstacle{Kind: "route", Index: e.Ci, Stroke: &copy})
			}
			labelObstacles = append(labelObstacles, ConnectorTextStrokeObstacles(e.Ci, points, false, obstacleWidth)...)
			if box, ok := planRouteArrow(e, points); ok {
				// markerUnits defaults to strokeWidth. The viewBox/9x9 marker
				// transformation stays within this orientation-independent envelope.
				if e.Refined {
					measuredBounds = append(measuredBounds, box)
				}
				labelObstacles = append(labelObstacles, ConnectorTextObstacle{-1, box})
				titleObstacles = append(titleObstacles, PlanTitleObstacle{Kind: "arrow", Index: e.Ci, Box: box})
				if collectConflicts {
					labelTargets = append(labelTargets, ConnectorTextRectTarget{Kind: "arrow", Index: e.Ci, Rect: box})
				}
			}
		}
		mxw, myw := geometry.PlanMid(e.Pts)
		mx, my := tx(mxw), ty(myw)

		if c.Label != "" {
			block := LayoutConnectorText(c, 10)
			if block.Font != nil {
				measuredLabels = append(measuredLabels, ConnectorTextRequest{Index: e.Ci, C: c, Block: block, Points: points})
				continue
			}
			lblBg, lblInk := "#ffffff", "#334155"
			if c.LabelBg != "" {
				lblBg = c.LabelBg
			}
			if c.LabelColor != "" {
				lblInk = c.LabelColor
			}
			wpx := 7.0*float64(len([]rune(c.Label))) + 10
			pills = append(pills, PlanPill{X: mx - wpx/2, Y: my - 8, W: wpx, Bg: lblBg, Ink: lblInk, Label: c.Label, C: c, Index: e.Ci})
		}
	}

	for _, p := range pills {
		obstacle, box, expanded := planPillBounds(p)
		bodyRects = append(bodyRects, obstacle)
		titleObstacles = append(titleObstacles, PlanTitleObstacle{Kind: "label", Index: p.Index, Box: box})
		if collectConflicts {
			labelTargets = append(labelTargets, ConnectorTextRectTarget{Kind: "label", Index: p.Index, Rect: box})
		}
		if expanded {
			measuredBounds = append(measuredBounds, box)
		}
	}
	placements := ResolveConnectorText(measuredLabels, bodyRects, nil, labelObstacles, labelStrokes)
	RefineConnectorTextJoint(placements, measuredLabels, bodyRects, nil, labelObstacles, labelStrokes, func() (ConnectorTextBodies, bool) {
		// Bound title ink is already in bodyRects, including overhangs and
		// container titles. Ambient-font titles still have unknown extents.
		for i, r := range rects {
			if r.Label != "" && texts[i].Font == nil {
				return ConnectorTextBodies{}, false
			}
		}
		return ConnectorTextBodies{}, len(pills) == 0
	})
	for i, p := range placements {
		titleObstacles = append(titleObstacles, PlanTitleObstacle{Kind: "label", Index: measuredLabels[i].Index, Box: p.Box})
	}
	if RefinePlanTitles(rects, texts, titleObstacles, ox, oy, len(pills) > 0, collectConflicts) {
		// Retain the old viewport envelope for stability, and include final
		// Ink so small author padding cannot lose the title's export margin.
		for _, p := range texts {
			for _, b := range p.InkRects() {
				measuredBounds[0].X0 = math.Min(measuredBounds[0].X0, b.X0)
				measuredBounds[0].Y0 = math.Min(measuredBounds[0].Y0, b.Y0)
				measuredBounds[0].X1 = math.Max(measuredBounds[0].X1, b.X1)
				measuredBounds[0].Y1 = math.Max(measuredBounds[0].Y1, b.Y1)
			}
		}
		// Rebuild content obstacles after accepted moves. Pill anchors remain
		// fixed; only their clearance status can improve when a title departs.
		bodyRects = nil
		var finalTargets []ConnectorTextRectTarget
		for i, r := range rects {
			if !r.Container {
				box := geometry.ScreenRect{X0: tx(r.X), Y0: ty(r.Y), X1: tx(r.X + r.W), Y1: ty(r.Y + r.D)}.Inflate(style.PlanLineW(r) / 2)
				bodyRects = append(bodyRects, box)
				if collectConflicts {
					finalTargets = append(finalTargets, ConnectorTextBodyTarget(r.Id, i, box))
				}
			}
			for _, box := range texts[i].InkRects() {
				bodyRects = append(bodyRects, box)
				if collectConflicts {
					finalTargets = append(finalTargets, ConnectorTextBodyTarget(r.Id, i, box))
				}
			}
		}
		for _, target := range labelTargets {
			if target.Kind != "body" {
				finalTargets = append(finalTargets, target)
			}
		}
		labelTargets = finalTargets
		for _, p := range pills {
			box, _, _ := planPillBounds(p)
			bodyRects = append(bodyRects, box)
		}
		for i := range placements {
			p := &placements[i]
			routeClear := p.Clear
			p.Clear = !geometry.Collides(p.Box, bodyRects)
			for j, q := range placements {
				if i != j && geometry.Collides(p.Box, []geometry.ScreenRect{q.Box}) {
					p.Clear = false
				}
			}
			for _, o := range labelObstacles {
				if o.Owner < 0 && geometry.Collides(p.Box, []geometry.ScreenRect{o.Rect}) {
					p.Clear = false
				}
			}
			if !routeClear {
				for _, s := range labelStrokes {
					if s.Owner != measuredLabels[i].Index && ConnectorTextStrokeHits(p.Box, []ConnectorTextStroke{s}) {
						p.Clear = false
					}
				}
			}
		}
	}
	return PlanContentLayout{Texts: texts, Pills: pills, Requests: measuredLabels, Placements: placements, Targets: labelTargets, Strokes: labelStrokes, Bounds: measuredBounds, HasTitleInk: titleBounds != nil}
}
