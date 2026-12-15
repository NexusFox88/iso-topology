package scene

import model "github.com/NexusFox88/iso-topology/internal/model"

func PolicyConnectors(n *model.Node, c *model.Canvas) []*model.Connector {
	conns := ModelConnectors(n)
	if c == nil || c.Routing != "negotiated" {
		return conns
	}
	out := make([]*model.Connector, len(conns))
	for i, v := range conns {
		if v == nil {
			continue
		}
		x := *v
		if x.Routing == "" {
			x.Routing = "orthogonal"
		}
		if x.LabelFontFamily == "" {
			x.LabelFontFamily = "Source Sans Pro"
		}
		out[i] = &x
	}
	return out
}
