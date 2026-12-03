package layout_test

import (
	"encoding/json"
	"fmt"
	"math"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
)

func ringScene(count int, gap float64, heterogeneous bool) *model.Node {
	parts := []*model.CompositePart{part("hub", 140, 100, 24)}
	for i := 0; i < count; i++ {
		w, d := 100.0, 100.0
		if heterogeneous {
			w, d = 60+float64(i%4)*70, 80+float64((i+2)%3)*60
		}
		parts = append(parts, part(fmt.Sprintf("s%d", i), w, d, 16))
	}
	return &model.Node{Shape: "composite", Layout: &model.Layout{Mode: "ring", Gap: fp(gap)}, Parts: parts}
}

func assertRingClearance(t *testing.T, n *model.Node, gap float64) {
	t.Helper()
	for i, a := range n.Parts {
		for _, b := range n.Parts[i+1:] {
			dx := math.Max(b.Offset.WX-a.Offset.WX-a.Geom.W, a.Offset.WX-b.Offset.WX-b.Geom.W)
			dy := math.Max(b.Offset.WY-a.Offset.WY-a.Geom.D, a.Offset.WY-b.Offset.WY-b.Geom.D)
			if got := math.Max(dx, dy); got < gap-1e-8 {
				t.Fatalf("%s / %s clearance %.4f, want at least %.4f", a.ID, b.ID, got, gap)
			}
		}
	}
}

func TestLayoutRingMeasuredClearance(t *testing.T) {
	for _, count := range []int{1, 2, 3, 4, 6, 8, 12, 24} {
		for _, gap := range []float64{0, .5, 2} {
			for _, heterogeneous := range []bool{false, true} {
				t.Run(fmt.Sprintf("n%d/gap%g/mixed%t", count, gap, heterogeneous), func(t *testing.T) {
					n := ringScene(count, gap, heterogeneous)
					if issues := layout.ApplyLayout(n, &model.Canvas{GridStep: 40}); len(issues) != 0 {
						t.Fatalf("unexpected issues: %v", issues)
					}
					assertRingClearance(t, n, gap*40)
				})
			}
		}
	}
}

func TestLayoutRingEditSequencePreservesSource(t *testing.T) {
	n := ringScene(8, 1, true)
	canvas := &model.Canvas{GridStep: 40}
	// Add, resize, remove, then restore the original structure. Each preview
	// must measure current content, not retain stale radii or bake coordinates.
	for step := 0; step < 5; step++ {
		switch step {
		case 1:
			n.Parts = append(n.Parts, part("new-service", 340, 190, 16))
		case 2:
			n.Parts[len(n.Parts)-1].Geom.W = 520
		case 3:
			n.Parts = n.Parts[:len(n.Parts)-1]
		case 4:
			n.Parts = n.Parts[:5]
		}
		before, _ := json.Marshal(n)
		first := layout.ResolvedLayout(n, canvas)
		assertRingClearance(t, first, 40)
		second := layout.ResolvedLayout(n, canvas)
		one, _ := json.Marshal(first)
		two, _ := json.Marshal(second)
		after, _ := json.Marshal(n)
		if string(before) != string(after) {
			t.Fatalf("step %d: preview mutated authored source", step)
		}
		if string(one) != string(two) {
			t.Fatalf("step %d: repeated layout is not deterministic", step)
		}
	}
}

func TestLayoutRingNestedBoundsAndAuthorDelta(t *testing.T) {
	n := ringScene(12, 1, true)
	g := &model.CompositePart{ID: "group", Shape: "group", Layout: n.Layout, Parts: n.Parts}
	root := &model.Node{Shape: "composite", Parts: []*model.CompositePart{g}}
	resolved := layout.ResolvedLayout(root, &model.Canvas{GridStep: 40}).Parts[0]
	for _, p := range resolved.Parts {
		if p.Offset.WX < 40-1e-8 || p.Offset.WY < 40-1e-8 ||
			p.Offset.WX+p.Geom.W > resolved.Geom.W-40+1e-8 ||
			p.Offset.WY+p.Geom.D > resolved.Geom.D-40+1e-8 {
			t.Fatalf("%s escapes auto-sized group", p.ID)
		}
	}
	// Fine-tune offsets retain their existing additive meaning, even when an
	// author intentionally overrides the automatic clearance.
	g.Parts[3].Offset = &model.WorldPoint{WX: 7, WY: -5, WZ: 9}
	shifted := layout.ResolvedLayout(root, &model.Canvas{GridStep: 40}).Parts[0]
	a, b := resolved.Parts[3].Offset, shifted.Parts[3].Offset
	if math.Abs(b.WX-a.WX-7) > 1e-8 || math.Abs(b.WY-a.WY+5) > 1e-8 || b.WZ != 9 {
		t.Fatalf("author delta lost: before %+v, after %+v", a, b)
	}
}
