package integration_test

import (
	"math"
	"math/rand"
	"reflect"
	"testing"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
	"github.com/MarkovWangRR/iso-topology/internal/render"
	routingpkg "github.com/MarkovWangRR/iso-topology/internal/routing"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
	"github.com/MarkovWangRR/iso-topology/internal/typography"
	"github.com/MarkovWangRR/iso-topology/iso25d"
)

func compactTestPlacement(index int, x, y float64) routingpkg.ScreenLabelPlacement {
	b := typography.LayoutScreenText("Label", "Source Sans Pro", "600", 16)
	b.Width, b.Height = 60, 20
	return routingpkg.ScreenLabelPlacement{Index: index, Block: b, X: x, Y: y}
}

func TestScreenLabelCompactionKeepsWholeScene(t *testing.T) {
	bodies := []geometry.ScreenRect{{X0: 0, Y0: 0, X1: 100, Y1: 80}, {X0: 200, Y0: 0, X1: 300, Y1: 80}}
	// First label's old distance ladder skips a legal gap after this obstacle.
	static := append(append([]geometry.ScreenRect(nil), bodies...), geometry.ScreenRect{X0: 0, Y0: 95, X1: 100, Y1: 145})
	labels := []routingpkg.ScreenLabelPlacement{compactTestPlacement(0, 20, 176), compactTestPlacement(1, 220, 90)}
	before := append([]routingpkg.ScreenLabelPlacement(nil), labels...)
	routingpkg.CompactScreenLabels(labels, bodies, static, routingpkg.ScreenLabelProtection{})
	if math.Abs(labels[0].Y-151.02) > 1e-8 {
		t.Fatalf("did not use nearer legal gap: %+v", labels[0].Rect())
	}
	if !reflect.DeepEqual(labels[1], before[1]) {
		t.Fatal("early improvement displaced an already clean peer")
	}
	for i, p := range labels {
		obs := append([]geometry.ScreenRect(nil), static...)
		for j, l := range labels {
			if i != j {
				obs = append(obs, l.Rect())
			}
		}
		if geometry.Collides(p.Rect(), obs) {
			t.Fatal("compaction introduced an overlap")
		}
	}
}

func TestScreenLabelCompactionDirections(t *testing.T) {
	bodies := []geometry.ScreenRect{{X0: 0, Y0: 0, X1: 100, Y1: 80}}
	for _, c := range []struct {
		name               string
		x, y, wantX, wantY float64
	}{
		{"below", 20, 176, 20, 90}, {"above", 20, -116, 20, -30},
		{"right", 196, 30, 110, 30}, {"left", -156, 30, -70, 30},
	} {
		t.Run(c.name, func(t *testing.T) {
			labels := []routingpkg.ScreenLabelPlacement{compactTestPlacement(0, c.x, c.y)}
			routingpkg.CompactScreenLabels(labels, bodies, bodies, routingpkg.ScreenLabelProtection{})
			if labels[0].X != c.wantX || labels[0].Y != c.wantY {
				t.Fatalf("wrong side/alignment: %+v", labels[0].Rect())
			}
		})
	}
	// A clean preferred spot can happen to align with a cardinal ray for a
	// very thin part. Identity of the preferred choice, not an epsilon guess,
	// keeps it fixed and avoids preparing expensive geometry.
	labels := []routingpkg.ScreenLabelPlacement{compactTestPlacement(0, 20, 94)}
	labels[0].Preferred = true
	routingpkg.CompactScreenLabels(labels, bodies, bodies, routingpkg.ScreenLabelProtection{Prepare: func(*routingpkg.ScreenLabelProtection) { t.Fatal("prepared a clean preferred label") }})
	if labels[0].Y != 94 {
		t.Fatal("clean preferred label moved")
	}
	for _, vertical := range []bool{true, false} {
		p := compactTestPlacement(0, 20.006, 176.006)
		p.Block.Width, p.Block.Height = 60.01, 20.01
		p.Block.Lines = append([]typography.ScreenTextLine(nil), p.Block.Lines...)
		p.Block.Lines[0].Baseline = 8.006
		if !vertical {
			p.X, p.Y = 196.006, 30.006
		}
		before := render.ObserveScreenLabel(0, scene.PartInfo{}, p.Block, p.X+p.Block.Width/2, p.Y, "Source Sans Pro", "600")
		labels := []routingpkg.ScreenLabelPlacement{p}
		fractionalBodies := []geometry.ScreenRect{{X0: .015, Y0: .015, X1: 100.015, Y1: 80.015}}
		routingpkg.CompactScreenLabels(labels, fractionalBodies, fractionalBodies, routingpkg.ScreenLabelProtection{})
		a := labels[0]
		if a.X == p.X && a.Y == p.Y {
			t.Fatal("fractional fixture did not exercise a move")
		}
		after := render.ObserveScreenLabel(0, scene.PartInfo{}, a.Block, a.X+a.Block.Width/2, a.Y, "Source Sans Pro", "600")
		if vertical && before.Lines[0].X != after.Lines[0].X || !vertical && before.Lines[0].Baseline != after.Lines[0].Baseline {
			t.Fatal("unchanged axis shifted after rectangle rounding")
		}
	}
}

