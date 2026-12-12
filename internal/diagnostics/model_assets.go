package diagnostics

import (
	"fmt"
	"sort"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/meshasset"
)

func modelAssetIssues(doc *model.Document) []model.Issue {
	var out []model.Issue
	check := func(a *model.Appearance, path string, geom *model.Geom) {
		if a == nil {
			return
		}
		w, d, h := 0.0, 0.0, 0.0
		if geom != nil {
			w, d, h = geom.W, geom.D, geom.H
		}
		if a.Assembly != nil {
			if a.Asset != "" {
				out = append(out, model.Issue{Severity: model.SeverityError, Path: path + ".appearance", Message: "choose assembly or asset, not both"})
				return
			}
			if _, err := meshasset.BuildAssembly(a.Assembly, meshasset.AssemblyDimensions(w, d, h)); err != nil {
				out = append(out, model.Issue{Severity: model.SeverityError, Path: path + ".appearance.assembly", Message: err.Error()})
			}
			return
		}
		if model.AppearanceMeshAt(a, w, d, h) == nil {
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
			check(p.Appearance, at, p.Geom)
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
			check(n.Appearance, "nodes."+id, n.Geom)
			walk(n.Parts, "nodes."+id)
		}
	}
	return out
}
