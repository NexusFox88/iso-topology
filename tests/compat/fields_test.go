package compat_test

import (
	"encoding/json"
	isotopo "github.com/MarkovWangRR/iso-topology"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestPublicStructFields(t *testing.T) {
	types := map[string]reflect.Type{
		"AnchorPoint":                 reflect.TypeFor[isotopo.AnchorPoint](),
		"Annotation":                  reflect.TypeFor[isotopo.Annotation](),
		"Backglow":                    reflect.TypeFor[isotopo.Backglow](),
		"BodyOcclusion":               reflect.TypeFor[isotopo.BodyOcclusion](),
		"Canvas":                      reflect.TypeFor[isotopo.Canvas](),
		"Capabilities":                reflect.TypeFor[isotopo.Capabilities](),
		"ColorStop":                   reflect.TypeFor[isotopo.ColorStop](),
		"CompositePart":               reflect.TypeFor[isotopo.CompositePart](),
		"CompositionFinding":          reflect.TypeFor[isotopo.CompositionFinding](),
		"CompositionReport":           reflect.TypeFor[isotopo.CompositionReport](),
		"ConnectionPort":              reflect.TypeFor[isotopo.ConnectionPort](),
		"Connector":                   reflect.TypeFor[isotopo.Connector](),
		"ConnectorArrowVisibility":    reflect.TypeFor[isotopo.ConnectorArrowVisibility](),
		"ConnectorAttachmentWorld":    reflect.TypeFor[isotopo.ConnectorAttachmentWorld](),
		"ConnectorAttachments":        reflect.TypeFor[isotopo.ConnectorAttachments](),
		"ConnectorBodyCoverage":       reflect.TypeFor[isotopo.ConnectorBodyCoverage](),
		"ConnectorCollisionReport":    reflect.TypeFor[isotopo.ConnectorCollisionReport](),
		"ConnectorCompositing":        reflect.TypeFor[isotopo.ConnectorCompositing](),
		"ConnectorCoverSpan":          reflect.TypeFor[isotopo.ConnectorCoverSpan](),
		"ConnectorDepthSpan":          reflect.TypeFor[isotopo.ConnectorDepthSpan](),
		"ConnectorDrawing":            reflect.TypeFor[isotopo.ConnectorDrawing](),
		"ConnectorEditSpan":           reflect.TypeFor[isotopo.ConnectorEditSpan](),
		"ConnectorEndpointAttachment": reflect.TypeFor[isotopo.ConnectorEndpointAttachment](),
		"ConnectorInteriorInterval":   reflect.TypeFor[isotopo.ConnectorInteriorInterval](),
		"ConnectorLabel":              reflect.TypeFor[isotopo.ConnectorLabel](),
		"ConnectorLabelConflict":      reflect.TypeFor[isotopo.ConnectorLabelConflict](),
		"ConnectorLabelRecord":        reflect.TypeFor[isotopo.ConnectorLabelRecord](),
		"ConnectorPenetration":        reflect.TypeFor[isotopo.ConnectorPenetration](),
		"ConnectorProvenance":         reflect.TypeFor[isotopo.ConnectorProvenance](),
		"ConnectorRoute":              reflect.TypeFor[isotopo.ConnectorRoute](),
		"ConnectorSegmentProvenance":  reflect.TypeFor[isotopo.ConnectorSegmentProvenance](),
		"ConnectorSourceInterval":     reflect.TypeFor[isotopo.ConnectorSourceInterval](),
		"ConnectorSpatialVisibility":  reflect.TypeFor[isotopo.ConnectorSpatialVisibility](),
		"ConnectorTypography":         reflect.TypeFor[isotopo.ConnectorTypography](),
		"Content":                     reflect.TypeFor[isotopo.Content](),
		"ContentFitObservation":       reflect.TypeFor[isotopo.ContentFitObservation](),
		"Direction":                   reflect.TypeFor[isotopo.Direction](),
		"Document":                    reflect.TypeFor[isotopo.Document](),
		"DropShadow":                  reflect.TypeFor[isotopo.DropShadow](),
		"EditOp":                      reflect.TypeFor[isotopo.EditOp](),
		"EffectItem":                  reflect.TypeFor[isotopo.EffectItem](),
		"Effects":                     reflect.TypeFor[isotopo.Effects](),
		"FaceGradient":                reflect.TypeFor[isotopo.FaceGradient](),
		"FacePattern":                 reflect.TypeFor[isotopo.FacePattern](),
		"FaceStyle":                   reflect.TypeFor[isotopo.FaceStyle](),
		"Field":                       reflect.TypeFor[isotopo.Field](),
		"FillSpec":                    reflect.TypeFor[isotopo.FillSpec](),
		"Geom":                        reflect.TypeFor[isotopo.Geom](),
		"Grain":                       reflect.TypeFor[isotopo.Grain](),
		"GridPos":                     reflect.TypeFor[isotopo.GridPos](),
		"IconCap":                     reflect.TypeFor[isotopo.IconCap](),
		"InputFormat":                 reflect.TypeFor[isotopo.InputFormat](),
		"IsoReport":                   reflect.TypeFor[isotopo.IsoReport](),
		"IsoRouteCrowding":            reflect.TypeFor[isotopo.IsoRouteCrowding](),
		"Issue":                       reflect.TypeFor[isotopo.Issue](),
		"IssueDiff":                   reflect.TypeFor[isotopo.IssueDiff](),
		"Layout":                      reflect.TypeFor[isotopo.Layout](),
		"LayoutCap":                   reflect.TypeFor[isotopo.LayoutCap](),
		"Node":                        reflect.TypeFor[isotopo.Node](),
		"Outline":                     reflect.TypeFor[isotopo.Outline](),
		"Palette":                     reflect.TypeFor[isotopo.Palette](),
		"PartModel":                   reflect.TypeFor[isotopo.PartModel](),
		"Patch":                       reflect.TypeFor[isotopo.Patch](),
		"Pattern":                     reflect.TypeFor[isotopo.Pattern](),
		"Place":                       reflect.TypeFor[isotopo.Place](),
		"PlanEdgeIssue":               reflect.TypeFor[isotopo.PlanEdgeIssue](),
		"PlanLabel":                   reflect.TypeFor[isotopo.PlanLabel](),
		"PlanLabelConflict":           reflect.TypeFor[isotopo.PlanLabelConflict](),
		"PlanLabelLine":               reflect.TypeFor[isotopo.PlanLabelLine](),
		"PlanLabelPlacement":          reflect.TypeFor[isotopo.PlanLabelPlacement](),
		"PlanPoint":                   reflect.TypeFor[isotopo.PlanPoint](),
		"PlanReport":                  reflect.TypeFor[isotopo.PlanReport](),
		"PlanRouteConflict":           reflect.TypeFor[isotopo.PlanRouteConflict](),
		"PlanRouteCrowding":           reflect.TypeFor[isotopo.PlanRouteCrowding](),
		"PrimitiveCap":                reflect.TypeFor[isotopo.PrimitiveCap](),
		"ReadabilityReport":           reflect.TypeFor[isotopo.ReadabilityReport](),
		"RenderOpts":                  reflect.TypeFor[isotopo.RenderOpts](),
		"RenderReport":                reflect.TypeFor[isotopo.RenderReport](),
		"RepairOptions":               reflect.TypeFor[isotopo.RepairOptions](),
		"ReportDefect":                reflect.TypeFor[isotopo.ReportDefect](),
		"SceneResult":                 reflect.TypeFor[isotopo.SceneResult](),
		"ScreenLabel":                 reflect.TypeFor[isotopo.ScreenLabel](),
		"ScreenLabelLine":             reflect.TypeFor[isotopo.ScreenLabelLine](),
		"ScreenLabelRect":             reflect.TypeFor[isotopo.ScreenLabelRect](),
		"ShapeCap":                    reflect.TypeFor[isotopo.ShapeCap](),
		"Stack":                       reflect.TypeFor[isotopo.Stack](),
		"Stroke":                      reflect.TypeFor[isotopo.Stroke](),
		"StrokeLayer":                 reflect.TypeFor[isotopo.StrokeLayer](),
		"Style":                       reflect.TypeFor[isotopo.Style](),
		"StyleKeyGroup":               reflect.TypeFor[isotopo.StyleKeyGroup](),
		"Text":                        reflect.TypeFor[isotopo.Text](),
		"Theme":                       reflect.TypeFor[isotopo.Theme](),
		"ThemeCap":                    reflect.TypeFor[isotopo.ThemeCap](),
		"WorldPoint":                  reflect.TypeFor[isotopo.WorldPoint](),
	}
	data, err := os.ReadFile("testdata/public_fields.json")
	if err != nil {
		t.Fatal(err)
	}
	type field struct {
		Name, Type, Tag string
		Anonymous       bool
	}
	var want map[string][]field
	if err := json.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}
	for name, typ := range types {
		t.Run(name, func(t *testing.T) {
			var got []field
			for i := 0; i < typ.NumField(); i++ {
				f := typ.Field(i)
				if !f.IsExported() {
					continue
				}
				// Package-qualified implementation paths are not part of a field's source type.
				typeName := strings.ReplaceAll(f.Type.String(), "isotopo.", "")
				typeName = strings.ReplaceAll(typeName, "d2input.", "")
				typeName = strings.ReplaceAll(typeName, "interface {}", "any")
				got = append(got, field{f.Name, typeName, string(f.Tag), f.Anonymous})
			}
			if !reflect.DeepEqual(got, want[name]) {
				t.Fatalf("public fields or serialization tags changed:\ngot  %#v\nwant %#v", got, want[name])
			}
		})
	}
}
