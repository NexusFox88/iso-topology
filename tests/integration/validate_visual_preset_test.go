package integration_test

import (
	"testing"

	"github.com/MarkovWangRR/iso-topology/internal/diagnostics"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
)

// A preset that supplies a dark top + a part with light text must read as HIGH
// contrast. Before the fix the preset fill was invisible here → default mid-blue
// fill → false low-contrast warning.
func TestVisualContrast_PresetFillResolved(t *testing.T) {
	doc := &model.Document{
		Theme: &model.Theme{Presets: map[string]*model.Style{
			"dark": {Palette: &model.Palette{Top: "#1A1A1A"}},
		}},
		Nodes: map[string]*model.Node{
			"scene": {Shape: "composite", Parts: []*model.CompositePart{
				{ID: "box", Shape: "rectangle", Preset: "dark", Label: "Hi",
					Style: &model.Style{Text: &model.Text{Color: "#FFFFFF"}}},
			}},
		},
	}
	if hasWarning(diagnostics.VisualContrastIssues(doc), "low contrast between top fill") {
		t.Errorf("preset dark top vs white text is high-contrast; should not warn")
	}
}

// A gradient top has no solid `top`; the checker must read the gradient's
// representative stop, not fall through to the default fill.
func TestVisualContrast_GradientFillResolved(t *testing.T) {
	doc := &model.Document{
		Nodes: map[string]*model.Node{
			"scene": {Shape: "composite", Parts: []*model.CompositePart{
				{ID: "hero", Shape: "rectangle", Label: "Core",
					Style: &model.Style{
						Palette: &model.Palette{TopGradient: &model.FaceGradient{From: "#101010", To: "#000000"}},
						Text:    &model.Text{Color: "#FFFFFF"},
					}},
			}},
		},
	}
	if hasWarning(diagnostics.VisualContrastIssues(doc), "low contrast between top fill") {
		t.Errorf("gradient dark top vs white text is high-contrast; should not warn")
	}
}

// A white card on a light-grey canvas is separated by its drop shadow, not by
// top-fill contrast — the background check must not fire. The same card WITHOUT
// any separator must still warn (the check still catches genuine vanishing).
func TestVisualContrast_ShadowSeparatedNotFlagged(t *testing.T) {
	mk := func(withShadow bool) *model.Document {
		st := &model.Style{Palette: &model.Palette{Top: "#FFFFFF"}}
		if withShadow {
			st.Effects = &model.Effects{DropShadow: &model.DropShadow{Dy: 16, Blur: 22, Color: "#00000033"}}
		}
		return &model.Document{
			Canvas: &model.Canvas{Background: "#F2F3F5"},
			Nodes: map[string]*model.Node{
				"scene": {Shape: "composite", Parts: []*model.CompositePart{
					{ID: "card", Shape: "rectangle", Style: st},
				}},
			},
		}
	}
	if hasWarning(diagnostics.VisualContrastIssues(mk(true)), "indistinguishable from canvas") {
		t.Errorf("shadowed card is separated from the canvas; should not warn")
	}
	if !hasWarning(diagnostics.VisualContrastIssues(mk(false)), "indistinguishable from canvas") {
		t.Errorf("unshadowed near-bg card should still warn (genuine catch)")
	}
}

// A part with no label must not be checked for top-fill-vs-text contrast.
func TestVisualContrast_NoLabelNoTextCheck(t *testing.T) {
	doc := &model.Document{
		Nodes: map[string]*model.Node{
			"scene": {Shape: "composite", Parts: []*model.CompositePart{
				// near-identical fill/text, but no label → no text check
				{ID: "chip", Shape: "rectangle",
					Style: &model.Style{Palette: &model.Palette{Top: "#E0E0E0"}, Text: &model.Text{Color: "#D8D8D8"}}},
			}},
		},
	}
	if hasWarning(diagnostics.VisualContrastIssues(doc), "low contrast between top fill") {
		t.Errorf("label-less part should not trigger fill-vs-text contrast warning")
	}
}
