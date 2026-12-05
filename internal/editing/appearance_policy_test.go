package editing

import (
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/quality"
	"testing"
)

func TestAdvancedAppearanceRankingIsOptIn(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		doc := &model.Document{Nodes: map[string]*model.Node{"scene": {Shape: "composite", Parts: []*model.CompositePart{{ID: "api", Shape: "rectangle"}}}}}
		if enabled {
			doc.Scene().Parts[0].Appearance = &model.Appearance{Asset: "explicit-selection"}
		}
		stable := &designCandidate{doc: doc, movement: 0, defects: quality.VisualDefects{{Kind: "connector-label-blocked"}: 1}}
		moved := &designCandidate{doc: doc, movement: 50}
		if got := designBetter(stable, moved, 1600); got == enabled {
			t.Fatalf("advanced=%v: ordinary movement preference changed without opt-in", enabled)
		}
	}
}
