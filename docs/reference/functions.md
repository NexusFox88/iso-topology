---
title: "Go function signatures"
sidebarTitle: "Go functions"
description: "Look up every exported function in the root Go package."
---

Use these package-level declarations to check argument order and return values. Import the root module. [Run a complete program](/reference/examples) or [follow the API guide](/reference/api).

## Parse and style

| Function and parameters | Returns |
|---|---|
| `ApplyTheme(doc *Document, name string)` | `error` |
| `CompileD2(ctx context.Context, d2text string, layoutEngine LayoutEngine)` | `(*d2target.Diagram, error)` |
| `LoadInput(ctx context.Context, format string, data []byte, layoutEngine LayoutEngine)` | `(*Document, error)` |
| `MergeStyle(base *Style, over *Style)` | `*Style` |
| `Parse(data []byte)` | `(*Document, error)` |
| `ParseJSON(data []byte)` | `(*Document, error)` |
| `ParseYAML(data []byte)` | `(*Document, error)` |
| `ResolveModelAssets(doc *Document)` | `error` |
| `ResolvePartStyle(doc *Document, id string)` | `*Style` |
| `ResolveStyle(theme *Theme, shape string, preset string, nodeStyle *Style)` | `*Style` |
| `ResolveStyleWithRole(theme *Theme, shape string, role string, preset string, nodeStyle *Style)` | `*Style` |
| `ThemeDescription(name string)` | `string` |
| `ThemeNames()` | `[]string` |
| `Translate(diagram *d2target.Diagram, opts *RenderOpts)` | `*Document` |

## Design projects

| Function and parameters | Returns |
|---|---|
| `ApplyDesignOpText(format string, src []byte, op EditOp, options DesignOptions)` | `([]byte, DesignResult, error)` |
| `BuildReadingBundle(doc *Document, width float64)` | `(ReadingBundle, error)` |
| `DesignScene(doc *Document, options DesignOptions)` | `(DesignResult, error)` |
| `DesignTopologyHTML(svg, sourceText, sourceLang, sourceFilename string, state LayoutState)` | `string` |
| `ParseDesignProject(data []byte)` | `(DesignProject, error)` |

## Render and interact

| Function and parameters | Returns |
|---|---|
| `ApplyPatch(doc *Document, p Patch)` | `bool` |
| `BuildInteractionModel(doc *Document)` | `[]PartModel` |
| `BuildRenderReport(doc *Document)` | `RenderReport` |
| `ConnectorBend(doc *Document, ci int)` | `(float64, float64)` |
| `DefaultRenderOpts()` | `*RenderOpts` |
| `EmitBackgroundDefs(defs *strings.Builder, opts *RenderOpts)` | `string` |
| `Flatten(n *Node, theme *Theme)` | `(string, iso25d.ConvertOpts)` |
| `GroupHasLayout(doc *Document, groupID string)` | `bool` |
| `MarshalFragmentYAML(d *Document)` | `([]byte, error)` |
| `NodeHTML(id string, svg string, yamlFragment string)` | `string` |
| `NodesIndexHTML(ids []string)` | `string` |
| `PartFragments(doc *Document)` | `map[string]*Document` |
| `PartIDs(doc *Document)` | `[]string` |
| `Rasterize(svgPath string, pngPath string)` | `error` |
| `Render(n *Node, theme *Theme)` | `string` |
| `RenderDocument(doc *Document)` | `map[string]string` |
| `RenderParts(doc *Document)` | `map[string]string` |
| `RenderPlan(n *Node, theme *Theme, canvas *Canvas, annotations []*Annotation)` | `string` |
| `RenderScene(doc *Document)` | `SceneResult` |
| `RenderSceneWithInteraction(doc *Document)` | `SceneResult` |
| `RenderSceneWithReport(doc *Document)` | `(SceneResult, RenderReport)` |
| `RenderSubgraph(doc *Document, ids []string)` | `(string, error)` |
| `RenderWithCanvas(n *Node, theme *Theme, canvas *Canvas, anns []*Annotation)` | `string` |
| `RenderWithRouteInfo(n *Node, theme *Theme, canvas *Canvas, anns []*Annotation)` | `(string, []ConnectorRoute)` |
| `ResolveAllOffsets(doc *Document)` | `map[string][3]float64` |
| `ResolveChildOffsets(doc *Document, groupID string)` | `map[string][3]float64` |
| `ResolvePartGeom(doc *Document, id string)` | `(float64, float64, float64, bool)` |
| `ResolvePartOffset(doc *Document, id string)` | `(float64, float64, float64, bool)` |
| `SceneIsAuto(doc *Document)` | `bool` |
| `SceneNeedsFreeze(doc *Document)` | `bool` |
| `TopologyHTML(svg string, sourceText string, sourceLang string, sourceFilename string)` | `string` |
| `WorldDropTarget(model []PartModel, dragID string, minOverlapFrac float64)` | `string` |

