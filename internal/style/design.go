package style

import model "github.com/NexusFox88/iso-topology/internal/model"

// ApplyDesignProfile supplies the versioned new-diagram defaults only when the
// source has no theme. Compact solids reserve more of the final pixel budget
// for information; the content measurer grows individual objects as needed.
func ApplyDesignProfile(doc *model.Document) {
	if doc.Theme != nil {
		return
	}
	doc.Theme = &model.Theme{Use: "technical"}
	ResolveThemeUse(doc)
	size := 22.0
	text := *doc.Theme.Text
	text.Size = &size
	doc.Theme.Text = &text
	if tray := doc.Theme.Roles["tray"]; tray != nil {
		tray = MergeStyle(nil, tray)
		if tray.Text == nil {
			tray.Text = &model.Text{}
		}
		caption := *tray.Text
		caption.Size = &size
		tray.Text = &caption
		doc.Theme.Roles["tray"] = tray
	}
	for name, geom := range map[string]model.Geom{
		"rectangle": {W: 128, D: 80, H: 16}, "square": {W: 104, D: 104, H: 16},
		"cylinder": {W: 100, D: 100, H: 52}, "stored_data": {W: 100, D: 100, H: 52},
		"queue": {W: 112, D: 112, H: 24}, "hexprism": {W: 112, D: 112, H: 24},
	} {
		g := geom
		doc.Theme.ShapeGeoms[name] = &g
	}
	ApplyRoleDefaults(doc)
}
