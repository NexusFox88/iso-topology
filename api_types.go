package isotopo

import (
	catalog "github.com/NexusFox88/iso-topology/internal/catalog"
	"github.com/NexusFox88/iso-topology/internal/d2input"
	diagnostics "github.com/NexusFox88/iso-topology/internal/diagnostics"
	editing "github.com/NexusFox88/iso-topology/internal/editing"
	geometry "github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	quality "github.com/NexusFox88/iso-topology/internal/quality"
	render "github.com/NexusFox88/iso-topology/internal/render"
	routing "github.com/NexusFox88/iso-topology/internal/routing"
	typography "github.com/NexusFox88/iso-topology/internal/typography"
)

// AnchorPoint is one named connection point on a part's surface.
// Name matches the anchor suffix used in connector from/to (e.g. "top",
// "left", "right", "bottom"). WX/WY/WZ are world coordinates — the full
// triple is needed so the client can apply the renderer's iso projection,
// including height. The legacy box anchors do not describe every shape's
// actual surface or the renderer's resolved connector ports.
type AnchorPoint = render.AnchorPoint

// Appearance selects a portable model while preserving node semantics.
type Appearance = model.Appearance

// Annotation is a screen-space callout pinned to a composite part. It
// renders as a rounded text box (multi-line if Text contains '\n') with
// a thin leader line back to the anchor part's projected silhouette.
//
// Anchor is the id of a CompositePart inside the document's "scene"
// node. Side picks which direction the box sits relative to the
// anchor's projected centre: "top" | "right" | "bottom" | "left"
// (default "right"). Distance is the world-unit gap from the part
// silhouette to the box (default 60).
type Annotation = model.Annotation

// Backglow is the soft radial halo painted BEHIND the part's silhouette.
//
//	radius:  blur radius in screen units (typical: 40–120)
//	opacity: 0..1, defaults to 0.6 when 0
type Backglow = model.Backglow

// BackgroundMode is the canvas backdrop style.
//
//	"transparent" — no background
//	"solid"       — flat colour rect
//	"grid"        — iso-tilted line grid (diamond pattern), classic "ground plane"
//	"dots"        — iso-tilted dot grid
//	"hatch"       — diagonal hatched fill
type BackgroundMode = model.BackgroundMode

// BodyOcclusion is one body-vs-body occlusion defect: Hidden's projected
// silhouette is painted over by Occluder (drawn later, i.e. in front),
// covering Frac of Hidden's silhouette area.
type BodyOcclusion = diagnostics.BodyOcclusion

// Canvas is composition-level metadata for a Document. v2 extended:
// `grid` selects an iso-aware backdrop ("iso" = diamond rhombus lattice,
// "dots" = vertex dots, "hatch" = single-axis stripes, "" = none) so
// authors can pick the right "ground" without computing pattern math.
type Canvas = model.Canvas

// Scope highlights logical membership across deployment boundaries.
type Scope = model.Scope

// Capabilities is the agent-facing, structured description of what
// this build of isotopo can express. Emitted by the `isotopo
// capabilities` subcommand as JSON. Lets an agent generate valid DSL
// without reading source code.
//
// The capabilities are derived from runtime data (d2 shape catalog,
// registered primitives, layout engines) so they cannot drift from
// what the renderer actually accepts.
type Capabilities = catalog.Capabilities

// ColorStop is part of the public iso-topology API.
type ColorStop = model.ColorStop

// CompositePart is one sub-element of a composite node.
type CompositePart = model.CompositePart

// CompositionFinding is one located, actionable observation.
type CompositionFinding = diagnostics.CompositionFinding

// CompositionReport is the per-scene aesthetic breakdown. Every sub-score is
// in [0,1] (1 = ideal); Score is their weighted mean. HeroDominance is nil
// when the scene declares no role:hero part — absence of a hero is a style
// choice, not a defect.
type CompositionReport = diagnostics.CompositionReport

