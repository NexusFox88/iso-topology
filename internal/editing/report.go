package editing

import (
	"github.com/MarkovWangRR/iso-topology/internal/diagnostics"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
)

// ApplyPatch applies a patch to the document in place, returning whether it hit
// a target. Patch targets match by part id or label.
func ApplyPatch(doc *model.Document, p diagnostics.Patch) bool {
	if doc == nil {
		return false
	}
	var target *model.CompositePart
	scene.WalkParts(doc, func(part *model.CompositePart) {
		if target == nil && (part.ID == p.Target || part.Label == p.Target) {
			target = part
		}
	})
	if target == nil {
		return false
	}
	switch p.Field {
	case "layout.padding":
		if target.Layout == nil {
			target.Layout = &model.Layout{}
		}
		v := p.Value
		target.Layout.Padding = &v
		return true
	}
	return false
}
