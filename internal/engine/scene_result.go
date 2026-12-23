package engine

import (
	"fmt"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/routing"
)

// RenderSceneWithReport shares the exact emitted screen/connector-label records with
// the report. Other report diagnostics retain their existing resolvers.
func RenderSceneWithReport(doc *model.Document) (render.SceneResult, diagnostics.RenderReport) {
	return renderViewWithReport(doc, false)
}

// RenderProjectWithReport evaluates an exported view at the saved display width.
func RenderProjectWithReport(doc *model.Document, width float64) (render.SceneResult, diagnostics.RenderReport) {
	return renderViewWithReport(doc, false, width)
}

func renderViewWithReport(doc *model.Document, interactive bool, widths ...float64) (render.SceneResult, diagnostics.RenderReport) {
	scene, owners := render.ObserveReportView(doc, interactive)
	if len(scene.Errors) > 0 {
		report := diagnostics.RenderReport{}
		for _, issue := range scene.Errors {
			report.Defects = append(report.Defects, diagnostics.ReportDefect{Kind: "node-appearance-render", Severity: string(issue.Severity), Location: issue.Path, Message: issue.Message})
		}
		return scene, report
	}
	report := buildRenderReport(doc, scene)
	report.Display = diagnostics.ObserveDisplayReadability(scene.SVG, widths...)
	if doc != nil && doc.Canvas != nil && doc.Canvas.IconMode != "" {
		report.Defects = append(report.Defects, diagnostics.ServiceDefects(doc, scene.SVG)...)
		report.Defects = append(report.Defects, diagnostics.ServiceCaptionDefects(scene.ScreenLabels, owners)...)
		report.Defects = append(report.Defects, diagnostics.ServiceDisplayDefect(report.Display, doc.Canvas.Projection)...)
	}
	if doc != nil {
		report.Defects = append(report.Defects, diagnostics.SubmittedRouteCoverageReport(&scene)...)
		report.Defects = append(report.Defects, diagnostics.GroupRouteReport(doc.Scene(), doc.Theme, doc.Canvas, &scene)...)
	}
	report.ConnectorLabels = scene.ConnectorLabels
	report.PlanLabels = scene.PlanLabels
	report.Routing = scene.Routing
	if scene.Routing != nil && scene.Routing.Status != "complete" {
		report.Defects = append(report.Defects, diagnostics.ReportDefect{Kind: "routing-unresolved", Severity: "warning", Location: "connections", Message: "negotiated routing: " + scene.Routing.Status})
	}
	report.PlanRouteCrowding = scene.PlanRouteCrowding
	report.IsoRouteCrowding = scene.IsoRouteCrowding
	if c := scene.IsoRouteCrowding; c != nil {
		if c.Status != "complete" {
			report.Defects = append(report.Defects, diagnostics.ReportDefect{Kind: "iso-route-clearance-unresolved", Severity: "warning", Location: "iso routes", Message: c.Reason})
		}
		for _, conflict := range c.Conflicts {
			report.Defects = append(report.Defects, diagnostics.ReportDefect{Kind: "iso-route-clearance", Severity: "warning", Location: fmt.Sprintf("connector[%d], connector[%d]", conflict.ConnectorIndex, conflict.PeerIndex), Message: "submitted isometric routes lack separation within the declared visible-envelope scope (" + conflict.Kind + ")"})
		}
	}
	if c := scene.PlanRouteCrowding; c != nil {
		if c.Status != "complete" {
			report.Defects = append(report.Defects, diagnostics.ReportDefect{Kind: "plan-route-clearance-unresolved", Severity: "warning", Location: "plan routes", Message: c.Reason})
		}
		for _, conflict := range c.Conflicts {
			report.Defects = append(report.Defects, diagnostics.ReportDefect{Kind: "plan-route-clearance", Severity: "warning", Location: fmt.Sprintf("connector[%d], connector[%d]", conflict.ConnectorIndex, conflict.PeerIndex), Message: "submitted plan routes lack separation outside their shared endpoint neighbourhood (" + conflict.Kind + ")"})
		}
	}
	for _, label := range scene.PlanLabels {
		if label.Placement != nil && label.Placement.Status == "blocked" {
			location := label.PartID
			if location == "" {
				location = fmt.Sprintf("plan-part[%d]", label.PartIndex)
			}
			report.Defects = append(report.Defects, diagnostics.ReportDefect{Kind: "plan-label-placement", Severity: "warning", Location: location, Message: "plan title intersects protected geometry within its declared placement scope"})
		}
		if label.Status == "overflow" {
			location := label.PartID
			if location == "" {
				location = fmt.Sprintf("plan-part[%d]", label.PartIndex)
			}
			report.Defects = append(report.Defects, diagnostics.ReportDefect{Kind: "plan-label-fit", Severity: "warning", Location: location, Message: fmt.Sprintf("plan title ink exceeds its available budget (left/top/right/bottom): %.2f / %.2f / %.2f / %.2f", label.Overflow[0], label.Overflow[1], label.Overflow[2], label.Overflow[3])})
		}
	}
	for _, record := range scene.ConnectorLabels {
		if record.Label.Typography.Placement == "blocked" {
			report.Defects = append(report.Defects, diagnostics.ReportDefect{Kind: "connector-label-placement", Severity: "warning", Location: fmt.Sprintf("connector[%d]", record.ConnectorIndex), Message: routing.ConnectorTextConflictMessage(record.Label.Typography.Conflicts)})
		}
	}
	return scene, report
}