// ConnectionPort identifies the displayed instance, separately from its
// source part. Approximate marks a semantic envelope rather than a true body.
type ConnectionPort = routing.ConnectionPort

// Connector is a directed line between two anchor points on different
// composite parts. Style follows EdgeDSL conventions (stroke colour /
// width / dash). The From/To strings have the form "partID" or
// "partID.anchor" — e.g. "central.right-mid" or just "central" (which
// resolves to the centre of that part).
type Connector = model.Connector

// An arrow is a direction marker on the terminal route's tangent billboard:
// depth varies along the terminal line and is constant across its width. Its
// owner identifies the attachment; it does NOT exempt any body from occlusion.
// ClipRegion includes a guard and must clip the original polygon once.
type ConnectorArrowVisibility = routing.ConnectorArrowVisibility

// ConnectorAttachmentWorld is part of the public iso-topology API.
type ConnectorAttachmentWorld = routing.ConnectorAttachmentWorld

// ConnectorAttachments separates logical references, resolved instance/port
// identity, and submitted endpoint geometry. Neither a silhouette-trimmed
// endpoint nor a fixed contour port is a certified physical surface interface.
type ConnectorAttachments = routing.ConnectorAttachments

// ConnectorBodyCoverage partitions every emitted segment into ordered,
// disjoint [T0,T1] spans. Empty OpaqueParts means no KNOWN opaque body fill,
// not proven pixel visibility. UnresolvedParts identifies potentially relevant
// bodies for which coverage could not be established. BoundaryError is the
// declared polygonal curve approximation plus SVG coordinate rounding.
type ConnectorBodyCoverage = routing.ConnectorBodyCoverage

// ConnectorCollisionReport concerns the producer's lift of the SUBMITTED
// centreline into world space. It does not reinterpret contour ports as physical
// surface interfaces, nor measure a cable radius or the screen stroke. Only a
// complete report with no intervals establishes no interior occupancy in the
// supplied supported boxes. Missing/unsupported geometry is unresolved.
type ConnectorCollisionReport = routing.ConnectorCollisionReport

// Painter compositing avoids multiplying a foreground body's antialias
// coverage by a second, complementary clip. Each original primitive is drawn
// once. A whole-primitive order must satisfy every supported overlap; cycles
// and budget exhaustion retain the existing clip path. Mixed-depth bodies retain
// local clips and contribute ordering constraints before any SVG is committed.
type ConnectorCompositing = routing.ConnectorCompositing

// ConnectorCoverSpan is part of the public iso-topology API.
type ConnectorCoverSpan = routing.ConnectorCoverSpan

// ConnectorDepthSpan is part of the public iso-topology API.
type ConnectorDepthSpan = routing.ConnectorDepthSpan

// ConnectorDrawing records what the SVG emitter submitted, in root SVG user
// coordinates. A quadratic has [start, control, end]; a polyline has vertices.
// These points are not all visible: Coverage describes only later opaque BODY
// FILLS at the centreline, not stroke width, dashes, text, effects, overlay
// labels, or true 3-D visibility. Paint order is observed, not certified correct.
type ConnectorDrawing = routing.ConnectorDrawing

// ConnectorEditSpan identifies an authored-route edit through the emitter's
// source mapping. T0/T1 are final-segment parameters. Only intervals without
// another coincident final segment are offered. Coverage and client-space hit
// testing further restrict these intervals; this is not a visibility claim.
type ConnectorEditSpan = routing.ConnectorEditSpan

// ConnectorEndpointAttachment is part of the public iso-topology API.
type ConnectorEndpointAttachment = routing.ConnectorEndpointAttachment

// Segment indexes Drawing.Points, not the pre-clip route. T0/T1 bound the
// positive-length parameter interval in the box's open interior; face contact
// and isolated tangency are excluded. Source mapping, when it exists, remains
// in Drawing.Provenance. A derived chord needs no fictitious source mapping.
type ConnectorInteriorInterval = routing.ConnectorInteriorInterval