func TestScreenLabelCompactionProtectsLateLabelsAndUnknowns(t *testing.T) {
	bodies := []geometry.ScreenRect{{X0: 0, Y0: 0, X1: 100, Y1: 80}, {X0: 200, Y0: 0, X1: 300, Y1: 80}}
	base := []routingpkg.ScreenLabelPlacement{compactTestPlacement(0, 20, 176), compactTestPlacement(1, 20, 110)}
	labels := append([]routingpkg.ScreenLabelPlacement(nil), base...)
	routingpkg.CompactScreenLabels(labels, bodies, bodies, routingpkg.ScreenLabelProtection{})
	if labels[0].Y != 136.02 || !reflect.DeepEqual(labels[1], base[1]) {
		t.Fatal("later label's reserved space was stolen")
	}
	for _, unknown := range []bool{false, true} {
		labels = append([]routingpkg.ScreenLabelPlacement(nil), base...)
		if unknown {
			labels[1].Block.Font = nil
		}
		before := append([]routingpkg.ScreenLabelPlacement(nil), labels...)
		routingpkg.CompactScreenLabels(labels, bodies, bodies, routingpkg.ScreenLabelProtection{Uncertain: !unknown})
		if !reflect.DeepEqual(labels, before) {
			t.Fatal("unmeasured envelope was treated as safe")
		}
	}
	labels = append([]routingpkg.ScreenLabelPlacement(nil), base[:1]...)
	guard := geometry.ScreenRect{X0: 0, Y0: 85, X1: 100, Y1: 150}
	routingpkg.CompactScreenLabels(labels, bodies, bodies, routingpkg.ScreenLabelProtection{Rects: []geometry.ScreenRect{guard}})
	if labels[0].Y != 156.02 {
		t.Fatal("producer guard ignored")
	}
}

func TestScreenLabelCompactionIndependentMatrix(t *testing.T) {
	rng := rand.New(rand.NewSource(261012))
	improved := 0
	for trial := 0; trial < 500; trial++ {
		var bodies []geometry.ScreenRect
		var labels []routingpkg.ScreenLabelPlacement
		for j := 0; j < 8; j++ {
			x, y := rng.Float64()*900-450, rng.Float64()*600-300
			bodies = append(bodies, geometry.ScreenRect{X0: x, Y0: y, X1: x + 60 + rng.Float64()*100, Y1: y + 40 + rng.Float64()*70})
		}
		obstacles := append([]geometry.ScreenRect(nil), bodies...)
		for i, b := range bodies {
			p := compactTestPlacement(i, 0, 0)
			p.X, p.Y = routingpkg.PlaceTextBox(p.Block.Width, p.Block.Height, b, b.Cx()-30, b.Y1+10, 0, 0, obstacles)
			labels = append(labels, p)
			obstacles = append(obstacles, p.Rect())
		}
		before := append([]routingpkg.ScreenLabelPlacement(nil), labels...)
		routingpkg.CompactScreenLabels(labels, bodies, bodies, routingpkg.ScreenLabelProtection{})
		repeat := append([]routingpkg.ScreenLabelPlacement(nil), before...)
		routingpkg.CompactScreenLabels(repeat, bodies, bodies, routingpkg.ScreenLabelProtection{})
		if !reflect.DeepEqual(labels, repeat) {
			t.Fatal("non-deterministic")
		}
		distance := func(a, b geometry.ScreenRect) float64 {
			dx := math.Max(0, math.Max(a.X0-b.X1, b.X0-a.X1))
			dy := math.Max(0, math.Max(a.Y0-b.Y1, b.Y0-a.Y1))
			return math.Sqrt(dx*dx + dy*dy)
		}
		for i, p := range labels {
			a, z := p.Rect(), before[i].Rect()
			owner := bodies[i]
			if a == z {
				continue
			}
			improved++
			if distance(a, owner) >= distance(z, owner)-.99 {
				t.Fatal("moved without meaningful owner improvement")
			}
			for j, b := range bodies {
				if a.X0 < b.X1+6 && a.X1 > b.X0-6 && a.Y0 < b.Y1+6 && a.Y1 > b.Y0-6 {
					t.Fatalf("trial %d new body overlap", trial)
				}
				if j != i && distance(a, b)-distance(a, owner) < distance(z, b)-distance(z, owner)-.011 {
					t.Fatal("worse peer association")
				}
			}
			for j, l := range labels {
				if j == i {
					continue
				}
				b := l.Rect()
				if a.X0 < b.X1+6 && a.X1 > b.X0-6 && a.Y0 < b.Y1+6 && a.Y1 > b.Y0-6 {
					t.Fatal("new label overlap")
				}
			}
		}
	}
	if improved < 100 {
		t.Fatalf("only %d improvements; corpus no longer exercises compaction", improved)
	}
	t.Logf("improved %d labels across 500 scenes", improved)
}

