package engine

import (
	"context"
	"fmt"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/editing"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
)

type DesignOptions = editing.DesignOptions
type DesignResult = editing.DesignResult

// PreviewDesignWithReport returns diagnostics for the view Studio displays.
func PreviewDesignWithReport(d DesignResult, projection string) (render.SceneResult, diagnostics.RenderReport) {
	if projection == "" {
		return d.Scene, d.Report
	}
	doc := editing.DesignViewDocument(d, "")
	if doc == nil || (doc.Canvas.Projection == "top") == (projection == "top") {
		return d.Scene, d.Report
	}
	doc = editing.DesignViewDocument(d, projection)
	return renderViewWithReport(doc, true, d.State.DisplayWidth)
}

// DesignScene coordinates candidate edits with the existing final render/report
// pipeline. Candidate choice belongs to editing, not orchestration.
func DesignScene(doc *model.Document, options DesignOptions) (DesignResult, error) {
	return DesignSceneForEdit(doc, options, nil)
}

// DesignSceneForEdit reuses the last accepted scene while laying out a parsed edit.
// Pass the state returned by ApplyDesignEdit in options.Previous.
func DesignSceneForEdit(doc *model.Document, options DesignOptions, accepted *DesignResult) (DesignResult, error) {
	return DesignSceneContext(context.Background(), doc, options, accepted)
}
func DesignSceneContext(ctx context.Context, doc *model.Document, options DesignOptions, accepted *DesignResult) (DesignResult, error) {
	if doc != nil {
		for _, issue := range diagnostics.Validate(doc) {
			if issue.Severity == "error" {
				return DesignResult{}, fmt.Errorf("design: %s: %s", issue.Path, issue.Message)
			}
		}
	}
	// Measure both widths in one SVG pass. Service checks consume the last
	// (standard) width before editing selects the actual presentation width.
	candidate := func(d *model.Document, width float64) (render.SceneResult, diagnostics.RenderReport) {
		if d.Canvas != nil && d.Canvas.IconMode != "" && width != diagnostics.DefaultDisplayWidth {
			return renderViewWithReport(d, false, width, diagnostics.DefaultDisplayWidth)
		}
		return RenderProjectWithReport(d, width)
	}
	return editing.DesignSceneContext(ctx, doc, options, candidate, accepted)
}

// BuildReadingBundle coordinates transient detail views with the same final
// geometry/report pipeline. Scope selection and acceptance belong to editing.
func BuildReadingBundle(doc *model.Document, width float64) (editing.ReadingBundle, error) {
	if doc != nil {
		for _, issue := range diagnostics.Validate(doc) {
			if issue.Severity == "error" {
				return editing.ReadingBundle{}, fmt.Errorf("reading views: %s: %s", issue.Path, issue.Message)
			}
		}
	}
	return editing.BuildReadingBundle(doc, width, RenderSceneWithReport)
}
