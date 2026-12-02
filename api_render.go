package isotopo

import (
	"strings"

	editing "github.com/MarkovWangRR/iso-topology/internal/editing"
	engine "github.com/MarkovWangRR/iso-topology/internal/engine"
	layout "github.com/MarkovWangRR/iso-topology/internal/layout"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/raster"
	render "github.com/MarkovWangRR/iso-topology/internal/render"
	style "github.com/MarkovWangRR/iso-topology/internal/style"
	"github.com/MarkovWangRR/iso-topology/iso25d"
)

// ApplyPatch applies a patch to the document in place, returning whether it hit
// a target. Patch targets match by part id or label.
func ApplyPatch(doc *Document, p Patch) bool { return editing.ApplyPatch(doc, p) }

// BgDots is part of the public iso-topology API.
const BgDots = model.BgDots

// BgGrid is part of the public iso-topology API.
const BgGrid = model.BgGrid

// BgHatch is part of the public iso-topology API.
const BgHatch = model.BgHatch

// BgSolid is part of the public iso-topology API.
const BgSolid = model.BgSolid

// BgTransparent is part of the public iso-topology API.
const BgTransparent = model.BgTransparent

// BuildInteractionModel returns the world-space geometry for every part in the
// document's composite scene, after layout resolution. Returns nil when the
// document has no composite scene.
//
// The caller should embed the result in the render-response JSON under the
// key "model" so Studio can read it without a separate round-trip.
func BuildInteractionModel(doc *Document) []PartModel { return render.BuildInteractionModel(doc) }

// BuildRenderReport assembles the report for the current scene state: R plus
// breakdown, and every label/caption occlusion located — with a padding patch
// attached to each in-group caption-ride (the value the repair loop converges
// to, so applying it is guaranteed to clear the ride).
func BuildRenderReport(doc *Document) RenderReport { return engine.BuildRenderReport(doc) }

// ConnectorBend returns the current bend of the ci-th connector on the
// document's scene (0,0 if unset). Used to accumulate edge drags.
func ConnectorBend(doc *Document, ci int) (float64, float64) {
	return layout.ConnectorBend(doc, ci)
}

// DefaultRenderOpts is part of the public iso-topology API.
func DefaultRenderOpts() *RenderOpts { return model.DefaultRenderOpts() }

// EmitBackgroundDefs is the exported version of emitBackgroundDefs.
// Callers outside this package (e.g. the `topodsl wrap` subcommand)
// use it to splice a TopoDSL-style canvas background into externally
// produced SVGs (NodeDSL composites, hand-authored diagrams, etc.).
//
// It writes <defs> entries for the chosen mode and returns the fill
// reference (an SVG paint expression — colour or "url(#...)") to use
// on the underlying full-viewBox rect.
func EmitBackgroundDefs(defs *strings.Builder, opts *RenderOpts) string {
	return render.EmitBackgroundDefs(defs, opts)
}

// Flatten lowers a Node + Theme into the flat iso25d.ConvertOpts surface
// the renderer expects. Theme is applied first, then per-shape-type
// defaults, then per-node Style merged on top (3-layer ResolveStyle).
func Flatten(n *Node, theme *Theme) (string, iso25d.ConvertOpts) { return style.Flatten(n, theme) }

// GroupHasLayout reports whether the named container arranges its children with
// a layout (so a child drag must first freeze that group).
func GroupHasLayout(doc *Document, groupID string) bool { return layout.GroupHasLayout(doc, groupID) }

// MarshalFragmentYAML serializes a per-part fragment Document to YAML
// bytes suitable for writing to disk and re-rendering standalone.
func MarshalFragmentYAML(d *Document) ([]byte, error) { return render.MarshalFragmentYAML(d) }

// NodeHTML is part of the public iso-topology API.
func NodeHTML(id string, svg string, yamlFragment string) string {
	return render.NodeHTML(id, svg, yamlFragment)
}

// NodesIndexHTML is part of the public iso-topology API.
func NodesIndexHTML(ids []string) string { return render.NodesIndexHTML(ids) }

// PartFragments returns one round-trip-able mini-Document per atomic
// part — in the same id-space as RenderParts. Each fragment is itself a
// valid isotopo Document with a single top-level node, so the user can
// drop it in a file and re-render it standalone via `isotopo render`.
// For composite scenes we lift each CompositePart up into its own Node
// (recursing into groups); for non-composite docs each top-level Node
// is its own fragment.
func PartFragments(doc *Document) map[string]*Document { return render.PartFragments(doc) }

