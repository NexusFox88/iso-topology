package render

import (
	"testing"

	"github.com/NexusFox88/iso-topology/iso25d"
)

func TestReadingInlayNeedsOpaqueBody(t *testing.T) {
	marks := &iso25d.FaceSurface{Details: []iso25d.FaceDetail{{Kind: "inset", X: .2, Y: .2, W: .6, H: .6, Fill: "#eee"}}}
	o := iso25d.ConvertOpts{Width: 190, Depth: 156, Height: 24, CornerRadius: 6, FaceSplit: true, FaceSurfaces: map[string]*iso25d.FaceSurface{"left": marks}}
	p := routePaint("rectangle", o, true)
	if p.Uncertain || len(p.Polygons) != 3 || len(marks.Details) != 1 {
		t.Fatalf("opaque detail lost coverage or mutated source: %v", p.Uncertain)
	}
	if !routePaint("rectangle", o, false).Uncertain {
		t.Fatal("authored detail coverage changed")
	}
	o.Opacity = .5
	if v := routePaint("rectangle", o, true); v.Uncertain || len(v.Polygons) != 0 {
		t.Fatal("inlay inside a translucent group cannot hide a wire")
	}
	o.Opacity = 1
	o.LeftFill = "none"
	if !routePaint("rectangle", o, true).Uncertain {
		t.Fatal("unknown detail coverage on transparent face")
	}
}
