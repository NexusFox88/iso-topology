package editing

import (
	"sort"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/catalog"
	"github.com/NexusFox88/iso-topology/internal/style"
)

// Field is one editable, visually-impactful DSL field — one row of the Studio
// detail form. Fields() returns a slice of these for an element, each with its
// current Value, an effective-value hint (Eff) for inherited/computed fields,
// and an Empty placeholder for genuinely-unset ones.
type Field struct {
	Path    string   `json:"key"`   // dotted YAML path; also the form key
	Label   string   `json:"label"` // English, human-readable
	Desc    string   `json:"desc"`  // one-line semantic description
	Type    string   `json:"type"`  // text | number | color | icon | choice
	Options []string `json:"options,omitempty"`
	Group   string   `json:"group,omitempty"` // section header in the modal
	// Collapsed marks the field's group as collapsed by default in the modal
	// (read from the group's first field). Core groups stay open; advanced /
	// rarely-touched groups (Position, Gradients, Border, Effects) fold away so
	// the form has a clear primary→advanced hierarchy instead of one long dump.
	Collapsed bool   `json:"collapsed,omitempty"`
	Inline    bool   `json:"inline,omitempty"` // compact, laid out side-by-side
	Value     string `json:"value"`            // current value, filled per request
	// Eff is the EFFECTIVE resolved colour (theme→shape→preset cascade,
	// gradients flattened to their start colour) for a color field whose own
	// Value is empty — what the canvas actually shows. The form paints the
	// swatch with it so the picker matches reality, while Value stays empty so
	// an untouched field keeps inheriting. Only set for color-type fields.
	Eff string `json:"eff,omitempty"`
	// Empty is the muted placeholder for a field that has NEITHER an own value
	// NOR a resolved Eff — i.e. genuinely unset. It states what leaving it
	// blank means ("0", "1", "none", "auto"), so no field is ever a mystery
	// blank box.
	Empty string `json:"empty,omitempty"`
	// Sub is a second-level section title WITHIN a tab (group). Fields sharing a
	// Sub render as one titled card, so a compound object (a shadow, one face)
	// reads as a unit instead of loose siblings. Blank = top level of the tab.
	Sub string `json:"sub,omitempty"`
	// ShowWhen gates visibility on another field: "path" shows this field only
	// when that path has a non-empty value; "path=val" requires an exact value.
	// Lets secondary params (gradient direction, shadow offset) and conditional
	// ones (grid columns) appear only when they matter.
	ShowWhen string `json:"showWhen,omitempty"`
	// Control overrides the default widget for the Type: "slider" (numeric
	// 0..max with a unit) or "segmented" (a choice rendered as a button row).
	Control string  `json:"control,omitempty"`
	Unit    string  `json:"unit,omitempty"`
	Min     float64 `json:"min,omitempty"`
	Max     float64 `json:"max,omitempty"`
	Step    float64 `json:"step,omitempty"`
}

// NodeSchema / edgeSchema declare the editable, visually-impactful fields.
// ShapeOptions is DERIVED from the capability report (the single source of
// truth for what the renderer accepts), so adding a shape to the engine makes
// it appear in the Studio picker automatically — no hand-maintained list to
// drift. Only `composite` (the scene container, never a node choice) is
// dropped, and iso_text is shown under its friendlier `text` alias.
func ShapeOptions() []string {
	var out []string
	for _, s := range catalog.CapabilityReport().Shapes {
		switch s.IsoName {
		case "composite":
			// scene container only — not a per-node shape
		case "iso_text":
			out = append(out, "text")
		default:
			out = append(out, s.IsoName)
		}
	}
	return out
}

// ShapeClass buckets a shape by how it takes colour, so the detail form only
// offers controls that actually affect that shape:
//
//	faces   — top/left/right palette (box family, prisms, cylinder, group)
//	outline — dashed border only (boundary)
//	text    — label colour/size (iso_text)
//	fill    — a single surface colour (circle, cloud, person)
func ShapeClass(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "boundary":
		return "outline"
	case "text", "iso_text", "title":
		return "text"
	case "circle", "cloud", "person", "c4-person", "c4_person":
		return "fill"
	default: // rectangle/box/square, triprism/hexprism/octprism, cylinder, group, …
		return "faces"
	}
}

