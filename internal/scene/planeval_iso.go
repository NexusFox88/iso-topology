package scene

import (
	model "github.com/MarkovWangRR/iso-topology/internal/model"
)

// CloneSceneForEval deep-copies the parts (whose offsets/Layout applyLayout
// mutates) and the node's own Layout, sharing the connector slice (untouched by
// solving), so evaluating a scene never alters the caller's document.
func CloneSceneForEval(n *model.Node) *model.Node {
	if n == nil {
		return nil
	}
	c := *n
	c.Parts = CloneParts(n.Parts)
	if n.Layout != nil {
		l := *n.Layout
		c.Layout = &l
	}
	return &c
}
