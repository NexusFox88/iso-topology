// This surface was captured from main at 6b578af before the package move.
// Keep it as a downstream client's compile-time compatibility contract.
package compat_test

import (
	"context"
	"reflect"
	"strings"
	"testing"

	isotopo "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/iso25d"
	"gopkg.in/yaml.v3"
	"oss.terrastruct.com/d2/d2target"
)

var (
	_ func(*isotopo.Document, float64) (isotopo.ReadingBundle, error) = isotopo.BuildReadingBundle
	_ *isotopo.ReadingView
	_ func(string, string, string, string, isotopo.LayoutState) string                                  = isotopo.DesignTopologyHTML
	_ func(isotopo.DesignResult, string) isotopo.SceneResult                                            = isotopo.DesignResult.Preview
	_ func(isotopo.DesignResult, string, []byte, string, string, int) ([]isotopo.Field, error)          = isotopo.DesignResult.Fields
	_ func([]byte) (isotopo.DesignProject, error)                                                       = isotopo.ParseDesignProject
	_ func(string, []byte, isotopo.EditOp, isotopo.DesignOptions) ([]byte, isotopo.DesignResult, error) = isotopo.ApplyDesignOpText
	_ func(*isotopo.Document, isotopo.DesignOptions) (isotopo.DesignResult, error)                      = isotopo.DesignScene
	_ *isotopo.AnchorPoint
	_ *isotopo.Annotation
	_ func(arg0 string, arg1 []byte, arg2 isotopo.EditOp) ([]byte, string, []isotopo.Issue, error) = isotopo.ApplyOp
	_ func(arg0 string, arg1 []byte, arg2 isotopo.EditOp) ([]byte, error)                          = isotopo.ApplyOpText
	_ func(arg0 *isotopo.Document, arg1 isotopo.Patch) bool                                        = isotopo.ApplyPatch
	_ func(arg0 *isotopo.Document)                                                                 = isotopo.ApplyReadableProfile
	_ func(arg0 *isotopo.Document, arg1 string) error                                              = isotopo.ApplyTheme
	_ *isotopo.Backglow
	_ *isotopo.BackgroundMode
	_ *isotopo.BodyOcclusion
	_ func(arg0 *isotopo.Document) []isotopo.BodyOcclusion = isotopo.BodyOcclusions
	_ func(arg0 *isotopo.Document) []isotopo.PartModel     = isotopo.BuildInteractionModel
	_ func(arg0 *isotopo.Document) isotopo.RenderReport    = isotopo.BuildRenderReport
	_ *isotopo.Canvas
	_ *isotopo.Capabilities
	_ func() isotopo.Capabilities = isotopo.CapabilityReport
	_ *isotopo.ColorStop
	_ func(arg0 context.Context, arg1 string, arg2 isotopo.LayoutEngine) (*d2target.Diagram, error) = isotopo.CompileD2
	_ func(arg0 *isotopo.Document) []string                                                         = isotopo.ComposeScene
	_ *isotopo.CompositePart
	_ *isotopo.CompositionFinding
	_ *isotopo.CompositionReport
	_ *isotopo.ConnectionPort
	_ *isotopo.Connector
	_ *isotopo.ConnectorArrowVisibility
	_ *isotopo.ConnectorAttachmentWorld
	_ *isotopo.ConnectorAttachments
	_ func(arg0 *isotopo.Document, arg1 int) (float64, float64) = isotopo.ConnectorBend
	_ *isotopo.ConnectorBodyCoverage
	_ *isotopo.ConnectorCollisionReport
	_ *isotopo.ConnectorCompositing
	_ *isotopo.ConnectorCoverSpan
	_ *isotopo.ConnectorDepthSpan
	_ *isotopo.ConnectorDrawing
	_ *isotopo.ConnectorEditSpan
	_ *isotopo.ConnectorEndpointAttachment
	_ *isotopo.ConnectorInteriorInterval
	_ *isotopo.ConnectorLabel
	_ *isotopo.ConnectorLabelConflict
	_ *isotopo.ConnectorLabelRecord
	_ *isotopo.ConnectorPenetration
	_ *isotopo.ConnectorProvenance
	_ *isotopo.ConnectorRoute
	_ *isotopo.ConnectorSegmentProvenance
	_ *isotopo.ConnectorSourceInterval
	_ *isotopo.ConnectorSpatialVisibility
	_ *isotopo.ConnectorTypography
	_ func(arg0 *isotopo.Document) []isotopo.Issue = isotopo.ContainerFitIssues
	_ *isotopo.Content
	_ func(arg0 *isotopo.Document) []isotopo.Issue = isotopo.ContentFitIssues
	_ *isotopo.ContentFitObservation
	_ func(arg0 *isotopo.Document) []isotopo.ContentFitObservation       = isotopo.ContentFits
	_ func() *isotopo.RenderOpts                                         = isotopo.DefaultRenderOpts
	_ func(arg0 []isotopo.Issue, arg1 []isotopo.Issue) isotopo.IssueDiff = isotopo.DiffIssues
	_ *isotopo.Direction
	_ *isotopo.Document
	_ *isotopo.DropShadow
	_ *isotopo.EditOp
	_ *isotopo.EffectItem
	_ *isotopo.Effects
	_ func(arg0 *strings.Builder, arg1 *isotopo.RenderOpts) string                            = isotopo.EmitBackgroundDefs
	_ func(arg0 *isotopo.Document) *isotopo.CompositionReport                                 = isotopo.EvaluateComposition
	_ func(arg0 *isotopo.Node, arg1 *isotopo.Theme, arg2 *isotopo.Canvas) *isotopo.PlanReport = isotopo.EvaluateIso
	_ func(arg0 *isotopo.Node, arg1 *isotopo.Theme, arg2 *isotopo.Canvas) *isotopo.IsoReport  = isotopo.EvaluateIsoReport
	_ func(arg0 string, arg1 []byte) (*isotopo.PlanReport, error)                             = isotopo.EvaluateIsoText
	_ func(arg0 *isotopo.Node, arg1 *isotopo.Theme, arg2 *isotopo.Canvas) *isotopo.PlanReport = isotopo.EvaluatePlan
	_ func(arg0 string, arg1 []byte) (*isotopo.PlanReport, error)                             = isotopo.EvaluatePlanText
	_ *isotopo.FaceGradient
	_ *isotopo.FacePattern
	_ *isotopo.FaceDetail
	_ *isotopo.FaceStyle
	_ *isotopo.Field
	_ func(arg0 string, arg1 []byte, arg2 string, arg3 string, arg4 int) ([]isotopo.Field, error) = isotopo.Fields
	_ *isotopo.FillSpec
	_ func(arg0 *isotopo.Node, arg1 *isotopo.Theme) (string, iso25d.ConvertOpts) = isotopo.Flatten
	_ *isotopo.Geom
	_ *isotopo.Grain
	_ *isotopo.GridPos
	_ func(arg0 *isotopo.Document, arg1 string) bool = isotopo.GroupHasLayout
	_ *isotopo.IconCap
	_ *isotopo.InputFormat
	_ *isotopo.IsoReport
	_ *isotopo.IsoRouteCrowding
	_ *isotopo.Issue
	_ *isotopo.IssueDiff
	_ func(arg0 *isotopo.Document) []isotopo.Issue = isotopo.LabelOcclusionIssues
	_ *isotopo.Layout
	_ *isotopo.LayoutCap
	_ *isotopo.LayoutEngine
	_ func(arg0 context.Context, arg1 string, arg2 []byte, arg3 isotopo.LayoutEngine) (*isotopo.Document, error) = isotopo.LoadInput
	_ func(arg0 []isotopo.Field, arg1 string) []isotopo.Field                                                    = isotopo.LocalizeFields
	_ func(arg0 []isotopo.Issue, arg1 []isotopo.Issue) []isotopo.Issue                                           = isotopo.MarkRepairable
	_ func(arg0 *isotopo.Document) ([]byte, error)                                                               = isotopo.MarshalFragmentYAML
	_ func(arg0 *isotopo.Style, arg1 *isotopo.Style) *isotopo.Style                                              = isotopo.MergeStyle
	_ *isotopo.Node
	_ func(arg0 string, arg1 string, arg2 string) string = isotopo.NodeHTML
	_ func(arg0 []string) string                         = isotopo.NodesIndexHTML
	_ *isotopo.Outline
	_ *isotopo.Palette
	_ func(arg0 []byte) (*isotopo.Document, error)              = isotopo.Parse
	_ func(arg0 []byte) (*isotopo.Document, error)              = isotopo.ParseJSON
	_ func(arg0 []byte) (*isotopo.Document, error)              = isotopo.ParseYAML
	_ func(arg0 *isotopo.Document) map[string]*isotopo.Document = isotopo.PartFragments
	_ func(arg0 *isotopo.Document) []string                     = isotopo.PartIDs
	_ *isotopo.PartModel
	_ *isotopo.Patch
	_ *isotopo.Pattern
	_ *isotopo.Place
	_ *isotopo.PlanEdgeIssue
	_ func(arg0 *isotopo.Document) []isotopo.Issue = isotopo.PlanFootprintIssues
	_ *isotopo.PlanLabel
	_ *isotopo.PlanLabelConflict
	_ *isotopo.PlanLabelLine
	_ *isotopo.PlanLabelPlacement
	_ *isotopo.PlanPoint
	_ *isotopo.PlanReport
	_ *isotopo.PlanRouteConflict
	_ *isotopo.PlanRouteCrowding
	_ *isotopo.PrimitiveCap
	_ func(arg0 string, arg1 string) error                   = isotopo.Rasterize
	_ func(arg0 *isotopo.Document) isotopo.ReadabilityReport = isotopo.Readability
	_ *isotopo.ReadabilityReport
	_ func(arg0 *isotopo.Node, arg1 *isotopo.Theme) string = isotopo.Render
	_ func(arg0 *isotopo.Document) map[string]string       = isotopo.RenderDocument
	_ *isotopo.RenderOpts
	_ func(arg0 *isotopo.Document) map[string]string                                                         = isotopo.RenderParts
	_ func(arg0 *isotopo.Node, arg1 *isotopo.Theme, arg2 *isotopo.Canvas, arg3 []*isotopo.Annotation) string = isotopo.RenderPlan
	_ func(arg0 *isotopo.Node, arg1 *isotopo.Theme, arg2 *isotopo.Canvas) (string, *isotopo.PlanReport)      = isotopo.RenderPlanAnnotated
	_ *isotopo.RenderReport
	_ func(arg0 *isotopo.Document) isotopo.SceneResult                                                                                   = isotopo.RenderScene
	_ func(arg0 *isotopo.Document) isotopo.SceneResult                                                                                   = isotopo.RenderSceneWithInteraction
	_ func(arg0 *isotopo.Document) (isotopo.SceneResult, isotopo.RenderReport)                                                           = isotopo.RenderSceneWithReport
	_ func(arg0 string, arg1 []byte) (string, []isotopo.Issue, error)                                                                    = isotopo.RenderSource
	_ func(arg0 *isotopo.Document, arg1 []string) (string, error)                                                                        = isotopo.RenderSubgraph
	_ func(arg0 *isotopo.Node, arg1 *isotopo.Theme, arg2 *isotopo.Canvas, arg3 []*isotopo.Annotation) string                             = isotopo.RenderWithCanvas
	_ func(arg0 *isotopo.Node, arg1 *isotopo.Theme, arg2 *isotopo.Canvas, arg3 []*isotopo.Annotation) (string, []isotopo.ConnectorRoute) = isotopo.RenderWithRouteInfo
	_ func(arg0 *isotopo.Document) (int, []string)                                                                                       = isotopo.RepairAndReport
	_ *isotopo.RepairOptions
	_ func(arg0 *isotopo.Document) (*isotopo.Document, int)                                = isotopo.RepairScene
	_ func(arg0 string, arg1 []byte) ([]byte, []string, error)                             = isotopo.RepairSource
	_ func(arg0 string, arg1 []byte, arg2 isotopo.RepairOptions) ([]byte, []string, error) = isotopo.RepairSourceWithOptions
	_ *isotopo.ReportDefect
	_ func(arg0 *isotopo.Document) map[string][3]float64                                                   = isotopo.ResolveAllOffsets
	_ func(arg0 *isotopo.Document, arg1 string) map[string][3]float64                                      = isotopo.ResolveChildOffsets
	_ func(arg0 *isotopo.Document, arg1 string) (float64, float64, float64, bool)                          = isotopo.ResolvePartGeom
	_ func(arg0 *isotopo.Document, arg1 string) (float64, float64, float64, bool)                          = isotopo.ResolvePartOffset
	_ func(arg0 *isotopo.Document, arg1 string) *isotopo.Style                                             = isotopo.ResolvePartStyle
	_ func(arg0 *isotopo.Theme, arg1 string, arg2 string, arg3 *isotopo.Style) *isotopo.Style              = isotopo.ResolveStyle
	_ func(arg0 *isotopo.Theme, arg1 string, arg2 string, arg3 string, arg4 *isotopo.Style) *isotopo.Style = isotopo.ResolveStyleWithRole
	_ func(arg0 *isotopo.Document) []isotopo.Issue                                                         = isotopo.RoundedSideIgnoredIssues
	_ func(arg0 *isotopo.Document) bool                                                                    = isotopo.SceneIsAuto
	_ func(arg0 *isotopo.Document) bool                                                                    = isotopo.SceneNeedsFreeze
	_ *isotopo.SceneResult
	_ *isotopo.ScreenLabel
	_ *isotopo.ScreenLabelLine
	_ *isotopo.ScreenLabelRect
	_ *isotopo.Severity
	_ *isotopo.ShapeCap
	_ *isotopo.Stack
	_ *isotopo.Stroke
	_ *isotopo.StrokeLayer
	_ *isotopo.Style
	_ *isotopo.StyleKeyGroup
	_ *isotopo.Text
	_ *isotopo.Theme
	_ *isotopo.ThemeCap
	_ func(arg0 string) string                                                 = isotopo.ThemeDescription
	_ func() []string                                                          = isotopo.ThemeNames
	_ func(arg0 string, arg1 string, arg2 string, arg3 string) string          = isotopo.TopologyHTML
	_ func(arg0 *d2target.Diagram, arg1 *isotopo.RenderOpts) *isotopo.Document = isotopo.Translate
	_ func(arg0 []byte) []isotopo.Issue                                        = isotopo.UnknownKeyIssues
	_ func(arg0 *isotopo.Document) []isotopo.Issue                             = isotopo.Validate
	_ func(arg0 *isotopo.Document) []isotopo.Issue                             = isotopo.VisualContrastIssues
	_ func(arg0 *isotopo.Document) []isotopo.Issue                             = isotopo.VisualLint
	_ func(arg0 []isotopo.PartModel, arg1 string, arg2 float64) string         = isotopo.WorldDropTarget
	_ *isotopo.WorldPoint
	_ interface{ Scene() *isotopo.Node } = (*isotopo.Document)(nil)
)

