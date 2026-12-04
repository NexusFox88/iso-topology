package layout

import (
	model "github.com/NexusFox88/iso-topology/internal/model"
)

// A relationship is ranked at every containing scope, using its direct child
// representative. The original connector keeps its exact leaf endpoints.
func scopeConnectors(parts []*model.CompositePart, connectors []*model.Connector) []*model.Connector {
	owners := map[string]string{}
	var walk func([]*model.CompositePart, string)
	walk = func(parts []*model.CompositePart, owner string) {
		for _, p := range parts {
			if p == nil {
				continue
			}
			id := owner
			if id == "" {
				id = p.ID
			}
			owners[p.ID] = id
			walk(p.Parts, id)
		}
	}
	walk(parts, "")
	var out []*model.Connector
	for _, c := range connectors {
		if c == nil {
			continue
		}
		from, to := owners[model.ConnectorTarget(c.From)], owners[model.ConnectorTarget(c.To)]
		if from == "" || to == "" || from == to {
			continue
		}
		copy := *c
		copy.From, copy.To = from, to
		out = append(out, &copy)
	}
	return out
}

func arrangeScopedGraph(parts []*model.CompositePart, connectors []*model.Connector, lay *model.Layout, cell float64, path string, issues *[]model.Issue) {
	if lay.Engine != "" && arrangeEngineAuto(parts, connectors, lay, cell, path, issues) {
		return
	}
	back := FeedbackEdges(parts, connectors)
	switch {
	case len(back) == 0:
		arrangeAuto(parts, connectors, lay, cell, path, issues)
	case HasReciprocalBackEdge(connectors, back):
		arrangeForce(parts, connectors, lay, cell)
	default:
		saved := snapshotOffsets(parts)
		arrangeAuto(parts, reversedForRanking(connectors, back), lay, cell, path, issues)
		if TrialTunnels(parts, connectors, back) > 0 {
			restoreOffsets(parts, saved)
			arrangeForce(parts, connectors, lay, cell)
		}
	}
}