// grp stamps a Group name and collapsed-default onto a run of fields, so
// NodeSchema reads as an ordered list of labelled sections (primary groups
// open, advanced ones collapsed) rather than a flat field soup.
func grp(group string, collapsed bool, fs ...Field) []Field {
	for i := range fs {
		fs[i].Group = group
		fs[i].Collapsed = collapsed
	}
	return fs
}

// sect stamps a Group + Sub (second-level card title) onto a run of fields. The
// card renders expanded.
func sect(group, sub string, fs ...Field) []Field {
	for i := range fs {
		fs[i].Group = group
		fs[i].Sub = sub
	}
	return fs
}

// sectc is sect for a card that should render collapsed by default (advanced /
// rarely-touched: effects, precise offset, repeat).
func sectc(group, sub string, fs ...Field) []Field {
	fs = sect(group, sub, fs...)
	for i := range fs {
		fs[i].Collapsed = true
	}
	return fs
}

// faceFill builds one face's Fill card: a base colour, an optional gradient
// end, and a direction that only appears once a gradient end is set.
func faceFill(sub, base, gradTo, gradDir string) []Field {
	return sect("Fill", sub,
		Field{Path: base, Label: "Base", Desc: "Base color (also the gradient start)", Type: "color", Inline: true},
		Field{Path: gradTo, Label: "Gradient to", Desc: "Leave blank for a solid fill", Type: "color", Inline: true},
		Field{Path: gradDir, Label: "Direction", Type: "choice", Options: dirOpts, ShowWhen: gradTo, Inline: true},
	)
}

// emptyHint is the muted placeholder for a field with no own value and no
// resolved effective value — it states the consequence of leaving it blank, so
// the field never reads as "missing". Choice fields are skipped: their blank
// option tile (e.g. "Solid", "(none)") already shows the empty state.
func emptyHint(f Field) string {
	switch f.Path {
	case "offset.wx", "offset.wy", "offset.wz":
		return "0" // no manual nudge
	case "stack.count":
		return "1" // no replication
	case "stack.gap", "place.gap", "layout.gap", "layout.padding", "layout.cols":
		return "auto"
	case "geom.w", "geom.d", "geom.h", "geom.sides":
		return "" // size has shape-defaults not surfaced here; leave blank
	}
	switch f.Type {
	case "color":
		return "none"
	case "number":
		return "none" // an effect amount left at 0 is off
	case "text":
		if strings.HasPrefix(f.Path, "place.") {
			return "none"
		}
		return "" // label / preset / family — optional content, blank is self-evident
	}
	return ""
}

func formLayoutContainer(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "group", "boundary", "composite":
		return true
	}
	return false
}

