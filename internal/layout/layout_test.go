package layout_test

import (
	"math"
	"strings"
	"testing"

	"github.com/MarkovWangRR/iso-topology/internal/diagnostics"
	"github.com/MarkovWangRR/iso-topology/internal/layout"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/style"
)

func fp(v float64) *float64 { return &v }

func part(id string, w, d, h float64) *model.CompositePart {
	return &model.CompositePart{ID: id, Shape: "rectangle", Geom: &model.Geom{W: w, D: d, H: h}}
}

func solveScene(t *testing.T, parts []*model.CompositePart) []model.Issue {
	t.Helper()
	n := &model.Node{Shape: "composite", Parts: parts}
	return layout.ApplyLayout(n, &model.Canvas{GridStep: 40})
}

func at(t *testing.T, p *model.CompositePart, wx, wy, wz float64) {
	t.Helper()
	gx, gy, gz := 0.0, 0.0, 0.0
	if p.Offset != nil {
		gx, gy, gz = p.Offset.WX, p.Offset.WY, p.Offset.WZ
	}
	if math.Abs(gx-wx) > 0.01 || math.Abs(gy-wy) > 0.01 || math.Abs(gz-wz) > 0.01 {
		t.Fatalf("%s at (%.1f, %.1f, %.1f), want (%.1f, %.1f, %.1f)", p.ID, gx, gy, gz, wx, wy, wz)
	}
}

func TestPlaceRightOfAlignsCenter(t *testing.T) {
	a := part("a", 100, 100, 40)
	b := part("b", 60, 60, 20)
	b.Place = &model.Place{RightOf: "a", Gap: fp(2)}
	issues := solveScene(t, []*model.CompositePart{a, b})
	if len(issues) != 0 {
		t.Fatalf("unexpected issues: %v", issues)
	}
	// x = 100 + 2*40; y centers within a's depth: (100-60)/2.
	at(t, b, 180, 20, 0)
}

func TestPlacePerAxisGaps(t *testing.T) {
	a := part("a", 100, 100, 40)
	b := part("b", 100, 100, 40)
	b.Place = &model.Place{RightOf: "a", InFrontOf: "a", Gap: fp(1), GapX: fp(3), GapY: fp(0)}
	solveScene(t, []*model.CompositePart{a, b})
	at(t, b, 100+120, 100+0, 0)
}

func TestPlaceAboveSitsFlushAndCenters(t *testing.T) {
	base := part("base", 120, 120, 50)
	top := part("top", 60, 60, 20)
	top.Place = &model.Place{Above: "base"}
	issues := solveScene(t, []*model.CompositePart{base, top})
	if len(issues) != 0 {
		t.Fatalf("unexpected issues: %v", issues)
	}
	// z = base height; x/y centered on base footprint.
	at(t, top, 30, 30, 50)
}

func TestPlaceAboveChainsAndKeepsDelta(t *testing.T) {
	base := part("base", 100, 100, 40)
	mid := part("mid", 100, 100, 30)
	mid.Place = &model.Place{Above: "base"}
	top := part("top", 100, 100, 10)
	top.Place = &model.Place{Above: "mid"}
	top.Offset = &model.WorldPoint{WZ: 5} // author delta stacks on the solved z
	solveScene(t, []*model.CompositePart{base, mid, top})
	at(t, mid, 0, 0, 40)
	at(t, top, 0, 0, 75)
}

func TestPlaceDanglingRefSuggests(t *testing.T) {
	a := part("a", 100, 100, 40)
	b := part("b", 100, 100, 40)
	b.Place = &model.Place{RightOf: "aa"}
	issues := solveScene(t, []*model.CompositePart{a, b})
	if len(issues) == 0 || issues[0].Severity != model.SeverityError || issues[0].Suggest != "a" {
		t.Fatalf("want dangling-ref error suggesting %q, got %v", "a", issues)
	}
}

func TestPlaceCycleErrors(t *testing.T) {
	a := part("a", 100, 100, 40)
	b := part("b", 100, 100, 40)
	a.Place = &model.Place{RightOf: "b"}
	b.Place = &model.Place{RightOf: "a"}
	issues := solveScene(t, []*model.CompositePart{a, b})
	found := false
	for _, i := range issues {
		if i.Severity == model.SeverityError && strings.Contains(i.Message, "cycle") {
			found = true
		}
	}
	if !found {
		t.Fatalf("want cycle error, got %v", issues)
	}
}

