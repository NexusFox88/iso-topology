package scene

import model "github.com/NexusFox88/iso-topology/internal/model"

func HasModelAppearance(n *model.Node) bool {
	if n == nil {
		return false
	}
	if n.Appearance != nil {
		return true
	}
	var walk func([]*model.CompositePart) bool
	walk = func(parts []*model.CompositePart) bool {
		for _, p := range parts {
			if p != nil && (p.Appearance != nil || walk(p.Parts)) {
				return true
			}
		}
		return false
	}
	return walk(n.Parts)
}

// ModelConnectors binds default model-scene captions to a bundled font so
// rendering and diagnostics observe the same ink. Explicit fonts and the
// authored document are unchanged. Ordinary scenes retain their defaults.
func ModelConnectors(n *model.Node) []*model.Connector {
	if n == nil {
		return nil
	}
	if !HasModelAppearance(n) {
		return n.Connectors
	}
	native := HasNativeAssembly(n)
	out := make([]*model.Connector, len(n.Connectors))
	for i, c := range n.Connectors {
		if c == nil {
			continue
		}
		copy := *c
		// Native assemblies opt into physical docking and routed clearances.
		// An authored straight path remains straight; ordinary/imported scenes
		// retain their existing connector default.
		if native && copy.Routing == "" {
			copy.Routing = "orthogonal"
		}
		if copy.LabelFontFamily == "" {
			copy.LabelFontFamily = "Source Sans Pro"
		}
		out[i] = &copy
	}
	return out
}

// HasNativeAssembly selects only the new opt-in constraint workflow. Existing
// imported models keep their accepted layout behavior.
func HasNativeAssembly(n *model.Node) bool {
	if n == nil {
		return false
	}
	if n.Appearance != nil && n.Appearance.Assembly != nil {
		return true
	}
	var walk func([]*model.CompositePart) bool
	walk = func(parts []*model.CompositePart) bool {
		for _, p := range parts {
			if p != nil && ((p.Appearance != nil && p.Appearance.Assembly != nil) || walk(p.Parts)) {
				return true
			}
		}
		return false
	}
	return walk(n.Parts)
}
