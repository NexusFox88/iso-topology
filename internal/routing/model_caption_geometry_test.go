package routing

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/iso25d"
	"github.com/NexusFox88/iso-topology/meshasset"
	"testing"
)

func TestModelCaptionUsesStrokeInsteadOfDiagonalBounds(t *testing.T) {
	owner := geometry.ScreenRect{X0: 200, Y0: 100, X1: 300, Y1: 180}
	strokes := []ConnectorTextStroke{{A: [2]float64{0, 0}, B: [2]float64{800, 1600}, Radius: 4}}
	blocked := func(r geometry.ScreenRect) bool { return ConnectorTextStrokeHits(r, strokes) || r.Intersects(owner) }
	x, y, ok := PlaceModelCaptionClear(80, 20, owner, 210, 194, blocked)
	box := geometry.ScreenRect{X0: x, Y0: y, X1: x + 80, Y1: y + 20}
	if !ok || blocked(box) {
		t.Fatalf("caption obscures actual ink: %+v", box)
	}
	// The preferred caption is inside the diagonal's huge AABB but clear of its ink.
	if x != 210 || y != 194 {
		t.Fatalf("empty diagonal bounds displaced caption: %+v", box)
	}
	_, _, ok = PlaceModelCaptionClear(80, 20, owner, 210, 194, func(geometry.ScreenRect) bool { return true })
	if ok {
		t.Fatal("exhausted search incorrectly declares clearance")
	}
}

func TestModelCaptionBodyUsesFacesAndBoundaryClearance(t *testing.T) {
	diamond := geometry.ScreenRegion{{{100, 0}, {200, 50}, {100, 100}, {0, 50}}}
	for _, tc := range []struct {
		name string
		box  geometry.ScreenRect
		hit  bool
	}{
		{"empty bounding corner", geometry.ScreenRect{X0: 0, Y0: 0, X1: 20, Y1: 10}, false},
		{"inside", geometry.ScreenRect{X0: 90, Y0: 45, X1: 110, Y1: 55}, true},
		{"contains body", geometry.ScreenRect{X0: -5, Y0: -5, X1: 205, Y1: 105}, true},
		{"crosses face edges", geometry.ScreenRect{X0: 95, Y0: -10, X1: 105, Y1: 110}, true},
		{"outside boundary with small gap", geometry.ScreenRect{X0: 99, Y0: -2, X1: 101, Y1: -1}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ModelCaptionBodyHits(tc.box, diamond); got != tc.hit {
				t.Fatalf("hit=%v want %v", got, tc.hit)
			}
		})
	}
}

func TestModelCaptionProtectionAllowsClippedDetails(t *testing.T) {
	p := iso25d.CompositePart{Shape: "cylinder", Opts: iso25d.ConvertOpts{FaceSurfaces: map[string]*iso25d.FaceSurface{"left": {Details: []iso25d.FaceDetail{{Kind: "divider", W: 1, H: .1}}}}}}
	protection := ScreenLabelProtection{ModelPrecise: true}
	ProtectScreenLabelContent([]iso25d.CompositePart{p}, nil, &protection)
	if protection.ModelUncertain {
		t.Fatal("clipped detail disabled precise model labels")
	}
	if !protection.Uncertain {
		t.Fatal("ordinary legacy policy changed")
	}
	p.Opts.ShadowColor = "#000"
	protection = ScreenLabelProtection{ModelPrecise: true}
	ProtectScreenLabelContent([]iso25d.CompositePart{p}, nil, &protection)
	if !protection.ModelUncertain {
		t.Fatal("unbounded effect was ignored")
	}
}

func TestModelCaptionKeepsLegacyFontEnvelopeLocal(t *testing.T) {
	parts := []iso25d.CompositePart{{Shape: "rectangle", Opts: iso25d.ConvertOpts{Width: 160, Depth: 100, Height: 30, Label: "Legacy label"}}}
	infos := []scene.PartInfo{{Id: "peer", Shape: "rectangle", W: 160, D: 100, H: 30}}
	protection := ScreenLabelProtection{ModelPrecise: true}
	ProtectScreenLabelContent(parts, infos, &protection)
	if !protection.Uncertain || protection.ModelUncertain {
		t.Fatal("legacy uncertainty escaped its producer")
	}
	bounds := PartScreenRects(infos)[0]
	found := false
	for _, r := range protection.ModelRects {
		found = found || r == bounds
	}
	if !found {
		t.Fatal("unknown font lost its conservative body envelope")
	}
	protection = ScreenLabelProtection{ModelPrecise: true}
	ProtectScreenLabelContent(parts, nil, &protection)
	if !protection.ModelUncertain {
		t.Fatal("missing producer bounds did not fall back")
	}
}

func TestAssemblyCaptionMountAvoidsRaisedDecorations(t *testing.T) {
	a := &meshasset.Assembly{Parts: []meshasset.AssemblyPart{{ID: "body", Fixed: meshasset.Vec3{0, 0, 30}}, {ID: "badge", Fixed: meshasset.Vec3{12, 12, 4}, Align: meshasset.Vec3{.5, .5, 1}}}}
	m, e := meshasset.BuildAssembly(a, meshasset.Vec3{160, 112, 40})
	if e != nil {
		t.Fatal(e)
	}
	body := iso25d.ShapeBody("model", iso25d.ConvertOpts{Model: m, Width: 160, Depth: 112, Height: 40})
	anchor, ok := ModelCaptionMount(&body)
	if !ok || anchor[2] != 30 {
		t.Fatal("small decoration changed label mounting plane", anchor)
	}
	x, y := geometry.ProjectIso(anchor[0], anchor[1], anchor[2])
	box := geometry.ScreenRect{X0: x - 25, Y0: y - 10, X1: x + 25, Y1: y + 10}
	if ModelCaptionFits(&body, anchor[2], box) {
		t.Fatal("caption painted across raised decoration")
	}
	a.Parts = a.Parts[:1]
	m, e = meshasset.BuildAssembly(a, meshasset.Vec3{160, 112, 40})
	if e != nil {
		t.Fatal(e)
	}
	body = iso25d.ShapeBody("model", iso25d.ConvertOpts{Model: m, Width: 160, Depth: 112, Height: 40})
	if !ModelCaptionFits(&body, 30, box) {
		t.Fatal("clear real surface rejected")
	}
}
