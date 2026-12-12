package editing

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/d2input"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/style"
	"github.com/NexusFox88/iso-topology/iso25d"
	"github.com/NexusFox88/iso-topology/yamledit"
	yaml "gopkg.in/yaml.v3"
)

// Fields reads authored and effective values into the schema for a node, edge,
// or canvas. It does not change source text or resolved scene state.
func Fields(format string, src []byte, kind, id string, ci int) ([]Field, error) {
	return fieldsWithDocument(format, src, kind, id, ci, nil)
}

func fieldsWithDocument(format string, src []byte, kind, id string, ci int, resolved *model.Document) ([]Field, error) {
	var root map[string]interface{}
	if err := yaml.Unmarshal(src, &root); err != nil {
		return nil, fmt.Errorf("parse source: %w", err)
	}
	var subtree map[string]interface{}
	var fields []Field
	switch kind {
	case "node":
		subtree = yamledit.FindNodeMap(root, id)
		shape, _ := subtree["shape"].(string) // nil subtree → "" → face schema; guarded below
		fields = NodeSchema(shape)
		if appearance, ok := subtree["appearance"].(map[string]interface{}); ok && appearance["assembly"] != nil {
			fields = append(fields, sect("ShapeSize", "Assembly material",
				Field{Path: "appearance.assembly.label", Label: "Name placement", Type: "choice", Options: []string{"", "screen", "surface"}, Empty: "screen"},
				Field{Path: "appearance.assembly.highlights", Label: "Edge highlights", Type: "choice", Options: []string{"", "true", "false"}, Empty: "true"},
				Field{Path: "appearance.assembly.shadow", Label: "Surface shadows", Type: "choice", Options: []string{"", "true", "false"}, Empty: "true"},
				Field{Path: "appearance.assembly.finish", Label: "Finish", Type: "choice", Options: []string{"", "matte", "soft"}, Empty: "matte"},
				Field{Path: "appearance.assembly.color", Label: "Body", Type: "color", Inline: true},
				Field{Path: "appearance.assembly.accent", Label: "Accent", Type: "color", Inline: true},
			)...)
		}
	case "edge":
		conns := yamledit.FindConnectors(root)
		if ci >= 0 && ci < len(conns) {
			subtree, _ = conns[ci].(map[string]interface{})
		}
		fields = edgeSchema()
	case "canvas":
		// canvas may be absent — still show the schema so the user can add a
		// background/grid from scratch (the editor creates the block on save).
		subtree, _ = root["canvas"].(map[string]interface{})
		if subtree == nil {
			subtree = map[string]interface{}{}
		}
		fields = canvasSchema()
	default:
		return nil, fmt.Errorf("unknown kind %q (want node|edge|canvas)", kind)
	}
	if subtree == nil {
		return nil, fmt.Errorf("%s %q not found in source", kind, id)
	}
	for i := range fields {
		// "@iconColor" is synthetic — the tint lives in the icon ref suffix
		// (iso://glyph|si/<name>/RRGGBB), not a YAML key. Surface the current
		// suffix so the picker reflects the existing colour.
		if fields[i].Path == "@iconColor" {
			fields[i].Value = iconColorOf(yamledit.ReadPath(subtree, "icon"))
			continue
		}
		fields[i].Value = yamledit.ReadPath(subtree, fields[i].Path)
	}
	// For a node, fill the EFFECTIVE value of any inherited (empty) style.*
	// field by resolving the full cascade — colours, sizes, weights, radii,
	// the lot — so EVERY tab reflects what the canvas paints (shown as an
	// "inherits …" hint) rather than a blank that wrongly reads as "unset".
	if kind == "node" {
		doc := resolved
		var err error
		if doc == nil {
			doc, err = input.LoadInput(context.Background(), format, src, d2input.LayoutDagre)
		}
		if err == nil {
			if eff := style.ResolvePartStyle(doc, id); eff != nil {
				shape := yamledit.ReadPath(subtree, "shape")
				for i := range fields {
					if fields[i].Value != "" || !strings.HasPrefix(fields[i].Path, "style.") {
						continue
					}
					fields[i].Eff = effValue(eff, fields[i].Path)
					// An unset solid face on a box-family part is NOT blank on the
					// canvas — the renderer paints iso25d.DefaultIsoBox's fill. Surface
					// that so the swatch matches the canvas instead of reading "unset".
					if fields[i].Eff == "" && style.BoxFamilyShape(shape) {
						fields[i].Eff = defaultFaceEff(fields[i].Path)
					}
				}
			}
			// Auto-sized containers (a group with no authored geom.w/d) get their
			// SOLVER-COMPUTED size as the hint, so empty W/D reads as "auto 380",
			// not "missing". Height too, when defaulted.
			if gw, gd, gh, okg := layout.ResolvePartGeom(doc, id); okg {
				for i := range fields {
					if fields[i].Value != "" {
						continue
					}
					switch fields[i].Path {
					case "geom.w":
						fields[i].Eff = fstrv(gw)
					case "geom.d":
						fields[i].Eff = fstrv(gd)
					case "geom.h":
						fields[i].Eff = fstrv(gh)
					}
				}
			}
		}
	}
	// Edges have no style cascade, but the renderer draws every connector with
	// active DEFAULTS when unset — a grey orthogonal line. Surface those so an
	// empty routing/stroke reads as "default orthogonal", not "missing".
	// (Keep in sync with the connector defaults in render/connectors.go.)
	if kind == "edge" {
		edgeDefaults := map[string]string{
			"routing":      "orthogonal",
			"arrow":        "none",
			"stroke.color": "#7A8390",
			"stroke.width": "1.4",
		}
		for i := range fields {
			if fields[i].Value != "" {
				continue
			}
			if d, ok := edgeDefaults[fields[i].Path]; ok {
				fields[i].Eff = d
			}
		}
	}
	// Final pass: any field still with no value AND no effective hint gets a
	// muted "what blank means" placeholder, so nothing is a mystery blank box.
	for i := range fields {
		if fields[i].Value == "" && fields[i].Eff == "" {
			fields[i].Empty = emptyHint(fields[i])
		}
	}
	return fields, nil
}

