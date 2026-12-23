package integration_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/style"
)

func ptr64(f float64) *float64 { return &f }

func hasWarning(issues []model.Issue, substr string) bool {
	for _, iss := range issues {
		if iss.Severity == model.SeverityWarning && strings.Contains(iss.Message, substr) {
			return true
		}
	}
	return false
}

func hasError(issues []model.Issue, substr string) bool {
	for _, iss := range issues {
		if iss.Severity == model.SeverityError && strings.Contains(iss.Message, substr) {
			return true
		}
	}
	return false
}

func TestVisualContrast_TextLowContrast(t *testing.T) {
	// White fill vs mid-grey text → ratio in [1.5, 3.0): low but still legible,
	// so a WARNING (not the invisible-text error).
	doc := &model.Document{
		Nodes: map[string]*model.Node{
			"scene": {
				Shape: "composite",
				Parts: []*model.CompositePart{
					{
						ID:    "box",
						Shape: "rectangle",
						Label: "Hi", // fill-vs-text contrast only applies to a labelled face
						Style: &model.Style{
							Palette: &model.Palette{Top: "#FFFFFF"},
							Text:    &model.Text{Color: "#9AA0A6"},
						},
					},
				},
			},
		},
	}
	issues := diagnostics.VisualContrastIssues(doc)
	if !hasWarning(issues, "low contrast between top fill") {
		t.Errorf("expected low-contrast warning, got: %v", issues)
	}
	if hasError(issues, "low contrast between top fill") {
		t.Errorf("legible-but-low contrast must be a warning, not an error: %v", issues)
	}
}

// A node styled via the v3.3 `faces.top` override (NOT palette) must have its
// REAL fill read — the bug was that contrast was checked against the default
// light fill, so dark-on-dark via faces passed silently.
func TestVisualContrast_FacesTopFillIsRead(t *testing.T) {
	doc := &model.Document{
		Nodes: map[string]*model.Node{
			"scene": {Shape: "composite", Parts: []*model.CompositePart{{
				ID: "box", Shape: "rectangle", Label: "Hi",
				Style: &model.Style{
					Faces: map[string]*model.FaceStyle{"top": {Fill: &model.FillSpec{Kind: "solid", Color: "#14242E"}}},
					Text:  &model.Text{Color: "#1E293B"}, // dark text on the dark faces fill
				},
			}}},
		},
	}
	issues := diagnostics.VisualContrastIssues(doc)
	if !hasError(issues, "low contrast between top fill #14242E") {
		t.Errorf("dark text on a faces-set dark fill must be a contrast ERROR, got: %v", issues)
	}
}

// A light sheen highlight over an otherwise-dark gradient top face leaves the
// label readable on the dark majority — it is a warning, never an error.
func TestVisualContrast_SheenGradientStaysWarning(t *testing.T) {
	doc := &model.Document{
		Nodes: map[string]*model.Node{
			"scene": {Shape: "composite", Parts: []*model.CompositePart{{
				ID: "box", Shape: "rectangle", Label: "Hi",
				Style: &model.Style{
					Faces: map[string]*model.FaceStyle{"top": {Fill: &model.FillSpec{Kind: "linearGradient", Stops: []model.ColorStop{
						{Offset: 0, Color: "#F3FCF9"}, // light sheen
						{Offset: 1, Color: "#1B2330"}, // dark base
					}}}},
					Text: &model.Text{Color: "#EAF0F8"}, // light text: invisible on the sheen, readable on the base
				},
			}}},
		},
	}
	issues := diagnostics.VisualContrastIssues(doc)
	if hasError(issues, "low contrast between top fill") {
		t.Errorf("a sheen highlight with a readable base must not be an error: %v", issues)
	}
}

func TestVisualContrast_NodeVsBackground(t *testing.T) {
	// Node fill nearly same as canvas background → ratio < 1.5
	doc := &model.Document{
		Canvas: &model.Canvas{Background: "#F8FAFC"},
		Nodes: map[string]*model.Node{
			"scene": {
				Shape: "composite",
				Parts: []*model.CompositePart{
					{
						ID:    "box",
						Shape: "rectangle",
						Style: &model.Style{
							Palette: &model.Palette{Top: "#F8FAFC"},
						},
					},
				},
			},
		},
	}
	issues := diagnostics.VisualContrastIssues(doc)
	if !hasWarning(issues, "indistinguishable from canvas background") {
		t.Errorf("expected background contrast warning, got: %v", issues)
	}
}

