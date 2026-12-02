package scene

import (
	model "github.com/MarkovWangRR/iso-topology/internal/model"
)

// FindPart locates a composite part by id anywhere in the document's node
// trees, or nil if no part carries that id (a bare top-level node is not a
// part). Mirrors the walk in ResolvePartStyle.
func FindPart(doc *model.Document, id string) *model.CompositePart {
	if doc == nil {
		return nil
	}
	var found *model.CompositePart
	var walk func(ps []*model.CompositePart)
	walk = func(ps []*model.CompositePart) {
		for _, p := range ps {
			if p == nil || found != nil {
				continue
			}
			if p.ID == id {
				found = p
				return
			}
			walk(p.Parts)
		}
	}
	for _, n := range doc.Nodes {
		if n == nil {
			continue
		}
		walk(n.Parts)
		if found != nil {
			break
		}
	}
	return found
}
