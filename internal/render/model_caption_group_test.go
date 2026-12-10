package render

import (
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/typography"
	"math"
	"testing"
)

func TestModelCaptionStaysWithNodeOnAncestorTray(t *testing.T) {
	infos := []scene.PartInfo{
		{Id: "outer", Shape: "rectangle", W: 1200, D: 1200, H: 10, IsSubstrate: true},
		{Id: "inner", ParentID: "outer", Shape: "rectangle", W: 800, D: 800, H: 10, OffWX: 150, OffWY: 150, OffWZ: 10, IsSubstrate: true},
		{Id: "gpu", ParentID: "inner", Shape: "model", W: 120, D: 90, H: 45, OffWX: 450, OffWY: 450, OffWZ: 20, ScreenLabel: "Inference pool", LabelFamily: "Source Sans Pro", LabelWeight: "600", LabelFontSize: 18},
		{Id: "peer", ParentID: "inner", Shape: "rectangle", W: 120, D: 90, H: 45, OffWX: 690, OffWY: 450, OffWZ: 20},
	}
	var labels []typography.ScreenLabel
	_, rects := InjectScreenLabelsWithInfo(`<svg xmlns="http://www.w3.org/2000/svg" width="2400" height="1400" viewBox="0 0 2400 1400"></svg>`, infos, nil, &labels)
	if len(labels) != 1 || len(rects) != 1 {
		t.Fatal("lost caption")
	}
	owner := routing.PartScreenRects(infos)[2]
	box := rects[0]
	distance := math.Hypot(math.Max(0, math.Max(owner.X0-box.X1, box.X0-owner.X1)), math.Max(0, math.Max(owner.Y0-box.Y1, box.Y0-owner.Y1)))
	if distance > 20 {
		t.Fatalf("caption ejected from supporting tray: distance %.1f, label %+v, owner %+v", distance, box, owner)
	}
	if labels[0].PartID != "gpu" {
		t.Fatal("lost node association")
	}
	// Explicit horizontal captions on ordinary nodes need the same support
	// semantics; default on-face labels are unaffected.
	infos[2].Shape = "rectangle"
	_, legacy := InjectScreenLabelsWithInfo(`<svg width="2400" height="1400"></svg>`, infos, nil, nil)
	if legacy[0] != box {
		t.Fatal("ordinary horizontal caption lost its supporting tray")
	}
}
