package render

import model "github.com/NexusFox88/iso-topology/internal/model"

func needsStandaloneScene(n *model.Node, canvas *model.Canvas) bool {
	return n.Appearance != nil || (n.Shape != "composite" && n.Icon != "" && canvas != nil && canvas.IconMode != "")
}

// A model's caption lives in the existing screen-label system, not baked into
// its material. Keep standalone export consistent with composite rendering.
func standaloneModelScene(n *model.Node) *model.Node {
	p := &model.CompositePart{ID: "model", Shape: n.Shape, Appearance: n.Appearance, Geom: n.Geom, Style: n.Style, Role: n.Role, Preset: n.Preset, Label: n.Label, Icon: n.Icon, Content: n.Content}
	return &model.Node{Shape: "composite", Parts: []*model.CompositePart{p}, Annotations: n.Annotations}
}