## Edit and repair

| Function and parameters | Returns |
|---|---|
| `ApplyOp(format string, src []byte, op EditOp)` | `([]byte, string, []Issue, error)` |
| `ApplyOpText(format string, src []byte, op EditOp)` | `([]byte, error)` |
| `ApplyReadableProfile(doc *Document)` | — |
| `ComposeScene(doc *Document)` | `[]string` |
| `Fields(format string, src []byte, kind string, id string, ci int)` | `([]Field, error)` |
| `LocalizeFields(fs []Field, lang string)` | `[]Field` |
| `MarkRepairable(before []Issue, after []Issue)` | `[]Issue` |
| `RenderSource(format string, src []byte)` | `(string, []Issue, error)` |
| `RepairAndReport(doc *Document)` | `(int, []string)` |
| `RepairScene(doc *Document)` | `(*Document, int)` |
| `RepairSource(lang string, src []byte)` | `([]byte, []string, error)` |
| `RepairSourceWithOptions(lang string, src []byte, opts RepairOptions)` | `([]byte, []string, error)` |

## Inspect and validate

| Function and parameters | Returns |
|---|---|
| `BodyOcclusions(doc *Document)` | `[]BodyOcclusion` |
| `CapabilityReport()` | `Capabilities` |
| `ContainerFitIssues(doc *Document)` | `[]Issue` |
| `ContentFitIssues(doc *Document)` | `[]Issue` |
| `ContentFits(doc *Document)` | `[]ContentFitObservation` |
| `DiffIssues(before []Issue, after []Issue)` | `IssueDiff` |
| `EvaluateComposition(doc *Document)` | `*CompositionReport` |
| `EvaluateIso(n *Node, theme *Theme, canvas *Canvas)` | `*PlanReport` |
| `EvaluateIsoReport(n *Node, theme *Theme, canvas *Canvas)` | `*IsoReport` |
| `EvaluateIsoText(format string, src []byte)` | `(*PlanReport, error)` |
| `EvaluatePlan(n *Node, theme *Theme, canvas *Canvas)` | `*PlanReport` |
| `EvaluatePlanText(format string, src []byte)` | `(*PlanReport, error)` |
| `LabelOcclusionIssues(doc *Document)` | `[]Issue` |
| `PlanFootprintIssues(doc *Document)` | `[]Issue` |
| `Readability(doc *Document)` | `ReadabilityReport` |
| `RenderPlanAnnotated(n *Node, theme *Theme, canvas *Canvas)` | `(string, *PlanReport)` |
| `RoundedSideIgnoredIssues(doc *Document)` | `[]Issue` |
| `UnknownKeyIssues(data []byte)` | `[]Issue` |
| `Validate(doc *Document)` | `[]Issue` |
| `VisualContrastIssues(doc *Document)` | `[]Issue` |
| `VisualLint(doc *Document)` | `[]Issue` |

## Types, constants and variables

Use the exported root name from your Go code. The right column identifies its declaration in the engine. For example, use `isotopo.DesignOptions` from the root package. Run `go doc github.com/NexusFox88/iso-topology.DesignOptions` to check your installed module.