// PartIDs returns the sorted id list of every atomic part in the
// document, matching the keys produced by RenderParts / PartFragments.
// v2 — recurses into groups so children show up in the gallery.
func PartIDs(doc *Document) []string { return render.PartIDs(doc) }

// Rasterize converts an SVG file to a PNG deterministically and WITHOUT
// cropping: the output keeps the SVG's intrinsic width/height 1:1, so what the
// image shows is exactly what the SVG says — the property that makes visual
// self-review trustworthy for agents ("look at the PNG" only works if the PNG
// cannot lie about the geometry).
//
// Rasterizer discovery, in order:
//  1. $ISOTOPO_RASTERIZER — explicit binary; invoked as `<bin> in.svg out.png`
//     (resvg-compatible convention);
//  2. resvg (faithful text + gradients — the recommended install);
//  3. ImageMagick `magick` (no -trim, full viewBox);
//  4. headless Chrome/Chromium — found via $CHROME_PATH, common binary names,
//     or a Playwright browsers dir ($PLAYWRIGHT_BROWSERS_PATH) — so machines
//     with only a browser installed still get pixels.
//
// The error on total failure enumerates every option, because "snapshot needs
// a rasterizer" with no next step is exactly the friction this exists to kill.
func Rasterize(svgPath string, pngPath string) error { return raster.Rasterize(svgPath, pngPath) }

// Render is part of the public iso-topology API.
func Render(n *Node, theme *Theme) string { return render.Render(n, theme) }

// RenderDocument renders every node in a Document and returns a map of
// node-id → SVG string. The scene node (resolved via doc.Scene()) also
// picks up the document's Canvas and Annotations layers; all other
// nodes are rendered without them.
func RenderDocument(doc *Document) map[string]string { return render.RenderDocument(doc) }

// RenderParts produces one standalone SVG per "atomic" element in the
// document — the second tier of the dsl2topo output.
//
// For composite scenes (the canonical case — both .d2 auto-layout and
// most YAML examples produce a single "scene" composite), each
// CompositePart is lifted into its own Node and rendered in isolation
// so callers can embed an individual icon independently. v2 — recurses
// into `group` parts so nested elements get their own per-part output
// too (otherwise grouping would hide individual nodes from the gallery).
//
// For non-composite documents, the top-level Nodes ARE the atomic
// elements and this delegates to RenderDocument.
func RenderParts(doc *Document) map[string]string { return render.RenderParts(doc) }

// RenderPlan emits the top-down plan SVG for a scene. A nil or empty scene
// yields "". Non-composite single nodes render as a single footprint.
func RenderPlan(n *Node, theme *Theme, canvas *Canvas, annotations []*Annotation) string {
	return render.RenderPlan(n, theme, canvas, annotations)
}

// RenderScene collects screen labels at their producer, after obstacle
// placement and at the SVG emitter's precision. Collection never changes SVG
// bytes and does not parse geometry back out of the SVG or rerun placement.
func RenderScene(doc *Document) SceneResult { return render.RenderScene(doc) }

// RenderSceneWithInteraction returns the preview and its world interaction
// model together. Plan geometry and final title placement are resolved once
// and shared; iso interaction retains its established body/content resolver.
// Each call owns its result, including the nested selection and port slices.
func RenderSceneWithInteraction(doc *Document) SceneResult {
	return render.RenderSceneWithInteraction(doc)
}

// RenderSceneWithReport shares the exact emitted screen/connector-label records with
// the report. Other report diagnostics retain their existing resolvers.
func RenderSceneWithReport(doc *Document) (SceneResult, RenderReport) {
	return engine.RenderSceneWithReport(doc)
}

// RenderSubgraph renders a preview of a SUBSET of the document's composite
// scene. ids selects what to show; each entry is one of:
//
//	"<part-id>"   — a part anywhere in the scene tree. A container part
//	                (boundary / group) brings its whole subtree along.
//	"edge:<N>"    — connector N (0-based, matching evaluate's connector
//	                index). Pulls in the connector AND both of its endpoint
//	                parts so the edge always has something to dock to.
//
// A connector is included automatically whenever BOTH its endpoints land
// inside the selection, so previewing two connected nodes shows the wire
// between them. The selection is re-laid-out on its own (auto when any
// connector is present, else a simple row) and cropped to its own bounds,
// so the result is a standalone SVG independent of the rest of the scene.
//
// err is returned for an empty selection, an unknown id, an out-of-range
// edge index, or a document with no composite scene.
func RenderSubgraph(doc *Document, ids []string) (string, error) {
	return render.RenderSubgraph(doc, ids)
}