func TestVisualContrast_GroupVsChild(t *testing.T) {
	// Group fill #AAAAAA, child fill #AAAAAB — nearly identical → ratio < 1.3
	doc := &model.Document{
		Nodes: map[string]*model.Node{
			"scene": {
				Shape: "composite",
				Parts: []*model.CompositePart{
					{
						ID:    "grp",
						Shape: "group",
						Style: &model.Style{Palette: &model.Palette{Top: "#AAAAAA"}},
						Parts: []*model.CompositePart{
							{
								ID:    "child",
								Shape: "rectangle",
								Style: &model.Style{Palette: &model.Palette{Top: "#AAAAAB"}},
							},
						},
					},
				},
			},
		},
	}
	issues := diagnostics.VisualContrastIssues(doc)
	if !hasWarning(issues, "low contrast against group fill") {
		t.Errorf("expected group vs child contrast warning, got: %v", issues)
	}
}

func TestLabelIssues_Truncation(t *testing.T) {
	// geom.W = 1, so availPx ≈ 1*40*0.9*0.95 = 34px; label "ABCDEFGHIJ" = 70px
	doc := &model.Document{
		Nodes: map[string]*model.Node{
			"scene": {
				Shape: "composite",
				Parts: []*model.CompositePart{
					{
						ID:    "p1",
						Shape: "rectangle",
						Label: "ABCDEFGHIJ", // 10 chars * 7 = 70px > 34px
						Geom:  &model.Geom{W: 1},
					},
				},
			},
		},
	}
	issues := diagnostics.LabelIssues(doc)
	if !hasWarning(issues, "label may be truncated") {
		t.Errorf("expected truncation warning, got: %v", issues)
	}
}

func TestLabelIssues_TooLong(t *testing.T) {
	longLabel := strings.Repeat("A", 41)
	doc := &model.Document{
		Nodes: map[string]*model.Node{
			"scene": {
				Shape: "composite",
				Parts: []*model.CompositePart{
					{
						ID:    "p1",
						Shape: "rectangle",
						Label: longLabel,
					},
				},
			},
		},
	}
	issues := diagnostics.LabelIssues(doc)
	if !hasWarning(issues, "label is long") {
		t.Errorf("expected long-label warning, got: %v", issues)
	}
}

func TestOutDegreeIssues(t *testing.T) {
	connectors := make([]*model.Connector, 5)
	for i := range connectors {
		connectors[i] = &model.Connector{From: "hub", To: "dst"}
	}
	doc := &model.Document{
		Nodes: map[string]*model.Node{
			"scene": {
				Shape:      "composite",
				Connectors: connectors,
			},
		},
	}
	issues := diagnostics.OutDegreeIssues(doc)
	if !hasWarning(issues, "outgoing connectors") {
		t.Errorf("expected out-degree warning, got: %v", issues)
	}
}

func TestConnectorTierIssues_PeerMismatch(t *testing.T) {
	// Two peer nodes given different wz, wired together: should warn.
	doc := &model.Document{
		Nodes: map[string]*model.Node{
			"scene": {
				Shape: "composite",
				Parts: []*model.CompositePart{
					{ID: "a", Shape: "rectangle", Offset: &model.WorldPoint{WZ: 0}},
					{ID: "b", Shape: "rectangle", Offset: &model.WorldPoint{WZ: 74}},
				},
				Connectors: []*model.Connector{{From: "a", To: "b", Routing: "orthogonal"}},
			},
		},
	}
	if issues := diagnostics.ConnectorTierIssues(doc); !hasWarning(issues, "different tiers") {
		t.Errorf("expected tier-mismatch warning, got: %v", issues)
	}
}

func TestConnectorTierIssues_Coplanar(t *testing.T) {
	// Same wz: no warning.
	doc := &model.Document{
		Nodes: map[string]*model.Node{
			"scene": {
				Shape: "composite",
				Parts: []*model.CompositePart{
					{ID: "a", Shape: "rectangle", Offset: &model.WorldPoint{WZ: 80}},
					{ID: "b", Shape: "rectangle", Offset: &model.WorldPoint{WZ: 80}},
				},
				Connectors: []*model.Connector{{From: "a", To: "b", Routing: "orthogonal"}},
			},
		},
	}
	if issues := diagnostics.ConnectorTierIssues(doc); hasWarning(issues, "different tiers") {
		t.Errorf("coplanar endpoints should not warn, got: %v", issues)
	}
}