// ConnectorLabel is the actual rounded pill rectangle and text anchor. Its
// Rect is the pill envelope, not glyph ink. Optional Typography supplies the
// measured lines for a fully bound font. Arrow/label paint in the connector
// overlay, independently of the route's PaintBeforePart.
type ConnectorLabel = routing.ConnectorLabel

// ConnectorLabelConflict identifies one counterpart in the submitted
// placement scope. Shortfall is measured in root SVG user units: the maximum
// over that counterpart's primitives of the L-infinity penetration into the
// forbidden centre region, including the 6-unit clearance gap. It is not
// painted overlap area or a solution for moving the whole label/route.
type ConnectorLabelConflict = routing.ConnectorLabelConflict

// ConnectorLabelRecord identifies a measured label in either projection. The
// index is the scene's connector index; it is not a persistent authored ID.
type ConnectorLabelRecord = routing.ConnectorLabelRecord

// ConnectorPenetration is part of the public iso-topology API.
type ConnectorPenetration = routing.ConnectorPenetration

// ConnectorProvenance is produced alongside path transformations, before SVG
// rounding. SourceSpace identifies the input to those transformations: either
// the collected pre-clip polyline or the analytic pre-clip quadratic (NOT the
// sampled World3D track). It does not refer to authored waypoint indexes.
type ConnectorProvenance = routing.ConnectorProvenance

// ConnectorRoute records the editable pre-clip route and the final submitted
// drawing of one composite connector in the same render pass.
//
// World holds the route's ground-plane corners (wx, wy) in the same world
// frame as the plan footprints, source→target, PRE-clip — for orthogonal
// routes these are exactly the corners serialized into the data-route
// attribute. Straight connectors record their two anchor points; bezier
// connectors record a fixed-step polyline sampled along the drawn quadratic
// (inverse-projected back to world), so the evaluator finally scores the
// curve that is actually painted.
//
// Screen holds the matching pre-clip screen-user coordinates, parallel to
// World (same length, same order).
type ConnectorRoute = routing.ConnectorRoute

// Kind is source, derived, or unresolved. Only source has an exact Source
// parameter mapping. Derived terminal shortcuts have their own world chord;
// Ancestors records inputs, not a parameter mapping to that chord. Unresolved
// paths retain ancestry but omit World. World is a pair of linear endpoints or
// three quadratic controls. ProjectionError bounds the distance between that
// world's projection and the submitted, rounded path in SVG user units.
type ConnectorSegmentProvenance = routing.ConnectorSegmentProvenance

// ConnectorSourceInterval maps a final segment's t in [0,1] to
// T0+t*(T1-T0) on the specified pre-clip source segment.
type ConnectorSourceInterval = routing.ConnectorSourceInterval

// ConnectorSpatialVisibility reports a physical depth decision separately
// from legacy painter coverage. Compositing draws each original primitive
// once, preserving gradient, dash phase, round joins and identity. ClipRegion
// describes geometric visibility; Compositing reports the actual paint policy.
// Scope covers supported opaque surfaces and solid round face borders, with
// a billboard-width stroke convention. It does not certify body/body order,
// labels, filters or alpha compositing. A fallback retains the old SVG bytes.
type ConnectorSpatialVisibility = routing.ConnectorSpatialVisibility

// ConnectorTypography is available only when the complete label binds to an
// embedded font. Placement describes clearance against the declared envelopes,
// not visibility of every scene pixel or global placement optimality.
type ConnectorTypography = routing.ConnectorTypography

// Content is the structural payload for shapes whose visual is composed of
// rows or cells. Header lands on the top face; Rows are drawn on the
// front-right face with one row per band. Cells (v1.3) is a 2D grid drawn
// on the TOP face (iso-tilted via the top matrix).
type Content = model.Content

