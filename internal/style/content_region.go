package style

import (
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/iso25d"
)

// Match the composite renderer's suppression of on-face text BEFORE layout.
// In particular, a screen label leaves an icon-only top face, with its own
// size and placement; retaining the suppressed label would observe a layout
// that the renderer never submitted.
func FlattenCompositeContent(p *model.CompositePart, theme *model.Theme) (string, iso25d.ConvertOpts) {
	label := p.Label
	if merged := ResolveStyleWithRole(theme, p.Shape, p.Role, p.Preset, p.Style); merged != nil && merged.Text != nil && merged.Text.Orient == "screen" {
		label = ""
	}
	return Flatten(&model.Node{Shape: p.Shape, Appearance: p.Appearance, Geom: p.Geom, Style: p.Style, Preset: p.Preset, Role: p.Role, Label: label, Icon: p.Icon, Content: p.Content}, theme)
}
