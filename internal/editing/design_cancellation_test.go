package editing

import (
	"context"
	"errors"
	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
	"testing"
)

func TestDesignCancellationStopsAfterActiveCandidate(t *testing.T) {
	n := &model.Node{Shape: "composite"}
	for _, id := range []string{"start", "middle", "final", "log"} {
		n.Parts = append(n.Parts, &model.CompositePart{ID: id, Shape: "rectangle", Label: id})
	}
	for _, id := range []string{"middle", "final", "log"} {
		n.Connectors = append(n.Connectors, &model.Connector{From: "start", To: id})
	}
	doc := &model.Document{Nodes: map[string]*model.Node{"scene": n}}
	for _, opts := range []DesignOptions{{}, NewProjectOptions(doc, DesignOptions{})} {
		ctx, cancel := context.WithCancel(t.Context())
		calls := 0
		_, err := DesignSceneContext(ctx, doc, opts, func(*model.Document, float64) (render.SceneResult, diagnostics.RenderReport) {
			calls++
			cancel()
			return render.SceneResult{}, diagnostics.RenderReport{}
		}, nil)
		cancel()
		if !errors.Is(err, context.Canceled) || calls != 1 {
			t.Fatalf("evaluated %d candidates, err %v", calls, err)
		}
	}
}
