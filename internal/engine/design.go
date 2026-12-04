package engine

import (
	"fmt"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/editing"
	model "github.com/NexusFox88/iso-topology/internal/model"
)

type DesignOptions = editing.DesignOptions
type DesignResult = editing.DesignResult

// DesignScene coordinates candidate edits with the existing final render/report
// pipeline. Candidate choice belongs to editing, not orchestration.
func DesignScene(doc *model.Document, options DesignOptions) (DesignResult, error) {
	if doc != nil {
		for _, issue := range diagnostics.Validate(doc) {
			if issue.Severity == "error" {
				return DesignResult{}, fmt.Errorf("design: %s: %s", issue.Path, issue.Message)
			}
		}
	}
	return editing.DesignScene(doc, options, RenderSceneWithReport)
}
