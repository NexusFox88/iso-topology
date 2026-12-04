package style

import (
	"fmt"
	"sort"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/themes"
	yaml "gopkg.in/yaml.v3"
)

// Built-in named themes — the gallery looks distilled into reusable design
// systems. A scene opts in with `theme: { use: <name> }` (or the CLI's
// --theme flag) and gets a complete role system (hero / tray / chip), text
// defaults, sizing rhythm, and — when the doc declares no canvas — the
// matching canvas. Everything the user's own theme block sets overrides the
// built-in, so `use:` is a base layer, never a straitjacket.
var themeFS = themes.Files

// themeFile is the on-disk shape of a built-in theme: the theme proper plus
// the canvas that completes the look (used only when the doc has none).
type themeFile struct {
	Description string        `yaml:"description"`
	Canvas      *model.Canvas `yaml:"canvas"`
	Theme       *model.Theme  `yaml:"theme"`
}

// RoleNames are the semantic slots themes style. Kept deliberately small:
//
//	hero — the focal element the diagram is about (one per scene)
//	tray — a category container (group/boundary) holding related parts
//	chip — a compact member tile inside a tray (logo/label card)
var RoleNames = []string{"hero", "tray", "chip"}

// RoleNamesSource points at the public variable once the facade is initialized.
// This indirection preserves assignment to isotopo.RoleNames, not just edits to
// its backing array. It is bound once during package initialization.
var RoleNamesSource = &RoleNames

var BuiltinThemes = loadBuiltinThemes()

func loadBuiltinThemes() map[string]*themeFile {
	out := map[string]*themeFile{}
	entries, err := themeFS.ReadDir(".")
	if err != nil {
		panic(fmt.Sprintf("isotopo: embedded themes unreadable: %v", err))
	}
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), ".yaml")
		data, err := themeFS.ReadFile(e.Name())
		if err != nil {
			panic(fmt.Sprintf("isotopo: embedded theme %s unreadable: %v", name, err))
		}
		tf := &themeFile{}
		if err := yaml.Unmarshal(data, tf); err != nil {
			panic(fmt.Sprintf("isotopo: embedded theme %s does not parse: %v", name, err))
		}
		out[name] = tf
	}
	return out
}