// ContentFitObservation locates a resolved instance's final top-face layout.
// PartIndex is the index after group/stack lowering, not an authored array
// index. Path points to the authored part when an unambiguous ID is available,
// otherwise to its node. No automatic source patch is implied.
type ContentFitObservation = diagnostics.ContentFitObservation

// Direction is the tail/arrow orientation for callout / step.
//
//	callout.tail ∈ {"down", "up", "left", "right"}    (default: "down")
//	step.arrow   ∈ {"right", "left"}                  (default: "right")
type Direction = model.Direction

// Document bundles a Canvas + Theme + Nodes. This is the canonical
// top-level shape of a NodeDSL .yaml or .json file.
type Document = model.Document

// DropShadow describes a Gaussian-blurred offset shadow under the part.
//
//	dx, dy: offset in screen units (positive y = down)
//	blur:   Gaussian stdDeviation (0 = crisp)
//	color:  any CSS colour; rgba("...") gets you semi-transparent shadows
type DropShadow = model.DropShadow

// EditOp describes one direct-manipulation edit. It mirrors the operations the
// Studio canvas produces; Kind selects which fields are read.
//
//	move       — Target node|edge + DWX/DWY world drag delta (+ Snap grid step,
//	             or Waypoints for a drawio-style per-segment edge edit)
//	move-segment — CI + Segment (pre-clip route index) + DWX/DWY: move an
//	             orthogonal leg, preserving world Z and docked endpoints.
//	move-multi — IDs + DWX/DWY: apply the SAME world delta to every listed node
//	             in ONE text surgery (Studio group-move). Atomic: any id that
//	             fails aborts the whole op and the source is returned unchanged.
//	set-field  — Target node|edge|canvas + Fields: dotted YAML path → value
//	add        — append a default rectangle part to the scene
//	delete     — Target node|edge (a node also drops its connectors)
//	delete-multi — IDs: delete every listed node in one atomic surgery
//	duplicate  — Target node: clone it with a fresh id, offset down-right
type EditOp = editing.EditOp

// EffectItem is one entry in an ordered effects pipeline (style.effects list).
// Kind is one of: backglow | blur | grain | outline | dropShadow.
// Parameters mirror the flat Effect sub-structs but are unified here so a
// single list can hold any mix of effects in author-controlled order.
type EffectItem = model.EffectItem

// Effects holds compositional knobs that aren't tied to a single face.
// v2.1 — DropShadow / Backglow / Pattern lift the existing iso25d-internal
// features into the DSL so authors and agents can opt into them.
type Effects = model.Effects

// FaceGradient is a linear gradient applied to one iso face.
//
//	from: start colour (any CSS colour, e.g. "#FFE188" or "rgba(...)")
//	to:   end colour
//	dir:  "down" (default) | "up" | "left" | "right" | "diag"
type FaceGradient = model.FaceGradient

// FacePattern is part of the public iso-topology API.
type FacePattern = model.FacePattern

// v3.3 (M3) — per-face surface overrides: style.faces maps a face name
// ("top" / "left" / "right", prism "side0".."sideN", or "*" wildcard)
// to a fill + stroke-layer description that outranks style.palette.
type FaceStyle = model.FaceStyle

// FaceDetail is a scalable, face-clipped visual component (inset, divider,
// slots or indicator) used to compose node designs.
type FaceDetail = model.FaceDetail

// Field is one editable, visually-impactful DSL field — one row of the Studio
// detail form. Fields() returns a slice of these for an element, each with its
// current Value, an effective-value hint (Eff) for inherited/computed fields,
// and an Empty placeholder for genuinely-unset ones.
type Field = editing.Field

// FillSpec is part of the public iso-topology API.
type FillSpec = model.FillSpec

// Geom is the local-frame box dimensions used by the iso projection. Sides
// is consumed only by `shape: polygon` — number of sides for the polygonal
// prism (3 = triangular, 5 = pentagon, 8 = octagon, etc.).
type Geom = model.Geom

