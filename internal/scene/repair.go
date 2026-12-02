package scene

import (
	model "github.com/MarkovWangRR/iso-topology/internal/model"
)

// WalkParts visits every CompositePart in the document, depth-first.
func WalkParts(doc *model.Document, fn func(*model.CompositePart)) {
	var rec func(parts []*model.CompositePart)
	rec = func(parts []*model.CompositePart) {
		for _, p := range parts {
			if p == nil {
				continue
			}
			fn(p)
			rec(p.Parts)
		}
	}
	for _, n := range doc.Nodes {
		if n != nil {
			rec(n.Parts)
		}
	}
}