// NodeSchema is shape-aware AND ordered as a hierarchy: Content → Size →
// Position → Layout → Fill → Gradients → Border → Label → Effects. Primary
// groups (Content/Size/Fill/Label) open; the rest collapse by default. The
// colour/face sections depend on what the shape can render, so users never
// tune a knob that does nothing.
func NodeSchema(shape string) []Field {
	class := ShapeClass(shape)
	isCloud := strings.EqualFold(strings.TrimSpace(shape), "cloud")
	var f []Field

	// ===== Tab: Shape & Size =====
	f = append(f, sect("ShapeSize", "",
		Field{Path: "shape", Label: "Shape", Desc: "Geometric form of the node", Type: "choice", Options: ShapeOptions()},
		Field{Path: "preset", Label: "Style preset", Desc: "Named style from theme.presets", Type: "text"},
	)...)
	f = append(f, sect("ShapeSize", "Size",
		Field{Path: "geom.w", Label: "Width", Type: "number", Unit: "px", Inline: true},
		Field{Path: "geom.d", Label: "Depth", Type: "number", Unit: "px", Inline: true},
		Field{Path: "geom.h", Label: "Height", Type: "number", Unit: "px", Inline: true},
	)...)

	// ===== Tab: Icon & Text =====
	// Label text lives with its typography in one card; icon is its own card.
	f = append(f, sect("IconText", "Typography",
		Field{Path: "label", Label: "Label text", Desc: "Text rendered on the node", Type: "text"},
		Field{Path: "style.text.color", Label: "Color", Type: "color", Inline: true},
		Field{Path: "style.text.size", Label: "Font size", Type: "number", Unit: "px", Inline: true},
		Field{Path: "style.text.weight", Label: "Weight", Type: "choice", Options: weightOpts, Inline: true},
		Field{Path: "style.text.family", Label: "Font family", Type: "text"},
		Field{Path: "style.text.orient", Label: "Placement", Desc: "On the face, or flat below", Type: "choice", Control: "segmented", Options: []string{"", "iso", "screen"}},
	)...)
	if style.BoxFamilyShape(shape) {
		f = append(f, sect("IconText", "Structured content", Field{Path: "content.header", Label: "Content heading", Desc: "Overrides the node label when set", Type: "text"}, Field{Path: "content.layout", Label: "Content layout", Desc: "Automatic for design; faces preserves legacy side rows", Type: "choice", Options: []string{"", "panel", "faces"}})...)
	}
	if !isCloud {
		f = append(f, sect("IconText", "Icon",
			Field{Path: "icon", Label: "Icon", Desc: "iso ref, image URL, or a local file", Type: "icon"},
			Field{Path: "@iconColor", Label: "Icon color", Desc: "Tint for iso:// glyph/logo icons", Type: "color", Inline: true},
		)...)
	}

	// ===== Tabs: Fill + Border (shape-class dependent) =====
	switch class {
	case "outline": // boundary
		f = append(f, sect("Border", "",
			Field{Path: "style.stroke.color", Label: "Color", Desc: "Outline color (CSS color)", Type: "color", Inline: true},
			Field{Path: "style.stroke.width", Label: "Width", Type: "number", Unit: "px", Inline: true},
			Field{Path: "style.stroke.dash", Label: "Style", Type: "choice", Options: dashOpts, Inline: true},
		)...)
	case "text":
		// label IS the element; styled in Icon & Text
	case "fill": // circle / cloud / person
		f = append(f, sect("Fill", "",
			Field{Path: "style.palette.top", Label: "Fill color", Desc: "Surface fill (CSS color)", Type: "color"},
		)...)
		f = append(f, sect("Border", "",
			Field{Path: "style.stroke.color", Label: "Color", Type: "color", Inline: true},
			Field{Path: "style.stroke.width", Label: "Width", Type: "number", Unit: "px", Inline: true},
			Field{Path: "style.stroke.dash", Label: "Style", Type: "choice", Options: dashOpts, Inline: true},
		)...)
	default: // faces — one card per visible face, in the Fill tab
		f = append(f, faceFill("Top face", "style.palette.top", "style.palette.topGradient.to", "style.palette.topGradient.dir")...)
		f = append(f, faceFill("Left face", "style.palette.left", "style.palette.leftGradient.to", "style.palette.leftGradient.dir")...)
		f = append(f, faceFill("Right face", "style.palette.right", "style.palette.rightGradient.to", "style.palette.rightGradient.dir")...)
		f = append(f, sect("Fill", "",
			Field{Path: "style.effects.faceSplit", Label: "Split left / right faces", Desc: "Shade the two side faces independently (needs corner radius)", Type: "bool", ShowWhen: "style.effects.cornerRadius"},
		)...)
		f = append(f, sect("Border", "",
			Field{Path: "style.stroke.color", Label: "Color", Type: "color", Inline: true},
			Field{Path: "style.stroke.width", Label: "Width", Type: "number", Unit: "px", Inline: true},
			Field{Path: "style.stroke.dash", Label: "Style", Type: "choice", Options: dashOpts, Inline: true},
			Field{Path: "style.effects.cornerRadius", Label: "Corner radius", Desc: "Rounds the vertical edges", Type: "number", Control: "slider", Unit: "px", Min: 0, Max: 40, Step: 1, Inline: true},
		)...)
	}

	// ===== Tab: Effects (shadow & texture) =====
	if class == "faces" || class == "fill" {
		f = append(f, sect("Effects", "Light & blur",
			Field{Path: "style.effects.opacity", Label: "Opacity", Type: "number", Control: "slider", Min: 0, Max: 1, Step: 0.05, Inline: true},
			Field{Path: "style.effects.blur", Label: "Blur", Desc: "Fog / ghost", Type: "number", Control: "slider", Unit: "px", Min: 0, Max: 20, Step: 1, Inline: true},
		)...)
		f = append(f, sectc("Effects", "Drop shadow",
			Field{Path: "style.effects.dropShadow.color", Label: "Color", Desc: "Drop shadow under the silhouette", Type: "color", Inline: true},
			Field{Path: "style.effects.dropShadow.dx", Label: "X", Type: "number", Unit: "px", ShowWhen: "style.effects.dropShadow.color", Inline: true},
			Field{Path: "style.effects.dropShadow.dy", Label: "Y", Type: "number", Unit: "px", ShowWhen: "style.effects.dropShadow.color", Inline: true},
			Field{Path: "style.effects.dropShadow.blur", Label: "Blur", Type: "number", Unit: "px", ShowWhen: "style.effects.dropShadow.color", Inline: true},
		)...)
		f = append(f, sectc("Effects", "Glow",
			Field{Path: "style.effects.backglow.color", Label: "Color", Desc: "Soft halo behind the part", Type: "color", Inline: true},
			Field{Path: "style.effects.backglow.radius", Label: "Radius", Type: "number", Unit: "px", ShowWhen: "style.effects.backglow.color", Inline: true},
			Field{Path: "style.effects.backglow.opacity", Label: "Opacity", Type: "number", Control: "slider", Min: 0, Max: 1, Step: 0.05, ShowWhen: "style.effects.backglow.color", Inline: true},
		)...)
		f = append(f, sectc("Effects", "Texture",
			Field{Path: "style.effects.pattern.kind", Label: "Texture", Desc: "Top-face texture", Type: "choice", Options: []string{"", "hatch", "dots", "grid"}, Inline: true},
			Field{Path: "style.effects.pattern.color", Label: "Color", Type: "color", ShowWhen: "style.effects.pattern.kind", Inline: true},
			Field{Path: "style.effects.pattern.spacing", Label: "Spacing", Type: "number", Unit: "px", ShowWhen: "style.effects.pattern.kind", Inline: true},
			Field{Path: "style.effects.pattern.angle", Label: "Angle", Desc: "Degrees (hatch)", Type: "number", Unit: "deg", ShowWhen: "style.effects.pattern.kind", Inline: true},
		)...)
	}

	// ===== Tab: Position =====
	f = append(f, sect("Position", "Relative placement",
		Field{Path: "place.rightOf", Label: "Right of", Desc: "Sibling id to sit to the right of", Type: "text", Inline: true},
		Field{Path: "place.leftOf", Label: "Left of", Type: "text", Inline: true},
		Field{Path: "place.above", Label: "Above", Type: "text", Inline: true},
		Field{Path: "place.behind", Label: "Behind", Type: "text", Inline: true},
		Field{Path: "place.inFrontOf", Label: "In front of", Type: "text", Inline: true},
		Field{Path: "place.gap", Label: "Gap", Desc: "Gap in cells", Type: "number", Inline: true},
	)...)
	f = append(f, sectc("Position", "Precise offset",
		Field{Path: "offset.wx", Label: "X", Desc: "World-space fine-tune", Type: "number", Inline: true},
		Field{Path: "offset.wy", Label: "Y", Type: "number", Inline: true},
		Field{Path: "offset.wz", Label: "Z lift", Desc: "Lift off the ground plane", Type: "number", Inline: true},
	)...)
	f = append(f, sectc("Position", "Repeat",
		Field{Path: "stack.count", Label: "Copies", Desc: "Replica layers (1 = none)", Type: "number", Inline: true},
		Field{Path: "stack.gap", Label: "Gap", Desc: "Z-step between replicas", Type: "number", Inline: true},
	)...)

	// ===== Tab: Layout (containers only) =====
	if formLayoutContainer(shape) {
		f = append(f, sect("Layout", "",
			Field{Path: "layout.mode", Label: "Mode", Desc: "Auto-arrange children", Type: "choice", Options: []string{"", "row", "column", "grid", "ring", "auto"}},
			Field{Path: "layout.gap", Label: "Child gap", Desc: "Spacing between children, cells", Type: "number", ShowWhen: "layout.mode", Inline: true},
			Field{Path: "layout.cols", Label: "Columns", Desc: "Grid mode only", Type: "number", ShowWhen: "layout.mode=grid", Inline: true},
			Field{Path: "layout.padding", Label: "Padding", Desc: "Inner margin, cells", Type: "number", ShowWhen: "layout.mode", Inline: true},
			Field{Path: "layout.align", Label: "Align", Desc: "Cross-axis alignment", Type: "choice", Options: alignOpts, ShowWhen: "layout.mode", Inline: true},
		)...)
	}

	// Tab order.
	nodeGroupOrder := map[string]int{
		"ShapeSize": 0, "IconText": 1, "Fill": 2, "Border": 3,
		"Effects": 4, "Position": 5, "Layout": 6,
	}
	sort.SliceStable(f, func(i, j int) bool {
		return nodeGroupOrder[f[i].Group] < nodeGroupOrder[f[j].Group]
	})
	return f
}