func TestConnectorTierIssues_GroupElevation(t *testing.T) {
	// A node inside a group with geom.h is lifted by the substrate height;
	// wiring it to an outside ground node should warn (matches the renderer).
	doc := &model.Document{
		Nodes: map[string]*model.Node{
			"scene": {
				Shape: "composite",
				Parts: []*model.CompositePart{
					{ID: "ground", Shape: "rectangle"},
					{
						ID: "grp", Shape: "group", Geom: &model.Geom{H: 10},
						Parts: []*model.CompositePart{{ID: "inner", Shape: "rectangle"}},
					},
				},
				Connectors: []*model.Connector{{From: "ground", To: "inner", Routing: "orthogonal"}},
			},
		},
	}
	if issues := diagnostics.ConnectorTierIssues(doc); !hasWarning(issues, "different tiers") {
		t.Errorf("expected group-elevation tier warning, got: %v", issues)
	}
}

func TestNestingIssues(t *testing.T) {
	// scene(depth 0) → g1(1) → g2(2) → g3(3) → leaf(4) should trigger
	doc := &model.Document{
		Nodes: map[string]*model.Node{
			"scene": {
				Shape: "composite",
				Parts: []*model.CompositePart{
					{
						ID:    "g1",
						Shape: "group",
						Parts: []*model.CompositePart{
							{
								ID:    "g2",
								Shape: "group",
								Parts: []*model.CompositePart{
									{
										ID:    "g3",
										Shape: "group",
										Parts: []*model.CompositePart{
											{ID: "leaf", Shape: "rectangle"},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
	issues := diagnostics.NestingIssues(doc)
	if !hasWarning(issues, "nesting depth") {
		t.Errorf("expected nesting depth warning, got: %v", issues)
	}
}

func TestDiffIssues(t *testing.T) {
	a := model.Issue{Severity: model.SeverityError, Path: "nodes.scene.parts[x].shape", Message: "unknown shape"}
	b := model.Issue{Severity: model.SeverityWarning, Path: "nodes.scene.parts[y].label", Message: "label is long"}
	c := model.Issue{Severity: model.SeverityWarning, Path: "nodes.scene.parts[z].label", Message: "label may be truncated"}

	before := []model.Issue{a, b}
	after := []model.Issue{b, c}

	diff := diagnostics.DiffIssues(before, after)

	if len(diff.Fixed) != 1 || diff.Fixed[0].Message != a.Message {
		t.Errorf("Fixed: expected [%v], got %v", a, diff.Fixed)
	}
	if len(diff.New) != 1 || diff.New[0].Message != c.Message {
		t.Errorf("New: expected [%v], got %v", c, diff.New)
	}
	if len(diff.Remained) != 1 || diff.Remained[0].Message != b.Message {
		t.Errorf("Remained: expected [%v], got %v", b, diff.Remained)
	}
}

func TestDiffIssues_Empty(t *testing.T) {
	diff := diagnostics.DiffIssues(nil, nil)
	if len(diff.Fixed) != 0 || len(diff.New) != 0 || len(diff.Remained) != 0 {
		t.Errorf("unexpected non-empty diff: %v", diff)
	}
}

func mkClusterDoc(textColors []string, icons []string, preset string) *model.Document {
	parts := make([]*model.CompositePart, len(textColors))
	for i, tc := range textColors {
		parts[i] = &model.CompositePart{
			ID:    fmt.Sprintf("node%d", i),
			Shape: "rectangle",
			Label: "Label",
			Icon:  icons[i],
		}
		if preset != "" {
			parts[i].Preset = preset
		} else {
			// same fill+stroke bucket when no preset
			parts[i].Style = &model.Style{
				Palette: &model.Palette{Top: "#111827"},
				Stroke:  &model.Stroke{Color: "#22D3EE"},
				Text:    &model.Text{Color: tc},
			}
		}
		if preset != "" {
			parts[i].Style = &model.Style{Text: &model.Text{Color: tc}}
		}
	}
	return &model.Document{
		Nodes: map[string]*model.Node{
			"scene": {Shape: "composite", Parts: parts},
		},
	}
}

// Three nodes share the same preset; one has a different text color → outlier.
func TestStyleConsistency_TextColorOutlier(t *testing.T) {
	doc := mkClusterDoc(
		[]string{"#ffffff", "#ffffff", "#ff0000"},
		[]string{"iso://si/github/light", "iso://si/redis/light", "iso://si/redis/light"},
		"tool",
	)
	issues := diagnostics.StyleConsistencyIssues(doc)
	if !hasWarning(issues, "text color") {
		t.Errorf("expected text color outlier warning, got: %v", issues)
	}
}

// All nodes have the same text color → no spurious warning.
func TestStyleConsistency_NoFalsePositive(t *testing.T) {
	doc := mkClusterDoc(
		[]string{"#ffffff", "#ffffff", "#ffffff"},
		[]string{"iso://si/github/light", "iso://si/redis/light", "iso://si/postgres/light"},
		"tool",
	)
	issues := diagnostics.StyleConsistencyIssues(doc)
	if hasWarning(issues, "text color") {
		t.Errorf("unexpected text color warning when all colors match: %v", issues)
	}
}

// Majority of cluster uses /light icons; one uses /hex → outlier.
func TestStyleConsistency_IconSuffixOutlier(t *testing.T) {
	doc := mkClusterDoc(
		[]string{"#ffffff", "#ffffff", "#ffffff"},
		[]string{"iso://si/github/light", "iso://si/redis/light", "iso://si/postgres/3BE8F0"},
		"tool",
	)
	issues := diagnostics.StyleConsistencyIssues(doc)
	if !hasWarning(issues, "icon suffix") {
		t.Errorf("expected icon suffix outlier warning, got: %v", issues)
	}
}

// Only 1 node in a cluster → no issue (cluster too small to vote).
func TestStyleConsistency_SingletonCluster(t *testing.T) {
	doc := &model.Document{
		Nodes: map[string]*model.Node{
			"scene": {
				Shape: "composite",
				Parts: []*model.CompositePart{
					{ID: "a", Shape: "rectangle", Label: "A", Preset: "glass",
						Style: &model.Style{Text: &model.Text{Color: "#ff0000"}}},
				},
			},
		},
	}
	issues := diagnostics.StyleConsistencyIssues(doc)
	if hasWarning(issues, "text color") {
		t.Errorf("unexpected warning for singleton cluster: %v", issues)
	}
}

func TestParseHex(t *testing.T) {
	tests := []struct {
		in      string
		r, g, b uint8
		ok      bool
	}{
		{"#RRGGBB", 0, 0, 0, false},
		{"#E2E8F0", 0xE2, 0xE8, 0xF0, true},
		{"#fff", 0xFF, 0xFF, 0xFF, true},
		{"#000", 0x00, 0x00, 0x00, true},
		{"rgba(1,2,3)", 0, 0, 0, false},
		{"", 0, 0, 0, false},
	}
	for _, tc := range tests {
		r, g, b, ok := style.ParseHex(tc.in)
		if ok != tc.ok || r != tc.r || g != tc.g || b != tc.b {
			t.Errorf("parseHex(%q) = (%d,%d,%d,%v), want (%d,%d,%d,%v)", tc.in, r, g, b, ok, tc.r, tc.g, tc.b, tc.ok)
		}
	}
}

func TestCloudStyleGroupsAndCaptions(t *testing.T) {
	doc := mkClusterDoc([]string{"#ffffff", "#ffffff", "#ffffff", "#00ffff"}, make([]string, 4), "")
	doc.Canvas = &model.Canvas{IconMode: "face"}
	p := doc.Scene().Parts
	p[3].Shape = "group"
	if issues := diagnostics.StyleConsistencyIssues(doc); hasWarning(issues, "text color") {
		t.Fatalf("title compared with services: %v", issues)
	}
	p[2].Style.Text.Color = "#ff0000"
	if issues := diagnostics.StyleConsistencyIssues(doc); !hasWarning(issues, "text color") {
		t.Fatal("missed actual service caption inconsistency")
	}
}