// Grain overlays monochrome film-grain noise on the part's faces —
// the "risograph / print" texture. Intensity 0..1 (how visible),
// Scale = noise frequency (default 0.8; smaller = coarser speckle).
type Grain = model.Grain

// GridPos is an integer iso-grid coordinate.
type GridPos = model.GridPos

// IconCap is one entry in the agent-facing icon catalog (SVG body excluded —
// too large for the capabilities payload; see docs/agent/ICONS.md for previews).
type IconCap = catalog.IconCap

// InputFormat describes one file extension the CLI accepts.
type InputFormat = catalog.InputFormat

// IsoReport is the iso scorecard: the shared PlanReport plus iso-only extras.
type IsoReport = diagnostics.IsoReport

// IsoRouteCrowding observes submitted connector geometry after known opaque fills
// in the actual painter order (or explicit experimental body-depth clips),
// before connector/connector and text compositing. Long near
// parallel strokes and arrow contacts hinder following distinct relationships;
// ordinary transverse stroke crossings are outside this scope. This is a
// conservative geometric clearance observation, not a pixel visibility proof.
type IsoRouteCrowding = routing.IsoRouteCrowding

// Issue is one structural problem found by Validate. Path is a
// JSONPath-style locator (e.g. "nodes.scene.parts[3].shape"); Message
// is one line; Suggest is the closest valid value when relevant.
//
// Designed for agent self-correction: an agent reads JSON-serialized
// Issues, finds the path, applies the suggestion, and re-validates —
// no human in the loop.
type Issue = model.Issue

// IssueDiff summarises what changed between two Validate calls.
type IssueDiff = diagnostics.IssueDiff

// Layout arranges a container's parts along the iso ground axes so the
// author never computes coordinates. All lengths are in CELLS — one cell
// = the document's grid step (node.gridStep, else canvas.gridStep, else
// 40 world units) — so arranged parts stay in register with the canvas
// grid texture and with orthogonal connector channels.
type Layout = model.Layout

// LayoutCap describes one layout engine for .d2 input.
type LayoutCap = catalog.LayoutCap

// LayoutEngine selects which d2 layout engine to use.
//
//	"dagre" — fast, natural-bend polyline edges (default; what most d2 docs use)
//	"elk"   — Eclipse Layout Kernel, defaults to ORTHOGONAL right-angle edge
//	          routing with obstacle avoidance
type LayoutEngine = d2input.LayoutEngine

// Node is the public DSL root for a single 2.5D shape.
type Node = model.Node

// Outline is a silhouette-following accent stroke (emphasis / selection
// ring). Unlike per-face strokes it traces the whole projected outline.
type Outline = model.Outline

// Palette assigns the three iso-face fills. Each face may be either a
// solid colour (Top / Left / Right) or a linear gradient (TopGradient
// etc.); when a gradient is set it OVERRIDES the matching solid fill.
type Palette = model.Palette

// PartModel describes one source part after layout resolution. Boxes and
// anchors use world units; SelectionRegions use projected world coordinates.
type PartModel = render.PartModel

// Patch is a declarative, machine-applicable DSL edit that clears a defect.
type Patch = diagnostics.Patch

// Pattern is a repeating texture overlay on the top face. Use to suggest
// "data surface" or "mesh" without drawing per-pixel content.
//
//	kind:    "hatch" | "dots" | "grid"
//	spacing: distance between repeats in local units (default ~10)
//	angle:   degrees, only relevant for hatch (default 0)
type Pattern = model.Pattern

// Place positions a part relative to a sibling's footprint. Give one
// constraint per axis: RightOf/LeftOf pin world x, InFrontOf/Behind
// pin world y ("front" = toward the viewer = +y, "behind" = away =
// -y), Above pins world z (the part sits ON TOP of the sibling —
// z = sibling.z + sibling.h). With an axis unconstrained, it aligns
// to the referenced sibling per Align. Gaps are in cells (default 1);
// GapX/GapY override Gap per ground axis. Above is flush (no gap).
type Place = model.Place

