package scene

import (
	model "github.com/MarkovWangRR/iso-topology/internal/model"
)

// CloneDocParts isolates fields changed by the repair simulation. Routing
// repair also assigns connector.Routing, so those records must not alias the
// caller's document even though their read-only nested geometry can be shared.
func CloneDocParts(doc *model.Document) *model.Document {
	nd := *doc
	nd.Nodes = map[string]*model.Node{}
	for k, n := range doc.Nodes {
		if n == nil {
			nd.Nodes[k] = nil
			continue
		}
		c := *n
		c.Parts = CloneParts(n.Parts)
		if n.Connectors != nil {
			c.Connectors = make([]*model.Connector, len(n.Connectors))
			for i, connector := range n.Connectors {
				if connector != nil {
					copy := *connector
					c.Connectors[i] = &copy
				}
			}
		}
		if n.Layout != nil {
			l := *n.Layout
			c.Layout = &l
		}
		nd.Nodes[k] = &c
	}
	return &nd
}