func canvasSchema() []Field {
	out := grp("Background", false,
		Field{Path: "background", Label: "Fill color", Desc: "Canvas fill behind the diagram (CSS color)", Type: "color"},
		Field{Path: "grid", Label: "Grid pattern", Desc: "Background texture", Type: "choice", Options: []string{"none", "iso", "dots", "hatch", "solid"}},
		Field{Path: "gridColor", Label: "Grid color", Desc: "Grid/texture line color (CSS color)", Type: "color"},
		Field{Path: "gridStep", Label: "Grid step", Desc: "Grid cell size in world units (blank = default)", Type: "number"},
	)
	out = append(out, grp("Layout", false,
		Field{Path: "iconMode", Label: "Service icons", Desc: "Show icons in plan view and choose their appearance on isometric tiles", Type: "choice", Options: []string{"", "face", "upright", "floating"}},
		Field{Path: "routing", Label: "Route coordination", Desc: "Optional bounded congestion negotiation; empty keeps existing routing", Type: "choice", Options: []string{"", "negotiated"}},
		Field{Path: "padding", Label: "Padding", Desc: "Outer breathing margin around the scene, px", Type: "number"},
	)...)
	return out
}

func edgeSchema() []Field {
	// Two tabs only — an edge has little to configure, so cards (not tabs) carry
	// the second level. Connection = who + how it routes; Style = how it looks.
	out := sect("Connection", "Endpoints",
		Field{Path: "from", Label: "From", Desc: "Source node", Type: "choice", Control: "select", Inline: true},
		Field{Path: "to", Label: "To", Desc: "Target node", Type: "choice", Control: "select", Inline: true},
	)
	out = append(out, sect("Connection", "Routing",
		Field{Path: "routing", Label: "Routing", Desc: "Path style between endpoints", Type: "choice", Options: []string{"orthogonal", "straight", "bezier"}},
		Field{Path: "arrow", Label: "Arrowhead", Desc: "Marker at the target end", Type: "choice", Options: []string{"none", "triangle"}, Inline: true},
		Field{Path: "elbow", Label: "Elbow bias", Desc: "Turn order (right-angle routes only)", Type: "choice", Options: []string{"", "xFirst", "yFirst"}, Inline: true, ShowWhen: "routing=orthogonal"},
	)...)
	out = append(out, sect("Style", "Stroke",
		Field{Path: "stroke.color", Label: "Color", Desc: "Stroke color (CSS color)", Type: "color", Inline: true},
		Field{Path: "stroke.width", Label: "Width", Type: "number", Control: "slider", Unit: "px", Min: 0, Max: 12, Step: 0.5, Inline: true},
		Field{Path: "stroke.dash", Label: "Style", Desc: "Solid, dashed, or dotted", Type: "choice", Options: dashOpts},
	)...)
	out = append(out, sectc("Style", "Gradient",
		Field{Path: "stroke.gradient.to", Label: "Gradient to", Desc: "Optional; fades from the stroke color to this", Type: "color", Inline: true},
	)...)
	out = append(out, sectc("Style", "Text",
		Field{Path: "label", Label: "Text", Desc: "Text rendered mid-route", Type: "text"},
		Field{Path: "labelColor", Label: "Text color", Type: "color", Inline: true},
		Field{Path: "labelBg", Label: "Background", Type: "color", Inline: true},
		Field{Path: "labelFontSize", Label: "Font size", Type: "number", Unit: "px", Inline: true},
		Field{Path: "labelFontFamily", Label: "Font family", Desc: "Source Sans Pro embeds the font and measures the complete label", Type: "text"},
		Field{Path: "labelFontWeight", Label: "Font weight", Type: "choice", Options: []string{"", "400", "600", "700"}, Inline: true},
	)...)
	return out
}

// reusable option sets for choice fields.
var (
	dashOpts   = []string{"", "6 4", "1 5"} // solid | dashed | dotted
	weightOpts = []string{"", "400", "500", "600", "700", "800"}
	dirOpts    = []string{"", "down", "up", "left", "right", "diag"}
	alignOpts  = []string{"", "start", "center", "end"}
)