// PlanEdgeIssue flags one edge that tunnels through unrelated node footprints.
type PlanEdgeIssue = quality.PlanEdgeIssue

// PlanLabel describes a submitted top-projection node title. PartIndex is the
// preorder footprint index (containers included, stacks collapsed). Budget and
// ink use final SVG user coordinates. Status certifies only budget containment,
// not visibility against other scene objects. Unmeasured legacy titles have no
// invented ink geometry and report the font actually requested by their SVG.
type PlanLabel = routing.PlanLabel

// PlanLabelConflict is part of the public iso-topology API.
type PlanLabelConflict = routing.PlanLabelConflict

// SourceLine is the zero-based authored newline index. Concatenating fragments
// of each source line preserves every character, including whitespace.
type PlanLabelLine = routing.PlanLabelLine

// PlanLabelPlacement describes clearance within a declared geometric scope.
// It is separate from fitting inside the owner budget. Conflicts are populated
// by detailed reports; absent conflicts in an ordinary preview are not proof.
type PlanLabelPlacement = routing.PlanLabelPlacement

// PlanPoint is a world-space point (a crossing location).
type PlanPoint = geometry.PlanPoint

// PlanReport is the layout-quality scorecard. Lower is better for every count;
// a clean DAG layout scores Crossings=0, EdgesThroughNodes=0, BackwardEdges=0,
// NodeOverlaps=0.
type PlanReport = quality.PlanReport

// PlanRouteConflict is part of the public iso-topology API.
type PlanRouteConflict = quality.PlanRouteConflict

// PlanRouteCrowding observes final submitted plan routes. Envelopes include a
// six-unit reading gap, continuous coverage of dash gaps, square cap bounds,
// and the actual triangle marker. Opaque leaf cores and bounded shared docks
// are removed. This is a conservative clearance observation, not pixel area.
// Only complete status with no conflicts establishes clearance in this scope.
type PlanRouteCrowding = quality.PlanRouteCrowding

// PrimitiveCap describes one DSL composition primitive (group / stack
// / annotation / canvas-grid / ...) — the recipe an agent uses to
// express layered, repeated, or annotated structure.
type PrimitiveCap = catalog.PrimitiveCap

// ReadabilityReport is the per-scene breakdown plus the scalar score R∈[0,1].
type ReadabilityReport = diagnostics.ReadabilityReport

// RenderOpts configures the iso rendering pipeline. Zero values fall back
// to the defaults from DefaultRenderOpts().
type RenderOpts = model.RenderOpts

// RenderReport is the single payload emitted by `render --report`.
type RenderReport = diagnostics.RenderReport

// DisplayReport observes projected font em sizes at final display widths.
type DisplayReport = diagnostics.DisplayReport

// DisplayTarget describes the typography budget at one display width.
type DisplayTarget = diagnostics.DisplayTarget

// DisplayText locates one of the smallest submitted text lines.
type DisplayText = diagnostics.DisplayText

// RepairOptions selects which repair passes run beyond the always-on defect
// loop. Compose additionally runs the composition pass (ComposeScene):
// bounded alignment snapping of explicitly-offset parts onto their
// neighbours' tracks — the acting half of the evaluate `composition` block.
type RepairOptions = editing.RepairOptions

// ReportDefect is one defect, located, with a fix where we can generate a
// reliable one.
type ReportDefect = diagnostics.ReportDefect

// SceneResult is a single render's submitted SVG, connector geometry and
// screen-label geometry. It does not yet replace the separate body, top-face
// budget or isometric world interaction resolvers. Empty ScreenLabels is authoritative
// for this layer; the plan renderer has no isometric screen-label layer.
type SceneResult = render.SceneResult

