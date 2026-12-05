package editing

import (
	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
	"strings"
	"testing"
)

func TestModelDesignSkipsFailedRenderCandidates(t *testing.T) {
	doc := &model.Document{Nodes: map[string]*model.Node{"scene": {Shape: "composite", Layout: &model.Layout{Mode: "auto"}, Parts: []*model.CompositePart{{ID: "a", Shape: "rectangle"}, {ID: "b", Shape: "rectangle"}}}}}
	failure := render.SceneResult{Errors: []model.Issue{{Severity: model.SeverityError, Path: "a", Message: "appearance budget exceeded"}}}
	for _, failedCall := range []int{1, 2, 0} {
		calls := 0
		result, err := DesignScene(doc, DesignOptions{}, func(candidate *model.Document) (render.SceneResult, diagnostics.RenderReport) {
			calls++
			if failedCall == 0 || calls == failedCall {
				return failure, diagnostics.RenderReport{}
			}
			return render.RenderScene(candidate), diagnostics.RenderReport{}
		})
		if calls < 2 {
			t.Fatal("did not evaluate remaining candidates")
		}
		if failedCall == 0 {
			if err == nil || !strings.Contains(err.Error(), "appearance budget") {
				t.Fatal("lost all-candidates-failed reason", err)
			}
		} else if err != nil || result.Scene.SVG == "" || len(result.Scene.Errors) > 0 {
			t.Fatal("failed candidate replaced valid drawing", err)
		}
	}
}
