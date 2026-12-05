package diagnostics

import (
	"fmt"
	"sort"

	model "github.com/NexusFox88/iso-topology/internal/model"
)

func modelAssetIssues(doc *model.Document) []model.Issue {
	var out []model.Issue
	check := func(a *model.Appearance, path string) {
		if a == nil {
			return
		}
		if model.AppearanceMesh(a) == nil {
			out = append(out, model.Issue{Severity: model.SeverityError, Path: path + ".appearance.asset", Message: "node model is unresolved; validate and bind the document's embedded model resources"})
		}
	}
	var walk func([]*model.CompositePart, string)
	walk = func(parts []*model.CompositePart, path string) {
		for i, p := range parts {
			if p == nil {
				continue
			}
			at := fmt.Sprintf("%s.parts[%d]", path, i)
			check(p.Appearance, at)
			walk(p.Parts, at)
		}
	}
	ids := make([]string, 0, len(doc.Nodes))
	for id := range doc.Nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		n := doc.Nodes[id]
		if n != nil {
			check(n.Appearance, "nodes."+id)
			walk(n.Parts, "nodes."+id)
		}
	}
	return out
}
