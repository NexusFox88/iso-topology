package render

import (
	"strconv"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/quality"
	"github.com/MarkovWangRR/iso-topology/internal/routing"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
	"github.com/MarkovWangRR/iso-topology/internal/typography"
)

// SceneResult is a single render's submitted SVG, connector geometry and
// screen-label geometry. It does not yet replace the separate body, top-face
// budget or isometric world interaction resolvers. Empty ScreenLabels is authoritative
// for this layer; the plan renderer has no isometric screen-label layer.
type SceneResult struct {
	SVG               string                         `json:"svg"`
	Routes            []routing.ConnectorRoute       `json:"routes"`
	ScreenLabels      []typography.ScreenLabel       `json:"screen_labels"`
	ConnectorLabels   []routing.ConnectorLabelRecord `json:"connector_labels,omitempty"`
	PlanLabels        []routing.PlanLabel            `json:"plan_labels,omitempty"`
	IsoRouteCrowding  *routing.IsoRouteCrowding      `json:"iso_route_crowding,omitempty"`
	PlanRouteCrowding *quality.PlanRouteCrowding     `json:"plan_route_crowding,omitempty"` // detailed reports only
	Model             []PartModel                    `json:"model,omitempty"`               // requested by RenderSceneWithInteraction
}

// RenderScene collects screen labels at their producer, after obstacle
// placement and at the SVG emitter's precision. Collection never changes SVG
// bytes and does not parse geometry back out of the SVG or rerun placement.
func RenderScene(doc *model.Document) SceneResult {
	return RenderSceneObserved(doc, false)
}

// RenderSceneWithInteraction returns the preview and its world interaction
// model together. Plan geometry and final title placement are resolved once
// and shared; iso interaction retains its established body/content resolver.
// Each call owns its result, including the nested selection and port slices.
func RenderSceneWithInteraction(doc *model.Document) SceneResult {
	return renderSceneResolved(doc, false, true)
}

// Detailed label conflicts can be quadratic in a dense scene. Reports publish
// them; previews omit them. Internal candidate gates can still require those
// observations to certify a route, and retain their accepted content layout.
func RenderSceneObserved(doc *model.Document, labelConflicts bool) SceneResult {
	return renderSceneResolved(doc, labelConflicts, false)
}

func renderSceneResolved(doc *model.Document, labelConflicts, interaction bool) SceneResult {
	out := SceneResult{ScreenLabels: make([]typography.ScreenLabel, 0)}
	if doc == nil || doc.Scene() == nil {
		return out
	}
	n := doc.Scene()
	if doc.Canvas != nil && doc.Canvas.Projection == "top" {
		plan := ResolvePlanScene(n, doc.Theme, doc.Canvas, true, labelConflicts)
		out.SVG = RenderResolvedPlan(plan, doc.Canvas, nil, &out.ConnectorLabels, &out.PlanLabels)
		if labelConflicts {
			out.PlanRouteCrowding = plan.Crowding
		}
		if interaction {
			out.Model = BuildInteractionModelResolved(doc, plan)
		}
		return out
	}
	if interaction {
		out.Model = BuildInteractionModel(doc)
	}
	if n.Shape != "composite" {
		out.SVG = RenderWithCanvas(n, doc.Theme, doc.Canvas, doc.Annotations)
		return out
	}
	rc := &RouteCollector{ScreenLabels: &out.ScreenLabels, LabelConflicts: labelConflicts}
	out.SVG = RenderComposite(n, doc.Theme, doc.Canvas, doc.Annotations, rc)
	out.Routes = rc.Routes
	if labelConflicts {
		out.IsoRouteCrowding = routing.ObserveIsoRouteCrowding(rc.Routes, rc.Paint)
	}
	for _, route := range out.Routes {
		if route.Drawing != nil && route.Drawing.Label != nil && route.Drawing.Label.Typography != nil {
			out.ConnectorLabels = append(out.ConnectorLabels, routing.ConnectorLabelRecord{ConnectorIndex: route.Index, Label: *route.Drawing.Label})
		}
	}
	return out
}

func ObserveScreenLabel(index int, p scene.PartInfo, block typography.ScreenTextBlock, cx, y float64, family, weight string) typography.ScreenLabel {
	out := typography.ScreenLabel{PartID: p.Id, PartIndex: index,
		Bounds:     typography.ScreenLabelRect{X: geometry.SvgCoord(cx - block.Width/2), Y: geometry.SvgCoord(y), Width: geometry.SvgCoord(block.Width), Height: geometry.SvgCoord(block.Height)},
		FontFamily: family, FontWeight: weight, TextMetrics: "estimated-advance"}
	if block.Font == nil {
		// Legacy text is emitted at one decimal, while its box was computed
		// with the requested size. Observe that real contract without fixing it
		// by silently inventing known glyph bounds for an arbitrary font.
		out.FontSize, _ = strconv.ParseFloat(strconv.FormatFloat(block.Size, 'f', 1, 64), 64)
		out.Lines = []typography.ScreenLabelLine{{Text: p.ScreenLabel, X: geometry.SvgCoord(cx), Baseline: geometry.SvgCoord(y+block.Height/2) + .35*out.FontSize}}
		return out
	}
	out.FontSize, out.TextMetrics, out.FontHash = block.Size, "shaped-ink", block.Font.Hash()
	for _, line := range block.Lines {
		x, baseline := geometry.SvgCoord(cx), geometry.SvgCoord(y+line.Baseline)
		m := block.Font.Measure(line.Text)
		advance := m.Advance * out.FontSize
		l := typography.ScreenLabelLine{Text: line.Text, X: x, Baseline: baseline, Advance: &advance}
		if m.HasInk {
			l.InkBounds = &typography.ScreenLabelRect{X: x + (m.Left-m.Advance/2)*out.FontSize, Y: baseline + m.Top*out.FontSize,
				Width: (m.Right - m.Left) * out.FontSize, Height: (m.Bottom - m.Top) * out.FontSize}
		}
		out.Lines = append(out.Lines, l)
	}
	return out
}