func TestLayoutRowAutosizesGroup(t *testing.T) {
	g := &model.CompositePart{
		ID: "g", Shape: "group",
		Layout: &model.Layout{Mode: "row", Gap: fp(1)},
		Parts:  []*model.CompositePart{part("c1", 80, 80, 10), part("c2", 80, 120, 10)},
	}
	solveScene(t, []*model.CompositePart{g})
	// padding defaults to gap (1 cell = 40): content 80+40+80 wide,
	// 120 deep → group 280 × 200.
	if g.Geom.W != 280 || g.Geom.D != 200 {
		t.Fatalf("group autosize = %v × %v, want 280 × 200", g.Geom.W, g.Geom.D)
	}
	// c1 center-aligned in the 120 track: y = 40 + 20.
	at(t, g.Parts[0], 40, 60, 0)
	at(t, g.Parts[1], 160, 40, 0)
}

func TestLayoutRingGeometry(t *testing.T) {
	hub := part("hub", 100, 100, 40)
	sats := []*model.CompositePart{
		part("s1", 60, 60, 10), part("s2", 60, 60, 10),
		part("s3", 60, 60, 10), part("s4", 60, 60, 10),
	}
	n := &model.Node{
		Shape:  "composite",
		Layout: &model.Layout{Mode: "ring", Gap: fp(1)},
		Parts:  append([]*model.CompositePart{hub}, sats...),
	}
	if issues := layout.ApplyLayout(n, &model.Canvas{GridStep: 40}); len(issues) != 0 {
		t.Fatalf("unexpected issues: %v", issues)
	}
	// Radius = (100+60)/2 + 40 = 120. First satellite is straight back
	// (-y) of the hub centre; all four sit at exactly R from it.
	hubCx := hub.Offset.WX + 50
	hubCy := hub.Offset.WY + 50
	for i, s := range sats {
		cx := s.Offset.WX + 30
		cy := s.Offset.WY + 30
		dist := math.Hypot(cx-hubCx, cy-hubCy)
		if math.Abs(dist-120) > 0.01 {
			t.Fatalf("satellite %d at distance %.2f, want 120", i+1, dist)
		}
	}
	if math.Abs((sats[0].Offset.WY+30)-(hubCy-120)) > 0.01 {
		t.Fatalf("first satellite should sit straight behind the hub")
	}
}

func TestOverlapWarningNamesPair(t *testing.T) {
	a := part("a", 100, 100, 40)
	b := part("b", 100, 100, 40)
	b.Place = &model.Place{RightOf: "a", Gap: fp(0)}
	b.Offset = &model.WorldPoint{WX: -50} // delta drags b back over a
	issues := solveScene(t, []*model.CompositePart{a, b})
	found := false
	for _, i := range issues {
		if i.Severity == model.SeverityWarning && strings.Contains(i.Message, `"b" overlaps sibling "a"`) {
			found = true
		}
	}
	if !found {
		t.Fatalf("want overlap warning naming the pair, got %v", issues)
	}
}

func TestPureOffsetDocumentsUntouched(t *testing.T) {
	a := part("a", 100, 100, 40)
	a.Offset = &model.WorldPoint{WX: 123, WY: 456}
	solveScene(t, []*model.CompositePart{a})
	at(t, a, 123, 456, 0)
}

func TestPresetCascade(t *testing.T) {
	w := 2.0
	theme := &model.Theme{
		Style: model.Style{Palette: &model.Palette{Top: "#AAA", Left: "#BBB"}},
		Presets: map[string]*model.Style{
			"hero": {
				Palette: &model.Palette{Top: "#FFF"},
				Stroke:  &model.Stroke{Color: "#111", Width: &w},
			},
		},
	}
	// preset overrides theme; node style overrides preset.
	got := style.ResolveStyle(theme, "rectangle", "hero", &model.Style{Stroke: &model.Stroke{Color: "#222"}})
	if got.Palette.Top != "#FFF" || got.Palette.Left != "#BBB" {
		t.Fatalf("palette merge wrong: %+v", got.Palette)
	}
	if got.Stroke.Color != "#222" || got.Stroke.Width == nil || *got.Stroke.Width != 2 {
		t.Fatalf("stroke merge wrong: %+v", got.Stroke)
	}
}