// ThemeNames lists the built-in themes, sorted, for capabilities/docs/agents.
func ThemeNames() []string {
	names := make([]string, 0, len(BuiltinThemes))
	for n := range BuiltinThemes {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// ThemeDescription returns the one-line description of a built-in theme.
func ThemeDescription(name string) string {
	if tf, ok := BuiltinThemes[name]; ok {
		return tf.Description
	}
	return ""
}

// ResolveThemeUse layers the named built-in theme UNDER the document's own
// theme block and fills the canvas when the doc declares none. Runs at parse
// time so every consumer (render, validate, evaluate, edit ops) sees the same
// resolved document. An unknown name is left in place — Validate reports it
// with a did-you-mean, and the scene renders unthemed rather than failing.
func ResolveThemeUse(doc *model.Document) {
	if doc == nil || doc.Theme == nil || doc.Theme.Use == "" {
		return
	}
	tf, ok := BuiltinThemes[doc.Theme.Use]
	if !ok {
		return // surfaced by Validate
	}
	doc.Theme = mergeThemes(tf.Theme, doc.Theme)
	if doc.Canvas == nil && tf.Canvas != nil {
		cv := *tf.Canvas
		doc.Canvas = &cv
	}
}

// mergeThemes layers `over` (the user's theme) on top of `base` (the named
// built-in): style fields merge with user-wins precedence, maps merge per key
// with user entries winning. Use is preserved so Validate/agents can still
// see which base was requested (idempotent: re-merging is a no-op because the
// merged theme already contains the base).
func mergeThemes(base, over *model.Theme) *model.Theme {
	if base == nil {
		return over
	}
	if over == nil {
		cp := *base
		return &cp
	}
	out := &model.Theme{Use: over.Use}
	if m := MergeStyle(&base.Style, &over.Style); m != nil {
		out.Style = *m
	}
	out.Shapes = mergeStyleMap(base.Shapes, over.Shapes)
	out.Presets = mergeStyleMap(base.Presets, over.Presets)
	out.Roles = mergeStyleMap(base.Roles, over.Roles)
	out.RoleGeoms = mergeGeomMap(base.RoleGeoms, over.RoleGeoms)
	out.ShapeGeoms = mergeGeomMap(base.ShapeGeoms, over.ShapeGeoms)
	return out
}

func mergeStyleMap(base, over map[string]*model.Style) map[string]*model.Style {
	if base == nil && over == nil {
		return nil
	}
	out := map[string]*model.Style{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range over {
		if prev, ok := out[k]; ok {
			out[k] = MergeStyle(prev, v)
			continue
		}
		out[k] = v
	}
	return out
}

func mergeGeomMap(base, over map[string]*model.Geom) map[string]*model.Geom {
	if base == nil && over == nil {
		return nil
	}
	out := map[string]*model.Geom{}
	for k, v := range base {
		out[k] = v
	}
	for k, v := range over {
		out[k] = v
	}
	return out
}

// ApplyRoleDefaults materialises what a role implies, at parse time, so
// layout, validation, and rendering all see the same document:
//
//   - shape: a role-carrying part needs no `shape:` — hero/chip default to
//     rectangle, tray to group — so a topology can be pure ids+roles+labels;
//   - geom: the theme's sizing rhythm (theme.roleGeoms) fills parts that
//     declare no geometry of their own — authored geometry is never touched;
//   - icon ink: a built-in icon with no color suffix is invisible on a dark
//     top face (the exact rule VisualContrastIssues warns about); role parts
//     opt into the design system, so the suffix is added for them
//     automatically and the same topology re-skins across light and dark
//     themes without editing every icon reference.
func ApplyRoleDefaults(doc *model.Document) {
	if doc == nil || doc.Theme == nil {
		return
	}
	theme := doc.Theme
	geometry := func(shape, role string, authored *model.Geom) *model.Geom {
		if authored != nil || model.IsContainerShape(shape) || shape == "composite" {
			return authored
		}
		g := theme.RoleGeoms[role]
		if g == nil {
			g = theme.ShapeGeoms[shape]
		}
		if g == nil {
			return nil
		}
		cp := *g
		if g.Params != nil {
			// Each node owns its parameter map; editing one node must not
			// restyle every sibling through the shared theme definition.
			cp.Params = make(map[string]any, len(g.Params))
			for key, value := range g.Params {
				cp.Params[key] = cloneThemeParam(value)
			}
		}
		return &cp
	}
	canInfer := theme.Roles["chip"] != nil && theme.Roles["tray"] != nil
	var walk func(parts []*model.CompositePart)
	walk = func(parts []*model.CompositePart) {
		for _, p := range parts {
			if p == nil {
				continue
			}
			// Role inference: a part with NO authored styling (no role, no
			// preset, no hand-written style) under a role-carrying theme is
			// better served by the design system than by engine defaults —
			// containers read as trays, leaves as chips. Translator-generated
			// styles (the .d2 path fabricates fill/stroke for every shape)
			// count as unstyled and are displaced, so `--theme` restyles a
			// plain d2 graph completely; any authored style still wins.
			if canInfer && p.Role == "" && p.Preset == "" && (p.Style == nil || (*model.CompositePartStyleGenerated(p))) {
				p.Style = nil
				(*model.CompositePartStyleGenerated(p)) = false
				if model.IsContainerShape(p.Shape) {
					p.Role = "tray"
				} else {
					p.Role = "chip"
				}
			}
			if p.Role != "" {
				if p.Shape == "" {
					if p.Role == "tray" {
						p.Shape = "group"
					} else {
						p.Shape = "rectangle"
					}
				}
				// Group captions are injected by the lowering pass from the part's
				// RAW style (it has no theme access), so a container role's text
				// color must be materialised onto the part for the caption to
				// match the theme (default blue-grey captions on a paper theme —
				// caught by the verification matrix).
				if model.IsContainerShape(p.Shape) {
					if rs := theme.Roles[p.Role]; rs != nil && rs.Text != nil && rs.Text.Color != "" {
						if p.Style == nil {
							p.Style = &model.Style{}
						}
						if p.Style.Text == nil {
							p.Style.Text = &model.Text{}
						}
						if p.Style.Text.Color == "" {
							p.Style.Text.Color = rs.Text.Color
						}
					}
				}
				if p.Icon != "" && builtinIconNoSuffix(p.Icon) {
					eff := ResolveStyleWithRole(theme, p.Shape, p.Role, p.Preset, p.Style)
					if lum, ok := LumOf(TopFillColor(eff)); ok && lum < 0.18 {
						p.Icon += "/light"
					}
				}
			}
			if p.Geom == nil {
				p.Geom = geometry(p.Shape, p.Role, nil)
				if p.Geom != nil && theme.RoleGeoms[p.Role] == nil {
					growFamilyGeometry(&model.Node{Shape: p.Shape, Geom: p.Geom, Style: p.Style, Role: p.Role, Preset: p.Preset, Label: p.Label, Icon: p.Icon, Content: p.Content}, theme)
				}
			}
			walk(p.Parts)
		}
	}
	for _, n := range doc.Nodes {
		if n != nil {
			if len(theme.ShapeGeoms) > 0 && n.Geom == nil {
				n.Geom = geometry(n.Shape, n.Role, nil)
				if n.Geom != nil && theme.RoleGeoms[n.Role] == nil {
					growFamilyGeometry(n, theme)
				}
			}
			walk(n.Parts)
		}
	}
}

// builtinIconNoSuffix reports whether the icon is an iso:// builtin carrying
// no explicit color — the case whose default ink disappears on dark fills.
func builtinIconNoSuffix(uri string) bool {
	isBuiltin := strings.HasPrefix(uri, "iso://glyph/") ||
		strings.HasPrefix(uri, "iso://si/") ||
		strings.HasPrefix(uri, "iso://brand/")
	if !isBuiltin {
		return false
	}
	return !strings.Contains(uri, "/light") && !IconHasColorSuffix(uri)
}

// ApplyTheme layers the named built-in theme under whatever theme the
// document already carries — the programmatic form of `theme: { use: name }`,
// used by the CLI's --theme flag (which is how a plain .d2 graph gets the
// full design system). Errors on unknown names with a did-you-mean.
func ApplyTheme(doc *model.Document, name string) error {
	if doc == nil {
		return fmt.Errorf("theme: nil document")
	}
	if _, ok := BuiltinThemes[name]; !ok {
		sugg := model.Nearest(name, ThemeNames())
		if sugg != "" {
			return fmt.Errorf("unknown theme %q (did you mean %q? available: %s)", name, sugg, strings.Join(ThemeNames(), ", "))
		}
		return fmt.Errorf("unknown theme %q (available: %s)", name, strings.Join(ThemeNames(), ", "))
	}
	if doc.Theme == nil {
		doc.Theme = &model.Theme{}
	}
	doc.Theme.Use = name
	// The flag is an explicit "give me this look": the theme owns the canvas
	// (unlike in-DSL `use:` where an authored canvas wins) and displaces
	// translator-generated edge colors so connectors take the neutral default
	// instead of d2's palette.
	doc.Canvas = nil
	for _, n := range doc.Nodes {
		if n == nil {
			continue
		}
		for _, c := range n.Connectors {
			if c != nil && (*model.ConnectorStrokeGenerated(c)) {
				c.Stroke = nil
				(*model.ConnectorStrokeGenerated(c)) = false
			}
		}
	}
	ResolveThemeUse(doc)
	ApplyRoleDefaults(doc)
	return nil
}

// Parameters decoded from YAML/JSON may contain nested collections. Geometry
// defaults belong to the theme; each materialized node owns its copy.
func cloneThemeParam(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, value := range x {
			out[k] = cloneThemeParam(value)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, value := range x {
			out[i] = cloneThemeParam(value)
		}
		return out
	default:
		return v
	}
}