func TestPublicConstants(t *testing.T) {
	if isotopo.BgDots != "dots" {
		t.Fatal("BgDots changed")
	}
	if isotopo.BgGrid != "grid" {
		t.Fatal("BgGrid changed")
	}
	if isotopo.BgHatch != "hatch" {
		t.Fatal("BgHatch changed")
	}
	if isotopo.BgSolid != "solid" {
		t.Fatal("BgSolid changed")
	}
	if isotopo.BgTransparent != "transparent" {
		t.Fatal("BgTransparent changed")
	}
	if isotopo.LayoutDagre != "dagre" {
		t.Fatal("LayoutDagre changed")
	}
	if isotopo.LayoutELK != "elk" {
		t.Fatal("LayoutELK changed")
	}
	if isotopo.SeverityError != "error" {
		t.Fatal("SeverityError changed")
	}
	if isotopo.SeverityWarning != "warning" {
		t.Fatal("SeverityWarning changed")
	}
}
func TestRoleNamesAssignmentReachesConsumers(t *testing.T) {
	old := isotopo.RoleNames
	defer func() { isotopo.RoleNames = old }()
	isotopo.RoleNames = []string{"custom-role"}
	if !reflect.DeepEqual(isotopo.CapabilityReport().Roles, isotopo.RoleNames) {
		t.Fatal("capabilities read a stale copy of RoleNames")
	}
	doc, err := isotopo.ParseYAML([]byte("nodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: a, shape: rectangle, role: custom-role}\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, issue := range isotopo.Validate(doc) {
		if strings.Contains(issue.Message, "unknown role") {
			t.Fatal(issue)
		}
	}
	isotopo.RoleNames = []string{"another-role"}
	found := false
	for _, issue := range isotopo.Validate(doc) {
		if strings.Contains(issue.Message, "unknown role") {
			found = true
		}
	}
	if !found {
		t.Fatal("validation did not observe replacement of RoleNames")
	}
}
func TestPublicDocumentMethodsAndRoundTrip(t *testing.T) {
	src := []byte("nodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: a, shape: rectangle, label: API}\n")
	doc, err := isotopo.ParseYAML(src)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Scene() != doc.Nodes["scene"] {
		t.Fatal("Scene must return the original node")
	}
	before := isotopo.RenderSceneWithInteraction(doc)
	if before.SVG == "" || len(before.Model) == 0 {
		t.Fatal("public scene API returned no drawing/model")
	}
	data, err := yaml.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	round, err := isotopo.ParseYAML(data)
	if err != nil {
		t.Fatal(err)
	}
	if after := isotopo.RenderSceneWithInteraction(round); !reflect.DeepEqual(before, after) {
		t.Fatal("YAML round trip changed the submitted scene")
	}
}

var _ func(*isotopo.Document) error = isotopo.ResolveModelAssets
