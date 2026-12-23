package diagnostics

import (
	"fmt"
	"math"

	model "github.com/NexusFox88/iso-topology/internal/model"
	scenepkg "github.com/NexusFox88/iso-topology/internal/scene"
)

// OutDegreeIssues warns when a single part has 5 or more outgoing connectors.
func OutDegreeIssues(doc *model.Document) []model.Issue {
	if doc == nil {
		return nil
	}
	var issues []model.Issue

	scene := doc.Scene()
	if scene == nil {
		return nil
	}

	// Count out-degree per part id (strip anchor suffix)
	outCount := map[string]int{}
	firstIdx := map[string]int{}
	for i, c := range scene.Connectors {
		if c.From == "" {
			continue
		}
		id := model.ConnectorTarget(c.From)
		outCount[id]++
		if _, seen := firstIdx[id]; !seen {
			firstIdx[id] = i
		}
	}

	// Emit at most one issue per part (the first connector that pushed it to ≥5)
	type hit struct {
		id    string
		count int
		idx   int
	}
	var hits []hit
	for id, cnt := range outCount {
		if cnt >= 5 {
			hits = append(hits, hit{id, cnt, firstIdx[id]})
		}
	}
	// Stable order
	for i := 0; i < len(hits); i++ {
		for j := i + 1; j < len(hits); j++ {
			if hits[i].idx > hits[j].idx {
				hits[i], hits[j] = hits[j], hits[i]
			}
		}
	}
	for _, h := range hits {
		issues = append(issues, model.Issue{
			Severity: model.SeverityWarning,
			Path:     fmt.Sprintf("nodes.scene.connectors[%d]", h.idx),
			Message:  fmt.Sprintf("part %q has %d outgoing connectors; consider grouping into a sub-diagram", h.id, h.count),
		})
	}
	return issues
}

// ConnectorTierIssues warns when a connector's two endpoints sit at
// different base heights (wz / tier). Orthogonal connectors hug the
// ground plane, so a height mismatch forces a vertical drop segment
// (riser): fine when it expresses a deliberate cross-tier call, but
// usually it's an accident — peer nodes were given different wz, or one
// endpoint is inside a group whose substrate height lifted it. The base
// heights are read from the SAME lowering the renderer uses, so group
// elevation (geom.h) and stacks are accounted for exactly.
func ConnectorTierIssues(doc *model.Document) []model.Issue {
	if doc == nil {
		return nil
	}
	scene := doc.Scene()
	if scene == nil || len(scene.Connectors) == 0 {
		return nil
	}

	// Flatten parts exactly as the renderer does, then index each
	// atomic part's absolute base z by id.
	flat := scenepkg.LowerCompositeParts(scene.Parts, 0, 0, 0)
	wzByID := make(map[string]float64, len(flat))
	for _, p := range flat {
		if p == nil || p.ID == "" {
			continue
		}
		if p.Offset != nil {
			wzByID[p.ID] = p.Offset.WZ
		} else {
			wzByID[p.ID] = 0
		}
	}

	const eps = 0.5
	var issues []model.Issue
	for i, c := range scene.Connectors {
		if c.From == "" || c.To == "" {
			continue
		}
		fromID := model.ConnectorTarget(c.From)
		toID := model.ConnectorTarget(c.To)
		fz, ok1 := wzByID[fromID]
		tz, ok2 := wzByID[toID]
		if !ok1 || !ok2 {
			continue // unresolved endpoints are caught by the reference checks
		}
		if math.Abs(fz-tz) > eps {
			issues = append(issues, model.Issue{
				Severity: model.SeverityWarning,
				Path:     fmt.Sprintf("nodes.scene.connectors[%d]", i),
				Message: fmt.Sprintf(
					"connector endpoints %q (wz %.0f) and %q (wz %.0f) sit on different tiers; the orthogonal route will sprout a vertical drop segment. Put both on the same wz unless this is a deliberate cross-tier call.",
					fromID, fz, toID, tz),
			})
		}
	}
	return issues
}

// NestingIssues retains the traditional three-level guidance for legacy diagrams.
func NestingIssues(doc *model.Document) []model.Issue {
	if doc == nil {
		return nil
	}
	var issues []model.Issue

	for nodeID, n := range doc.Nodes {
		prefix := fmt.Sprintf("nodes.%s", nodeID)
		var walkNesting func(parts []*model.CompositePart, pathPrefix string, depth int)
		walkNesting = func(parts []*model.CompositePart, pathPrefix string, depth int) {
			for _, p := range parts {
				if p == nil {
					continue
				}
				pPath := fmt.Sprintf("%s.parts[%s]", pathPrefix, p.ID)
				if p.ID == "" {
					pPath = pathPrefix + ".parts[?]"
				}
				limit := 3
				if doc.Canvas != nil && doc.Canvas.IconMode != "" {
					limit = 6
				}
				if depth > limit {
					issues = append(issues, model.Issue{
						Severity: model.SeverityWarning,
						Path:     pPath,
						Message:  fmt.Sprintf("nesting depth %d exceeds recommended maximum of %d", depth, limit),
					})
				}
				if model.IsContainerShape(p.Shape) {
					walkNesting(p.Parts, pPath, depth+1)
				}
			}
		}
		walkNesting(n.Parts, prefix, 1)
	}
	return issues
}