// ScreenLabel identifies one emitted label in layer order. PartIndex is the
// lowered geometry index, not an authored source array index. PartID retains
// the emitted instance identity; anonymous parts do not invent source IDs.
type ScreenLabel = typography.ScreenLabel

// Text is the emitted text node's content. In an estimated legacy label the
// browser still applies normal SVG whitespace collapsing. InkBounds/Advance
// are available only for a fully bound block; a known blank line has no ink.
type ScreenLabelLine = typography.ScreenLabelLine

// ScreenLabelRect uses final SVG user coordinates, before any browser viewBox
// scale, CSS transform or live drag. ScreenLabel.Bounds is the emitted pointer
// hit rect; line InkBounds is measured glyph geometry, not a visibility mask
// or the chip border's stroke bounds.
type ScreenLabelRect = typography.ScreenLabelRect

// Severity is how loud an Issue is. Errors mean the document won't
// render correctly; warnings mean it'll render but probably not how
// the author intended.
type Severity = model.Severity

// ShapeCap describes one shape the iso renderer can lower.
//
// AcceptedAs lists every alias an agent can use (d2 dsl + native iso
// names + snake/hyphen variants). HeightHint is the default extrusion
// multiplier — agents don't usually need to think about it but it's
// surfaced so they can pick when the answer should be "flat" or "tall".
type ShapeCap = catalog.ShapeCap

// Stack tells the renderer to replicate a composite part vertically.
// Count = total number of layers (1 is a no-op). Gap = world Z step
// between layers. If Gap <= 0 we use the part's own H + a small margin
// so layers visually sit ON TOP of each other rather than overlap.
type Stack = model.Stack

// Stroke describes the wireframe. Dash uses SVG stroke-dasharray syntax.
type Stroke = model.Stroke

// StrokeLayer is part of the public iso-topology API.
type StrokeLayer = model.StrokeLayer

// Style groups every visual knob. Each sub-block is a pointer so the merge
// step can distinguish "explicitly empty" from "inherit from parent".
type Style = model.Style

// StyleKeyGroup describes one style sub-block (Palette, Stroke, Text,
// Effects) so an agent can fill them out correctly.
type StyleKeyGroup = catalog.StyleKeyGroup

// Text controls the label rendered on the top face. Orient picks how
// the label is composed:
//
//	"" / "iso"   — default. Label sits inside the top face, tilted onto
//	                the iso plane via a matrix transform.
//	"screen"     — label is rendered as a horizontal box BELOW the part's
//	                projected bounding box. Background and border are read
//	                from BoxBg / BoxBorder; otherwise transparent.
//	                Composite-only: takes effect on CompositePart entries.
type Text = model.Text

// Theme is the document-level default Style plus optional per-shape-type
// defaults. Resolution order for any node:
//
//	theme (base)  →  theme.shapes[node.Shape]  →  node.Style
//
// Each step is a field-level merge: later non-empty fields override
// earlier ones; nil sub-blocks inherit.
type Theme = model.Theme

// ThemeCap describes one built-in theme for discovery.
type ThemeCap = catalog.ThemeCap

// WorldPoint is a point in iso world coords (wx, wy, wz). Used for both
// composite offsets and node anchors.
type WorldPoint = model.WorldPoint

// RoutePreference records a resolved route in editable project state.
type RoutePreference = model.RoutePreference

// RoutingObjective is the constraint-first objective of opt-in route coordination.
type RoutingObjective = quality.RoutingObjective

// RoutingReport records bounded negotiation and unresolved capacity or conflicts.
type RoutingReport = routing.RoutingReport

// RoutingConflict identifies two authored connector indexes still in conflict.
type RoutingConflict = routing.RoutingConflict

// CorridorUse identifies a projected passage whose demand exceeds its capacity.
type CorridorUse = routing.CorridorUse
