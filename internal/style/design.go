package style

import model "github.com/NexusFox88/iso-topology/internal/model"

// ApplyDesignProfile supplies the versioned new-diagram defaults only when the
// source has no named theme. Partial theme fields override these defaults.
// Compact solids reserve the pixel budget for information; the content measurer
// grows individual objects as needed.
func ApplyDesignProfile(doc *model.Document) { applyDesignProfile(doc, false) }

// ApplyReadableDesignProfile supplies a candidate with complete short words.
// Editing must compare its actual routes before selecting it.
func ApplyReadableDesignProfile(doc *model.Document) { applyDesignProfile(doc, true) }

func applyDesignProfile(doc *model.Document, preserveWords bool) {
	if doc.Theme != nil && doc.Theme.Use != "" {
		return
	}
	authored := doc.Theme
	var unsized []*model.Node
	var parts []*model.CompositePart
	automaticPresentation := false
	var collect func([]*model.CompositePart)
	collect = func(items []*model.CompositePart) {
		for _, p := range items {
			if p == nil {
				continue
			}
			if p.Appearance == nil && (p.Geom == nil || textOnlyStyle(p.Style)) {
				automaticPresentation = true
			}
			if p.Geom == nil && p.Appearance == nil {
				parts = append(parts, p)
			}
			collect(p.Parts)
		}
	}
	for _, n := range doc.Nodes {
		if n != nil {
			if n.Geom == nil && n.Appearance == nil {
				unsized = append(unsized, n)
			}
			collect(n.Parts)
		}
	}
	// Fully authored visual compositions retain their explicit presentation.
	// A typography-only theme must not inject new materials into those nodes.
	if authored != nil && !automaticPresentation && doc.Scene() != nil && len(doc.Scene().Parts) > 0 {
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
	doc.Theme = mergeThemes(doc.Theme, authored)
	// Parse-time caption measurement may materialize a text-only style even
	// without a named theme. It must not disable the default tray role.
	for _, p := range parts {
		if model.IsContainerShape(p.Shape) && p.Role == "" && p.Preset == "" && textOnlyStyle(p.Style) {
			p.Role = "tray"
		}
	}
	ApplyRoleDefaults(doc)
	if !preserveWords {
		return
	}
	for _, n := range unsized {
		growFamilyGeometryForReading(n, doc.Theme, true)
	}
	for _, p := range parts {
		growFamilyGeometryForReading(&model.Node{Shape: p.Shape, Appearance: p.Appearance, Geom: p.Geom, Style: p.Style, Role: p.Role, Preset: p.Preset, Label: p.Label, Icon: p.Icon, Content: p.Content}, doc.Theme, true)
	}
}

func textOnlyStyle(s *model.Style) bool {
	return s == nil || s.Palette == nil && s.Stroke == nil && s.Effects == nil && len(s.Faces) == 0
}
