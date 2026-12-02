package style

// effValue maps ANY style.* dotted path to its resolved value in a merged
// Style — colours, numbers, weights, dirs, the lot — flattening a face gradient
// to its start colour for the solid swatch. The form shows this as the
// "inherits …" hint on inherited fields so EVERY tab reflects what the canvas
// paints, not just the colour fields. Returns "" when nothing is set.
// BoxFamilyShape reports whether a shape renders as the box / slab family —
// the shapes whose UNSET side faces fall back to iso25d.DefaultIsoBox's fills
// (rectangle and its aliases, plus the group/boundary substrates, which draw
// through the same rounded-box path). Only these get a default-face eff hint;
// cylinders, prisms, clouds, persons etc. resolve their faces differently, so a
// box-default hint would be wrong for them.
func BoxFamilyShape(shape string) bool {
	switch shape {
	case "rectangle", "square", "group", "boundary", "callout", "class", "code",
		"document", "hierarchy", "image", "package", "page", "step",
		"sql-table", "sql_table", "sequence-diagram", "sequence_diagram":
		return true
	}
	return false
}