func TestScreenLabelCompactionEmitterAndProtection(t *testing.T) {
	p := screenTestInfo("Label", 16, "600")
	infos := []scene.PartInfo{p}
	owner := routingpkg.PartScreenRects(infos)[0]
	obstacle := geometry.ScreenRect{X0: owner.X0 - 30, Y0: owner.Y1 + 4, X1: owner.X1 + 30, Y1: owner.Y1 + 53}
	svg, _ := render.InjectScreenLabels(screenTestSVG, infos, []geometry.ScreenRect{obstacle})
	rect := screenTestLabels(t, svg)[0].Rects[0]
	if math.Abs(rect.Y-(geometry.SvgCoord(obstacle.Y1+6.02))) > 1e-8 {
		t.Fatal("emitter did not use compact result")
	}
	var records []typography.ScreenLabel
	same, _ := render.InjectScreenLabelsWithInfo(screenTestSVG, infos, []geometry.ScreenRect{obstacle}, &records)
	if svg != same || records[0].Bounds.Y != rect.Y {
		t.Fatal("collected and emitted compact geometry diverged")
	}
	for _, routing := range []string{"straight", "orthogonal", "bezier"} {
		t.Run(routing, func(t *testing.T) {
			infos := []scene.PartInfo{{Id: "a", W: 100, D: 80, H: 20}, {Id: "b", W: 100, D: 80, H: 20, OffWX: 300, OffWY: 80}}
			width := 28.0
			protection := routingpkg.ScreenLabelProtection{}
			rc := &render.RouteCollector{}
			render.InjectCompositeConnectors(screenTestSVG, []*model.Connector{{From: "a.right", To: "b.left", Routing: routing, Arrow: "triangle", Stroke: &model.Stroke{Width: &width}}}, infos, nil, 0, rc, false, &protection)
			if len(rc.Routes) != 1 || len(protection.Rects) < 2 {
				t.Fatal("missing connector protection")
			}
			d := rc.Routes[0].Drawing
			contains := func(x, y float64) bool {
				for _, b := range protection.Rects {
					if x >= b.X0 && x <= b.X1 && y >= b.Y0 && y <= b.Y1 {
						return true
					}
				}
				return false
			}
			for _, pt := range d.Arrow {
				if !contains(pt[0], pt[1]) {
					t.Fatal("arrow not protected")
				}
			}
			if d.Kind == "quadratic" {
				for k := 0; k <= 100; k++ {
					v := float64(k) / 100
					u := 1 - v
					x := u*u*d.Points[0][0] + 2*u*v*d.Points[1][0] + v*v*d.Points[2][0]
					y := u*u*d.Points[0][1] + 2*u*v*d.Points[1][1] + v*v*d.Points[2][1]
					if !contains(x, y) {
						t.Fatal("curve not protected")
					}
				}
			}
		})
	}
	protection := routingpkg.ScreenLabelProtection{}
	routingpkg.ProtectScreenLabelContent([]iso25d.CompositePart{{Shape: "rectangle", Opts: iso25d.ConvertOpts{Width: 100, Depth: 80, Height: 20, Label: "Unknown font"}}}, infos, &protection)
	if !protection.Uncertain {
		t.Fatal("unbound top-face text was certified")
	}
}

func BenchmarkScreenLabelCompaction(b *testing.B) {
	for _, n := range []int{100, 1000} {
		name := "100"
		if n == 1000 {
			name = "1000"
		}
		b.Run(name, func(b *testing.B) {
			bodies := make([]geometry.ScreenRect, n)
			base := make([]routingpkg.ScreenLabelPlacement, n)
			for i := range bodies {
				x, y := float64(i%25)*180, float64(i/25)*240
				bodies[i] = geometry.ScreenRect{X0: x, Y0: y, X1: x + 100, Y1: y + 80}
				base[i] = compactTestPlacement(i, x+20, y+176)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				labels := append([]routingpkg.ScreenLabelPlacement(nil), base...)
				routingpkg.CompactScreenLabels(labels, bodies, bodies, routingpkg.ScreenLabelProtection{})
			}
		})
	}
}
