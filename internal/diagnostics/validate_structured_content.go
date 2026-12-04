package diagnostics

import (
	"fmt"
	"sort"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/style"
)

func structuredContentIssues(doc *model.Document) []model.Issue {
	var out []model.Issue
	check := func(shape string, c *model.Content, path string) {
		if c == nil {
			return
		}
		if c.Layout != "" && c.Layout != "faces" && c.Layout != "panel" {
			out = append(out, model.Issue{Severity: model.SeverityError, Path: path + ".content.layout", Message: "content layout must be faces or panel"})
		}
		if len(c.Cells) > 0 && !style.BoxFamilyShape(shape) {
			out = append(out, model.Issue{Severity: model.SeverityWarning, Path: path + ".content.cells", Message: "structured top cells require a box-family node; this shape does not render cells"})
		}
		if len(c.Rows) > 0 && !style.BoxFamilyShape(shape) {
			out = append(out, model.Issue{Severity: model.SeverityWarning, Path: path + ".content.rows", Message: "structured body rows require a box-family node; this shape does not render body rows"})
		}
	}
	var walk func([]*model.CompositePart, string)
	walk = func(parts []*model.CompositePart, path string) {
		for i, p := range parts {
			if p != nil {
				at := fmt.Sprintf("%s.parts[%d]", path, i)
				check(p.Shape, p.Content, at)
				walk(p.Parts, at)
			}
		}
	}
	var ids []string
	for id := range doc.Nodes {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		n := doc.Nodes[id]
		if n != nil {
			path := "nodes." + id
			check(n.Shape, n.Content, path)
			walk(n.Parts, path)
		}
	}
	return out
}
