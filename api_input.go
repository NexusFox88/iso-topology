package isotopo

import (
	"context"

	"github.com/NexusFox88/iso-topology/internal/d2input"
	input "github.com/NexusFox88/iso-topology/internal/input"
	style "github.com/NexusFox88/iso-topology/internal/style"
	"oss.terrastruct.com/d2/d2target"
)

// ApplyTheme layers the named built-in theme under whatever theme the
// document already carries — the programmatic form of `theme: { use: name }`,
// used by the CLI's --theme flag (which is how a plain .d2 graph gets the
// full design system). Errors on unknown names with a did-you-mean.
func ApplyTheme(doc *Document, name string) error { return style.ApplyTheme(doc, name) }

// CompileD2 runs d2's parse + compile + chosen layout on the input text
// and returns the laid-out d2target.Diagram. d2lib's internal layers
// expect a slog.Logger on the context — we attach a silent one so we
// don't dump warning stacks during normal renders.
func CompileD2(ctx context.Context, d2text string, layoutEngine LayoutEngine) (*d2target.Diagram, error) {
	return d2input.CompileD2(ctx, d2text, layoutEngine)
}

// LayoutDagre is part of the public iso-topology API.
const LayoutDagre = d2input.LayoutDagre

// LayoutELK is part of the public iso-topology API.
const LayoutELK = d2input.LayoutELK

// LoadInput parses diagram source of the given format ("yaml", "json",
// or "d2") into a Document. YAML and JSON parse directly; d2 compiles
// through the given layout engine (LayoutDagre when engine is empty)
// and translates the laid-out diagram.
func LoadInput(ctx context.Context, format string, data []byte, layoutEngine LayoutEngine) (*Document, error) {
	return input.LoadInput(ctx, format, data, layoutEngine)
}

// MergeStyle returns a new Style whose fields come from `over` when present,
// otherwise from `base`.
func MergeStyle(base *Style, over *Style) *Style { return style.MergeStyle(base, over) }

// Parse picks YAML or JSON by sniffing the leading non-whitespace byte:
// '{' or '[' → JSON, anything else → YAML.
func Parse(data []byte) (*Document, error) { return input.Parse(data) }

// ParseJSON decodes a Document from JSON bytes.
func ParseJSON(data []byte) (*Document, error) { return input.ParseJSON(data) }

// ParseYAML decodes a Document from YAML bytes.
func ParseYAML(data []byte) (*Document, error) { return input.ParseYAML(data) }

// ResolvePartStyle returns the fully-resolved style (theme → shape default →
// preset → node overrides) for the part with the given id — i.e. exactly what
// the renderer paints — or nil if no such part exists. Studio uses it to show
// the EFFECTIVE colour of a face whose colour is inherited from a preset/theme
// or expressed as a gradient, where the raw node YAML carries nothing.
func ResolvePartStyle(doc *Document, id string) *Style { return style.ResolvePartStyle(doc, id) }

// ResolveStyle applies the canonical four-layer merge for a node:
//
//	theme.Style            (document-wide defaults)
//	theme.Shapes[shape]    (per-shape-type defaults — optional)
//	theme.Presets[preset]  (named design-system preset — optional, v2.5)
//	nodeStyle              (per-node overrides — optional)
//
// Kept as the role-less form for API compatibility; parts with a semantic
// role resolve through ResolveStyleWithRole.
func ResolveStyle(theme *Theme, shape string, preset string, nodeStyle *Style) *Style {
	return style.ResolveStyle(theme, shape, preset, nodeStyle)
}

// ResolveStyleWithRole is ResolveStyle plus the semantic-role layer:
//
//	theme.Style → theme.Shapes[shape] → theme.Roles[role] → theme.Presets[preset] → nodeStyle
//
// The role sits below preset/style so `role:` supplies the theme's design-
// system look while an explicit `preset:` or `style:` still wins per part.
func ResolveStyleWithRole(theme *Theme, shape string, role string, preset string, nodeStyle *Style) *Style {
	return style.ResolveStyleWithRole(theme, shape, role, preset, nodeStyle)
}

// RoleNames are the semantic slots themes style. Kept deliberately small:
//
//	hero — the focal element the diagram is about (one per scene)
//	tray — a category container (group/boundary) holding related parts
//	chip — a compact member tile inside a tray (logo/label card)
var RoleNames = style.RoleNames

func init() { style.RoleNamesSource = &RoleNames }

// ThemeDescription returns the one-line description of a built-in theme.
func ThemeDescription(name string) string { return style.ThemeDescription(name) }

// ThemeNames lists the built-in themes, sorted, for capabilities/docs/agents.
func ThemeNames() []string { return style.ThemeNames() }

// Translate converts a laid-out d2 diagram into an isotopo Document
// whose single composite "scene" node holds all d2 shapes as parts and
// all d2 connections as connectors. The (X, Y) layout coords become
// world (wx, wy) on the z=0 plane; per-shape extrusion is picked by
// the d2ShapeCatalog height multiplier.
//
// d2 source-level containers (foo.bar or "foo: { bar; }") become iso
// `group` CompositeParts, with children listed in their `parts`.
// Connector ids reference the dot-separated d2 path so nothing in the
// connector translation needs special-casing.
func Translate(diagram *d2target.Diagram, opts *RenderOpts) *Document {
	return input.Translate(diagram, opts)
}

// ResolveModelAssets validates and binds embedded model resources in a document
// built through the Go API. Parse/ParseYAML/ParseJSON already do this. Call it
// again after changing asset references or the resource library. It performs no I/O.
func ResolveModelAssets(doc *Document) error { return input.ResolveAssets(doc) }
