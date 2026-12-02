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

func WorldXYZ(p *model.CompositePart) (x, y, z float64) {
	if p != nil && p.Offset != nil {
		return p.Offset.WX, p.Offset.WY, p.Offset.WZ
	}
	return 0, 0, 0
}

// ParentOf returns the id of the container holding the given part, or "" if it
// sits at the scene root (or isn't found).
func ParentOf(doc *model.Document, id string) string {
	if doc == nil {
		return ""
	}
	var found string
	var walk func(parentID string, ps []*model.CompositePart)
	walk = func(parentID string, ps []*model.CompositePart) {
		for _, p := range ps {
			if p == nil || found != "" {
				continue
			}
			if p.ID == id {
				found = parentID
				return
			}
			walk(p.ID, p.Parts)
		}
	}
	for _, n := range doc.Nodes {
		if n != nil {
			walk("", n.Parts)
		}
	}
	return found
}

// ContainsPart reports whether want is p or anywhere in p's subtree.
func ContainsPart(p *model.CompositePart, want string) bool {
	if p == nil {
		return false
	}
	if p.ID == want {
		return true
	}
	for _, c := range p.Parts {
		if ContainsPart(c, want) {
			return true
		}
	}
	return false
}

// WalkParts visits every CompositePart in the document, depth-first.
func WalkParts(doc *model.Document, fn func(*model.CompositePart)) {
	for _, n := range doc.Nodes {
		if n != nil {
			WalkPartTree(n.Parts, fn)
		}
	}
}

// WalkPartTree visits every part under the given slice, depth-first.
func WalkPartTree(parts []*model.CompositePart, fn func(*model.CompositePart)) {
	for _, p := range parts {
		if p == nil {
			continue
		}
		fn(p)
		WalkPartTree(p.Parts, fn)
	}
}
