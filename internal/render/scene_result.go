package render

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/quality"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/internal/typography"
)

// SceneResult is a single render's submitted SVG, connector geometry and
// screen-label geometry. It does not yet replace the separate body, top-face
// budget or isometric world interaction resolvers. Empty ScreenLabels is authoritative
// for this layer; the plan renderer has no isometric screen-label layer.
type SceneResult struct {
	Routing *routing.RoutingReport `json:"routing,omitempty"`
	// Errors are fatal producer failures. When nonempty, SVG and interaction
	// records are absent; callers must retain their previous accepted drawing.
	Errors            []model.Issue                  `json:"errors,omitempty"`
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
	return renderSceneResolved(doc, false, true, nil)
}

// Detailed label conflicts can be quadratic in a dense scene. Reports publish
// them; previews omit them. Internal candidate gates can still require those
// observations to certify a route, and retain their accepted content layout.
func RenderSceneObserved(doc *model.Document, labelConflicts bool) SceneResult {
	return renderSceneResolved(doc, labelConflicts, false, nil)
}

// RenderSceneForReport observes owner bounds in the same SVG coordinates as
// the final labels. No second layout or change to the public scene is needed.
func RenderSceneForReport(doc *model.Document) (SceneResult, []geometry.ScreenRect) {
	return ObserveReportView(doc, false)
}

// ObserveReportView can include Studio hit targets in the same resolution pass.
func ObserveReportView(doc *model.Document, interactive bool) (SceneResult, []geometry.ScreenRect) {
	var owners []geometry.ScreenRect
	result := renderSceneResolved(doc, true, interactive, &owners)
	return result, owners
}

func renderSceneResolved(doc *model.Document, labelConflicts, interaction bool, owners *[]geometry.ScreenRect) SceneResult {
	out := SceneResult{ScreenLabels: make([]typography.ScreenLabel, 0)}
	if doc == nil || doc.Scene() == nil {
		return out
	}
	n := doc.Scene()
	if needsStandaloneScene(n, doc.Canvas) {
		n = standaloneModelScene(n)
	}
	if doc.Canvas != nil && doc.Canvas.Projection == "top" {
		plan := ResolvePlanScene(n, doc.Theme, doc.Canvas, true, labelConflicts)
		out.Routing = plan.Routing
		out.SVG = renderResolvedPlan(plan, doc.Canvas, nil, &out.ConnectorLabels, &out.PlanLabels, &out.Errors)
		if len(out.Errors) > 0 {
			return SceneResult{Errors: out.Errors}
		}
		if labelConflicts {
			out.PlanRouteCrowding = plan.Crowding
		}
		if interaction {
			out.Model = BuildInteractionModelResolved(doc, plan)
		}
		return out
	}
	if n.Shape != "composite" {
		out.SVG = RenderWithCanvas(n, doc.Theme, doc.Canvas, doc.Annotations)
		if interaction {
			out.Model = BuildInteractionModel(doc)
		}
		return out
	}
	rc := &RouteCollector{labelOwners: owners, ScreenLabels: &out.ScreenLabels, LabelConflicts: labelConflicts}
	out.SVG = RenderComposite(n, doc.Theme, doc.Canvas, doc.Annotations, rc)
	if len(rc.Errors) > 0 {
		return SceneResult{Errors: rc.Errors}
	}
	if interaction {
		out.Model = BuildInteractionModel(doc)
	}
	out.Routes = rc.Routes
	out.Routing = rc.Negotiation
	if labelConflicts {
		out.IsoRouteCrowding = routing.ObserveIsoRouteCrowding(rc.Routes, rc.Paint)
		// A concave mask cannot be eroded as a convex polygon. For the reading
		// grid, test the entire submitted stroke instead. Extra visible ink is
		// conservative for separation, never an assertion about body visibility.
		if model.UsesReadingGrid(doc.Canvas) && out.IsoRouteCrowding.Reason == "non-convex opaque body coverage" {
			full := routing.ObserveIsoRouteCrowding(rc.Routes, make([]routing.ConnectorPaintPart, len(rc.Paint)))
			full.Scope = "full-stroke-upper-bound," + full.Scope
			out.IsoRouteCrowding = full
		}
	}
	for _, route := range out.Routes {
		if route.Drawing != nil && route.Drawing.Label != nil && route.Drawing.Label.Typography != nil {
			out.ConnectorLabels = append(out.ConnectorLabels, routing.ConnectorLabelRecord{ConnectorIndex: route.Index, Label: *route.Drawing.Label})
		}
	}
	return out
}