func TestValidateUnknownPresetSuggests(t *testing.T) {
	doc := &model.Document{
		Theme: &model.Theme{Presets: map[string]*model.Style{"satellite": {}}},
		Nodes: map[string]*model.Node{
			"scene": {Shape: "composite", Parts: []*model.CompositePart{
				{ID: "a", Shape: "rectangle", Preset: "satelite"},
			}},
		},
	}
	issues := diagnostics.Validate(doc)
	found := false
	for _, i := range issues {
		if i.Severity == model.SeverityError && i.Suggest == "satellite" {
			found = true
		}
	}
	if !found {
		t.Fatalf("want unknown-preset error suggesting satellite, got %v", issues)
	}
}

func TestGhostPartsExemptFromOverlap(t *testing.T) {
	wf := true
	base := part("base", 200, 200, 10)
	frame := part("frame", 180, 180, 1)
	frame.Place = &model.Place{Above: "base"}
	frame.Style = &model.Style{Palette: &model.Palette{Top: "none", Left: "none", Right: "none"}}
	wire := part("wire", 100, 100, 30)
	wire.Place = &model.Place{Above: "base"}
	wire.Style = &model.Style{Effects: &model.Effects{Wireframe: &wf}}
	solid := part("solid", 100, 100, 8)
	solid.Place = &model.Place{Above: "base"}
	issues := solveScene(t, []*model.CompositePart{base, frame, wire, solid})
	for _, i := range issues {
		if i.Severity == model.SeverityWarning && strings.Contains(i.Message, "overlaps") {
			t.Fatalf("ghost parts must not trigger overlap warnings, got %v", i)
		}
	}
}

// A group with no authored geom.w/d and explicit-offset children (e.g. one
// frozen by a drag) must still auto-size its slab to wrap them, so nodes added
// or dragged in never stick out past the substrate.
func TestAutosizeManualGroupWrapsChildren(t *testing.T) {
	two := &model.Node{Shape: "composite", Parts: []*model.CompositePart{{
		ID: "g", Shape: "group", Geom: &model.Geom{H: 14},
		Parts: []*model.CompositePart{
			{ID: "a", Shape: "rectangle", Geom: &model.Geom{W: 80, D: 80, H: 20}, Offset: &model.WorldPoint{WX: 40, WY: 40}},
			{ID: "b", Shape: "rectangle", Geom: &model.Geom{W: 80, D: 80, H: 20}, Offset: &model.WorldPoint{WX: 160, WY: 40}},
		},
	}}}
	layout.ApplyLayout(two, nil)
	if two.Parts[0].Geom.W <= 0 || two.Parts[0].Geom.D <= 0 {
		t.Fatalf("manual group should gain a wrapping footprint, got %+v", two.Parts[0].Geom)
	}
	// adding a third child grows it
	w2 := two.Parts[0].Geom.W
	three := &model.Node{Shape: "composite", Parts: []*model.CompositePart{{
		ID: "g", Shape: "group", Geom: &model.Geom{H: 14},
		Parts: []*model.CompositePart{
			{ID: "a", Shape: "rectangle", Geom: &model.Geom{W: 80, D: 80, H: 20}, Offset: &model.WorldPoint{WX: 40, WY: 40}},
			{ID: "b", Shape: "rectangle", Geom: &model.Geom{W: 80, D: 80, H: 20}, Offset: &model.WorldPoint{WX: 160, WY: 40}},
			{ID: "c", Shape: "rectangle", Geom: &model.Geom{W: 80, D: 80, H: 20}, Offset: &model.WorldPoint{WX: 280, WY: 40}},
		},
	}}}
	layout.ApplyLayout(three, nil)
	if three.Parts[0].Geom.W <= w2 {
		t.Fatalf("adding a child should widen the slab: was %.0f now %.0f", w2, three.Parts[0].Geom.W)
	}
}

// A group with AUTHORED geom.w/d must NOT be auto-resized (author intent wins).
func TestAuthoredGroupFootprintRespected(t *testing.T) {
	n := &model.Node{Shape: "composite", Parts: []*model.CompositePart{{
		ID: "g", Shape: "group", Geom: &model.Geom{W: 360, D: 220, H: 6},
		Parts: []*model.CompositePart{
			{ID: "a", Shape: "rectangle", Geom: &model.Geom{W: 110, D: 90, H: 30}, Offset: &model.WorldPoint{WX: 30, WY: 30}},
		},
	}}}
	layout.ApplyLayout(n, nil)
	if n.Parts[0].Geom.W != 360 || n.Parts[0].Geom.D != 220 {
		t.Fatalf("authored footprint must be kept, got %.0fx%.0f", n.Parts[0].Geom.W, n.Parts[0].Geom.D)
	}
}