// RenderWithCanvas is Render plus document-level canvas + annotations:
// the canvas controls the iso-aware background (ground grid / dots /
// hatch); the annotations are screen-space callouts pinned to specific
// composite parts via leader lines. Both layers are optional — passing
// nil produces exactly what Render does.
func RenderWithCanvas(n *Node, theme *Theme, canvas *Canvas, anns []*Annotation) string {
	return render.RenderWithCanvas(n, theme, canvas, anns)
}

// RenderWithRouteInfo is RenderWithCanvas plus WS-E's in-memory record of
// every rendered connector's pre-clip tracks and final submitted path/opaque body coverage (see
// ConnectorRoute in routecollect.go). The SVG string is byte-for-byte
// identical to RenderWithCanvas — collection is pure observation — so this
// is the structured replacement for regexing data-route out of the output.
// Non-composite nodes and the top-down plan projection carry no iso
// connector layer and return nil routes.
func RenderWithRouteInfo(n *Node, theme *Theme, canvas *Canvas, anns []*Annotation) (string, []ConnectorRoute) {
	return render.RenderWithRouteInfo(n, theme, canvas, anns)
}

// ResolveAllOffsets runs layout on the scene and returns every
// ROOT-level part's resolved world (wx, wy) keyed by id. Used to bake
// an auto-layout scene into explicit per-node coordinates on the first
// manual drag, so subsequent renders never re-flow.
func ResolveAllOffsets(doc *Document) map[string][3]float64 { return layout.ResolveAllOffsets(doc) }

// ResolveChildOffsets runs layout and returns the resolved offsets (relative to
// the group) of a group's DIRECT children, keyed by id — the nested analogue of
// ResolveAllOffsets, used to freeze a layout group when one of its children is
// dragged so the rest keep their spots.
func ResolveChildOffsets(doc *Document, groupID string) map[string][3]float64 {
	return layout.ResolveChildOffsets(doc, groupID)
}

// ResolvePartGeom returns the part's resolved width/depth/height AFTER layout.
// For an auto-sized container (a group with no authored geom.w/d) this is the
// size the solver computed to wrap its children — what the canvas actually
// draws — so Studio can show "auto 380" instead of a bare blank that reads as
// "missing". Returns ok=false if the part isn't found.
func ResolvePartGeom(doc *Document, id string) (float64, float64, float64, bool) {
	return layout.ResolvePartGeom(doc, id)
}

// ResolvePartOffset returns the solved parent-relative Offset, excluding the
// separately authored grid Position. Text edits can add a drag/duplicate delta
// without baking the grid or parent's transform twice. Operates on a clone.
func ResolvePartOffset(doc *Document, id string) (float64, float64, float64, bool) {
	return layout.ResolvePartOffset(doc, id)
}

// SceneIsAuto reports whether the document's scene is still under
// connector-driven auto-layout (layout: {mode: auto}). The Studio drag
// endpoint uses this to decide whether a manual move must first FREEZE
// the scene into explicit coordinates (drawio model: once the user
// takes manual control, the engine stops deciding positions).
func SceneIsAuto(doc *Document) bool { return layout.SceneIsAuto(doc) }

// SceneNeedsFreeze reports whether the engine still decides any
// root-part position — a root layout of ANY mode (auto / ring / grid /
// row / column) or any root part positioned by `place`. The Studio
// drag endpoint freezes such a scene into explicit coordinates on the
// first manual move. A scene with no root layout and no root place is
// already manual — nothing to freeze.
func SceneNeedsFreeze(doc *Document) bool { return layout.SceneNeedsFreeze(doc) }

// TopologyHTML is part of the public iso-topology API.
func TopologyHTML(svg string, sourceText string, sourceLang string, sourceFilename string) string {
	return render.TopologyHTML(svg, sourceText, sourceLang, sourceFilename)
}

// WorldDropTarget returns the id of the container that a dragged node (dragID)
// should be reparented into when dropped, based on world-space footprint
// overlap — or "" if no container qualifies (drop to scene root).
//
// Algorithm: among all containers in the model (excluding dragID and its
// subtree), find the one whose AABB overlaps the dragged node's AABB the
// most (by area). A container must overlap by at least minOverlapFrac of the
// dragged node's area to qualify, preventing accidental re-homes when a node
// merely grazes a container's edge.
//
// This replaces the pixel-based elementsFromPoint hit-test in Studio's
// containerUnder(), which failed whenever the container was smaller than the
// node or visually occluded.
func WorldDropTarget(model []PartModel, dragID string, minOverlapFrac float64) string {
	return render.WorldDropTarget(model, dragID, minOverlapFrac)
}
