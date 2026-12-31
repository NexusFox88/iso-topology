package editing

import (
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

func resolveInferredFaces(parts []*model.CompositePart) {
	for _, p := range parts {
		if len(p.Parts) > 0 {
			resolveInferredFaces(p.Parts)
		} else if *model.CompositePartInferredCard(p) && p.Geom != nil {
			p.Geom.W, p.Geom.D, p.Geom.H = scene.PartDimensions(p)
		}
	}
}

// NewProjectOptions is shared by the interactive entry points. The Go API,
// render and opening a saved document must not silently opt in to a new layout.
func NewProjectOptions(d *model.Document, o DesignOptions) DesignOptions {
	return autoOptions(d, o, 3)
}

// CheckedProjectOptions lets small checked drafts use the same measured
// routing as larger diagrams, retaining all explicit geometry and old defaults.
func CheckedProjectOptions(d *model.Document, o DesignOptions) DesignOptions {
	return autoOptions(d, o, 1)
}
func autoOptions(d *model.Document, o DesignOptions, minimum int) DesignOptions {
	if d == nil || d.Scene() == nil || d.Canvas != nil && d.Canvas.Projection == "top" || o.Reflow {
		return o
	}
	if s := o.Previous; s != nil && (s.Version != 1 || s.Presentation != "" || len(s.Positions)+len(s.Routes) > 0 || s.DisplayWidth != 0 || s.Purpose != "") {
		return o
	}
	n := d.Scene()
	if n.Layout != nil && (n.Layout.Mode != "" && n.Layout.Mode != "auto" || n.Layout.Gap != nil) {
		return o
	}
	if _, err := layout.CheckAutomaticInput(n); err != nil || len(n.Connectors) < minimum {
		return o
	}
	for _, c := range n.Connectors {
		if c == nil || c.Bend != nil || len(c.Waypoints)+len(c.Waypoints3D) > 0 || c.Elbow != "" || c.From != model.ConnectorTarget(c.From) || c.To != model.ConnectorTarget(c.To) || c.Routing != "" && c.Routing != "orthogonal" && c.Routing != "orthogonal2" {
			return o
		}
	}
	o.Previous = &layout.LayoutState{Version: 1, Presentation: layout.AutomaticPresentation}
	return o
}