### Types

| Export | Definition |
|---|---|
| `type AnchorPoint` | `render.AnchorPoint` |
| `type Annotation` | `model.Annotation` |
| `type Appearance` | `model.Appearance` |
| `type Backglow` | `model.Backglow` |
| `type BackgroundMode` | `model.BackgroundMode` |
| `type BodyOcclusion` | `diagnostics.BodyOcclusion` |
| `type Canvas` | `model.Canvas` |
| `type Capabilities` | `catalog.Capabilities` |
| `type ColorStop` | `model.ColorStop` |
| `type CompositePart` | `model.CompositePart` |
| `type CompositionFinding` | `diagnostics.CompositionFinding` |
| `type CompositionReport` | `diagnostics.CompositionReport` |
| `type ConnectionPort` | `routing.ConnectionPort` |
| `type Connector` | `model.Connector` |
| `type ConnectorArrowVisibility` | `routing.ConnectorArrowVisibility` |
| `type ConnectorAttachmentWorld` | `routing.ConnectorAttachmentWorld` |
| `type ConnectorAttachments` | `routing.ConnectorAttachments` |
| `type ConnectorBodyCoverage` | `routing.ConnectorBodyCoverage` |
| `type ConnectorCollisionReport` | `routing.ConnectorCollisionReport` |
| `type ConnectorCompositing` | `routing.ConnectorCompositing` |
| `type ConnectorCoverSpan` | `routing.ConnectorCoverSpan` |
| `type ConnectorDepthSpan` | `routing.ConnectorDepthSpan` |
| `type ConnectorDrawing` | `routing.ConnectorDrawing` |
| `type ConnectorEditSpan` | `routing.ConnectorEditSpan` |
| `type ConnectorEndpointAttachment` | `routing.ConnectorEndpointAttachment` |
| `type ConnectorInteriorInterval` | `routing.ConnectorInteriorInterval` |
| `type ConnectorLabel` | `routing.ConnectorLabel` |
| `type ConnectorLabelConflict` | `routing.ConnectorLabelConflict` |
| `type ConnectorLabelRecord` | `routing.ConnectorLabelRecord` |
| `type ConnectorPenetration` | `routing.ConnectorPenetration` |
| `type ConnectorProvenance` | `routing.ConnectorProvenance` |
| `type ConnectorRoute` | `routing.ConnectorRoute` |
| `type ConnectorSegmentProvenance` | `routing.ConnectorSegmentProvenance` |
| `type ConnectorSourceInterval` | `routing.ConnectorSourceInterval` |
| `type ConnectorSpatialVisibility` | `routing.ConnectorSpatialVisibility` |
| `type ConnectorTypography` | `routing.ConnectorTypography` |
| `type Content` | `model.Content` |
| `type ContentFitObservation` | `diagnostics.ContentFitObservation` |
| `type CorridorUse` | `routing.CorridorUse` |
| `type DesignOptions` | `engine.DesignOptions` |
| `type DesignProject` | `editing.DesignProject` |
| `type DesignResult` | `engine.DesignResult` |
| `type Direction` | `model.Direction` |
| `type DisplayReport` | `diagnostics.DisplayReport` |
| `type DisplayTarget` | `diagnostics.DisplayTarget` |
| `type DisplayText` | `diagnostics.DisplayText` |
| `type Document` | `model.Document` |
| `type DropShadow` | `model.DropShadow` |
| `type EditOp` | `editing.EditOp` |
| `type EffectItem` | `model.EffectItem` |
| `type Effects` | `model.Effects` |
| `type FaceDetail` | `model.FaceDetail` |
| `type FaceGradient` | `model.FaceGradient` |
| `type FacePattern` | `model.FacePattern` |
| `type FaceStyle` | `model.FaceStyle` |
| `type Field` | `editing.Field` |
| `type FillSpec` | `model.FillSpec` |
| `type Geom` | `model.Geom` |
| `type Grain` | `model.Grain` |
| `type GridPos` | `model.GridPos` |
| `type IconCap` | `catalog.IconCap` |
| `type InputFormat` | `catalog.InputFormat` |
| `type IsoReport` | `diagnostics.IsoReport` |
| `type IsoRouteCrowding` | `routing.IsoRouteCrowding` |
| `type Issue` | `model.Issue` |
| `type IssueDiff` | `diagnostics.IssueDiff` |
| `type Layout` | `model.Layout` |
| `type LayoutCap` | `catalog.LayoutCap` |
| `type LayoutEngine` | `d2input.LayoutEngine` |
| `type LayoutPosition` | `layout.LayoutPosition` |
| `type LayoutState` | `layout.LayoutState` |
| `type Node` | `model.Node` |
| `type Outline` | `model.Outline` |
| `type Palette` | `model.Palette` |
| `type PartModel` | `render.PartModel` |
| `type Patch` | `diagnostics.Patch` |
| `type Pattern` | `model.Pattern` |
| `type Place` | `model.Place` |
| `type PlanEdgeIssue` | `quality.PlanEdgeIssue` |
| `type PlanLabel` | `routing.PlanLabel` |
| `type PlanLabelConflict` | `routing.PlanLabelConflict` |
| `type PlanLabelLine` | `routing.PlanLabelLine` |
| `type PlanLabelPlacement` | `routing.PlanLabelPlacement` |
| `type PlanPoint` | `geometry.PlanPoint` |
| `type PlanReport` | `quality.PlanReport` |
| `type PlanRouteConflict` | `quality.PlanRouteConflict` |
| `type PlanRouteCrowding` | `quality.PlanRouteCrowding` |
| `type PrimitiveCap` | `catalog.PrimitiveCap` |
| `type ReadabilityReport` | `diagnostics.ReadabilityReport` |
| `type ReadingBundle` | `editing.ReadingBundle` |
| `type ReadingView` | `editing.ReadingView` |
| `type RenderOpts` | `model.RenderOpts` |
| `type RenderReport` | `diagnostics.RenderReport` |
| `type RepairOptions` | `editing.RepairOptions` |
| `type ReportDefect` | `diagnostics.ReportDefect` |
| `type RoutePreference` | `model.RoutePreference` |
| `type RoutingConflict` | `routing.RoutingConflict` |
| `type RoutingObjective` | `quality.RoutingObjective` |
| `type RoutingReport` | `routing.RoutingReport` |
| `type SceneResult` | `render.SceneResult` |
| `type Scope` | `model.Scope` |
| `type ScreenLabel` | `typography.ScreenLabel` |
| `type ScreenLabelLine` | `typography.ScreenLabelLine` |
| `type ScreenLabelRect` | `typography.ScreenLabelRect` |
| `type Severity` | `model.Severity` |
| `type ShapeCap` | `catalog.ShapeCap` |
| `type Stack` | `model.Stack` |
| `type Stroke` | `model.Stroke` |
| `type StrokeLayer` | `model.StrokeLayer` |
| `type Style` | `model.Style` |
| `type StyleKeyGroup` | `catalog.StyleKeyGroup` |
| `type Text` | `model.Text` |
| `type Theme` | `model.Theme` |
| `type ThemeCap` | `catalog.ThemeCap` |
| `type WorkflowCap` | `catalog.WorkflowCap` |
| `type WorldPoint` | `model.WorldPoint` |

### Constants

| Export | Definition |
|---|---|
| `const BgDots` | `model.BgDots` |
| `const BgGrid` | `model.BgGrid` |
| `const BgHatch` | `model.BgHatch` |
| `const BgSolid` | `model.BgSolid` |
| `const BgTransparent` | `model.BgTransparent` |
| `const LayoutDagre` | `d2input.LayoutDagre` |
| `const LayoutELK` | `d2input.LayoutELK` |
| `const SeverityError` | `model.SeverityError` |
| `const SeverityWarning` | `model.SeverityWarning` |

### Variables

| Export | Definition |
|---|---|
| `var RoleNames` | `style.RoleNames` |
