package integration_test

import (
	"testing"

	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
)

func lbl(id string) *model.CompositePart {
	sz := 11.0
	return model.WithCompositePartState(&model.CompositePart{
		Shape: "iso_text", Label: id,
		Offset: &model.WorldPoint{WX: 10, WY: 100, WZ: 0},
		Style:  &model.Style{Text: &model.Text{Size: &sz}},
	}, true, false, false, "")
}

func tallNodeAt(wx, wy float64) *model.CompositePart {
	return &model.CompositePart{
		Shape: "rectangle", Label: "N",
		Geom:   &model.Geom{W: 60, D: 30, H: 120},
		Offset: &model.WorldPoint{WX: wx, WY: wy, WZ: 0},
	}
}

func TestOcclusion_LiftsCoveredLabel(t *testing.T) {
	label := lbl("Lane")
	cover := tallNodeAt(0, 90) // overlaps the label's projected box, painted later
	out := scene.ResolveGroupLabelOcclusion([]*model.CompositePart{label, cover})
	if out[len(out)-1] != label {
		t.Fatalf("an occluded group label must be repainted last; order = %v",
			[]string{out[0].Label, out[1].Label})
	}
}

func TestOcclusion_LeavesClearLabelInPlace(t *testing.T) {
	label := lbl("Lane")
	far := tallNodeAt(900, 900) // nowhere near the label, no occlusion
	out := scene.ResolveGroupLabelOcclusion([]*model.CompositePart{label, far})
	if out[0] != label {
		t.Fatal("a label that nothing covers must keep its original position")
	}
}

func TestOcclusion_SubstrateNeverOccludes(t *testing.T) {
	label := lbl("Lane")
	slab := tallNodeAt(0, 90)
	(*model.CompositePartIsSubstrate(slab)) = true // the slab a label sits on is not an occluder
	slab.Shape = "group"
	out := scene.ResolveGroupLabelOcclusion([]*model.CompositePart{label, slab})
	if out[0] != label {
		t.Fatal("a substrate/slab under the label must not count as occlusion")
	}
}