// fstr renders an optional float (nil → ""); fstrv renders a plain float,
// treating 0 as unset so a default-zero knob doesn't show a noisy "inherits 0".
func fstr(p *float64) string {
	if p == nil {
		return ""
	}
	return strconv.FormatFloat(*p, 'f', -1, 64)
}

func fstrv(v float64) string {
	if v == 0 {
		return ""
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// fnum formats a float INCLUDING zero — used for the parameters of an effect
// that is already present (e.g. a drop shadow's dx:0), where 0 is a real value
// to show, not "unset". Dropping it would leave a half-filled effect.
func fnum(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// defaultFaceEff returns the built-in fill the box family paints for an unset
// solid palette face (from iso25d.DefaultIsoBox), so the editor's swatch matches
// what the canvas actually shows instead of a grey "unset".
func defaultFaceEff(path string) string {
	d := iso25d.DefaultIsoBox()
	switch path {
	case "style.palette.top":
		return d.TopFill
	case "style.palette.left":
		return d.LeftFill
	case "style.palette.right":
		return d.RightFill
	}
	return ""
}

func effValue(st *model.Style, path string) string {
	if st == nil {
		return ""
	}
	switch path {
	// ── palette (solid; gradient flattens to its start colour) ──
	case "style.palette.top":
		if st.Palette != nil {
			if g := st.Palette.TopGradient; g != nil {
				return g.From
			}
			return st.Palette.Top
		}
	case "style.palette.left":
		if st.Palette != nil {
			if g := st.Palette.LeftGradient; g != nil {
				return g.From
			}
			return st.Palette.Left
		}
	case "style.palette.right":
		if st.Palette != nil {
			if g := st.Palette.RightGradient; g != nil {
				return g.From
			}
			return st.Palette.Right
		}
	case "style.palette.topGradient.from":
		if st.Palette != nil && st.Palette.TopGradient != nil {
			return st.Palette.TopGradient.From
		}
	case "style.palette.topGradient.to":
		if st.Palette != nil && st.Palette.TopGradient != nil {
			return st.Palette.TopGradient.To
		}
	case "style.palette.topGradient.dir":
		if st.Palette != nil && st.Palette.TopGradient != nil {
			return st.Palette.TopGradient.Dir
		}
	case "style.palette.leftGradient.from":
		if st.Palette != nil && st.Palette.LeftGradient != nil {
			return st.Palette.LeftGradient.From
		}
	case "style.palette.leftGradient.to":
		if st.Palette != nil && st.Palette.LeftGradient != nil {
			return st.Palette.LeftGradient.To
		}
	case "style.palette.leftGradient.dir":
		if st.Palette != nil && st.Palette.LeftGradient != nil {
			return st.Palette.LeftGradient.Dir
		}
	case "style.palette.rightGradient.from":
		if st.Palette != nil && st.Palette.RightGradient != nil {
			return st.Palette.RightGradient.From
		}
	case "style.palette.rightGradient.to":
		if st.Palette != nil && st.Palette.RightGradient != nil {
			return st.Palette.RightGradient.To
		}
	case "style.palette.rightGradient.dir":
		if st.Palette != nil && st.Palette.RightGradient != nil {
			return st.Palette.RightGradient.Dir
		}
	// ── stroke ──
	case "style.stroke.color":
		if st.Stroke != nil {
			return st.Stroke.Color
		}
	case "style.stroke.width":
		if st.Stroke != nil {
			return fstr(st.Stroke.Width)
		}
	case "style.stroke.dash":
		if st.Stroke != nil {
			return st.Stroke.Dash
		}
	// ── text ──
	case "style.text.color":
		if st.Text != nil {
			return st.Text.Color
		}
	case "style.text.size":
		if st.Text != nil {
			return fstr(st.Text.Size)
		}
	case "style.text.weight":
		if st.Text != nil {
			return st.Text.Weight
		}
	case "style.text.family":
		if st.Text != nil {
			return st.Text.Family
		}
	case "style.text.orient":
		if st.Text != nil && st.Text.Orient != "" {
			return st.Text.Orient
		}
		return "iso" // render default: label sits on the iso top face
	// ── effects ──
	case "style.effects.opacity":
		if st.Effects != nil && st.Effects.Opacity != nil {
			return fstr(st.Effects.Opacity)
		}
		return "1" // render default: fully opaque
	case "style.effects.blur":
		if st.Effects != nil {
			return fstr(st.Effects.Blur)
		}
	case "style.effects.cornerRadius":
		if st.Effects != nil {
			return fstr(st.Effects.CornerRadius)
		}
	case "style.effects.dropShadow.color":
		if st.Effects != nil && st.Effects.DropShadow != nil {
			return st.Effects.DropShadow.Color
		}
	case "style.effects.dropShadow.dx":
		if st.Effects != nil && st.Effects.DropShadow != nil {
			return fnum(st.Effects.DropShadow.Dx)
		}
	case "style.effects.dropShadow.dy":
		if st.Effects != nil && st.Effects.DropShadow != nil {
			return fnum(st.Effects.DropShadow.Dy)
		}
	case "style.effects.dropShadow.blur":
		if st.Effects != nil && st.Effects.DropShadow != nil {
			return fnum(st.Effects.DropShadow.Blur)
		}
	case "style.effects.backglow.color":
		if st.Effects != nil && st.Effects.Backglow != nil {
			return st.Effects.Backglow.Color
		}
	case "style.effects.backglow.radius":
		if st.Effects != nil && st.Effects.Backglow != nil {
			return fnum(st.Effects.Backglow.Radius)
		}
	case "style.effects.backglow.opacity":
		if st.Effects != nil && st.Effects.Backglow != nil {
			return fnum(st.Effects.Backglow.Opacity)
		}
	case "style.effects.pattern.kind":
		if st.Effects != nil && st.Effects.Pattern != nil {
			return st.Effects.Pattern.Kind
		}
	case "style.effects.pattern.color":
		if st.Effects != nil && st.Effects.Pattern != nil {
			return st.Effects.Pattern.Color
		}
	case "style.effects.pattern.spacing":
		if st.Effects != nil && st.Effects.Pattern != nil {
			return fnum(st.Effects.Pattern.Spacing)
		}
	case "style.effects.pattern.angle":
		if st.Effects != nil && st.Effects.Pattern != nil {
			return fnum(st.Effects.Pattern.Angle)
		}
	}
	return ""
}

// spliceIconColor folds a tint into an icon ref: only iso glyph/logo refs
// carry a "/RRGGBB" (or "/light") colour suffix, so it returns "" for URLs,
// data URIs, local paths and brand aliases (nothing to tint). A blank hex
// strips the suffix, reverting to the icon's default ink.
func spliceIconColor(icon, hex string) string {
	icon = strings.TrimSpace(icon)
	if !strings.HasPrefix(icon, "iso://glyph/") && !strings.HasPrefix(icon, "iso://si/") {
		return ""
	}
	base := icon
	if i := strings.LastIndex(base, "/"); i > len("iso://") {
		if suf := base[i+1:]; suf == "light" || isHex6(suf) {
			base = base[:i]
		}
	}
	hex = strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if hex == "" {
		return base
	}
	return base + "/" + strings.ToUpper(hex)
}

// iconColorOf returns the "#RRGGBB" tint currently encoded in an icon ref,
// or "" if the ref has no hex colour suffix.
func iconColorOf(icon string) string {
	icon = strings.TrimSpace(icon)
	if i := strings.LastIndex(icon, "/"); i > len("iso://") {
		if suf := icon[i+1:]; isHex6(suf) {
			return "#" + strings.ToUpper(suf)
		}
	}
	return ""
}

func isHex6(s string) bool {
	if len(s) != 6 {
		return false
	}
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}
