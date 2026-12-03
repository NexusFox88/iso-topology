package integration_test

import (
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
)

// These regression fixtures exercise label placement/repair with an awkward
// fixed docking arrangement. Pin the historical automatically selected faces
// so improved default docking cannot remove the defect before the gate runs.
// The separate automatic-routing tests cover the unconstrained input.
func pinIsoFixtureFaces(doc *model.Document) *model.Document {
	scene := render.RenderSceneObserved(doc, true)
	for _, route := range scene.Routes {
		if route.Drawing == nil {
			continue
		}
		c := doc.Scene().Connectors[route.Index]
		c.From, c.To = route.Drawing.ResolvedSource, route.Drawing.ResolvedTarget
	}
	return doc
}
