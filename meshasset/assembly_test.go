package meshasset

import (
	"fmt"
	"math"
	"reflect"
	"testing"
)

func assemblyFixture() *Assembly {
	return &Assembly{Parts: []AssemblyPart{
		{ID: "body", Size: Vec3{1, 1, .8}, Bevel: 2},
		{ID: "cap", Fixed: Vec3{0, 0, 4}, Inset: Vec3{6, 6, 0}, Align: Vec3{.5, .5, 1}, Bevel: 1, Color: "#516A80"},
		{ID: "badge", Parent: "cap", Fixed: Vec3{16, 16, 2}, Inset: Vec3{4, 4, 0}, Align: Vec3{1, 1, 1}, Shape: "cylinder"},
	}}
}

func TestAssemblyRebuildAndDefaults(t *testing.T) {
	a := assemblyFixture()
	for _, dims := range []Vec3{{160, 112, 48}, {240, 160, 72}, {112, 112, 32}} {
		m, err := BuildAssembly(a, dims)
		if err != nil {
			t.Fatal(err)
		}
		if err = m.Validate(); err != nil {
			t.Fatal(err)
		}
		if m.Size() != dims {
			t.Fatal("layout frame changed")
		}
		replay, err := BuildAssembly(a, dims)
		if err != nil || !reflect.DeepEqual(m, replay) {
			t.Fatal("nondeterministic geometry")
		}
		// Material 1 is the cap: physical thickness and inset stay fixed on resize.
		low, high := math.Inf(1), math.Inf(-1)
		for _, tr := range m.Triangles {
			if tr.Material == 1 {
				for _, i := range tr.Vertices {
					low = math.Min(low, m.Positions[i][2])
					high = math.Max(high, m.Positions[i][2])
				}
			}
		}
		if math.Abs(high-low-4) > 1e-8 {
			t.Fatal("cap thickness stretched", high-low)
		}
	}
}

func TestAssemblyRejectsInvalidGraphAndGeometry(t *testing.T) {
	for _, change := range []func(*Assembly){
		func(a *Assembly) { a.Parts[0].Parent = "badge" },
		func(a *Assembly) { a.Parts[0].Parent = "missing" },
		func(a *Assembly) { a.Parts[1].ID = "body" },
		func(a *Assembly) { a.Parts[1].Fixed[2] = 500 },
		func(a *Assembly) { a.Parts[1].Bevel = 2 },
		func(a *Assembly) { a.Parts[0].Size[0] = math.NaN() },
		func(a *Assembly) { a.Color = "javascript:bad" },
		func(a *Assembly) { a.Finish = "unknown" },
	} {
		a := assemblyFixture()
		change(a)
		if _, err := BuildAssembly(a, Vec3{160, 112, 48}); err == nil {
			t.Fatal("invalid assembly accepted")
		}
	}
}

func TestAssemblyDependencyDepthAndMaterialIsolation(t *testing.T) {
	// The depth bound must also apply when parents precede their children.
	a := &Assembly{}
	for i := 0; i < 17; i++ {
		p := AssemblyPart{ID: fmt.Sprint(i)}
		if i > 0 {
			p.Parent = fmt.Sprint(i - 1)
		}
		a.Parts = append(a.Parts, p)
	}
	if _, e := BuildAssembly(a, Vec3{100, 100, 40}); e == nil {
		t.Fatal("parent-first graph bypassed depth bound")
	}
	a = assemblyFixture()
	first, e := BuildAssembly(a, Vec3{160, 112, 48})
	if e != nil {
		t.Fatal(e)
	}
	a.Finish = "soft"
	a.Parts[0].Material = "metal"
	second, e := BuildAssembly(a, Vec3{160, 112, 48})
	if e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(first.Positions, second.Positions) || !reflect.DeepEqual(first.Triangles, second.Triangles) {
		t.Fatal("material edit changed geometry")
	}
	if reflect.DeepEqual(first.Materials, second.Materials) || first.SHA256 == second.SHA256 {
		t.Fatal("material edit did not invalidate appearance")
	}
}

func TestAssemblyNestedRotationAndPrism(t *testing.T) {
	a := &Assembly{Parts: []AssemblyPart{
		{ID: "a", Size: Vec3{.6, .6, 1}, Align: Vec3{.5, .5, 0}, Rotate: 30, Shape: "prism", Sides: 6, Bevel: 2},
		{ID: "b", Parent: "a", Fixed: Vec3{10, 10, 4}, Align: Vec3{.5, .5, 1}, Rotate: -30, Material: "accent"},
	}}
	m, e := BuildAssembly(a, Vec3{100, 100, 40})
	if e != nil {
		t.Fatal(e)
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, tr := range m.Triangles {
		if tr.Instance == 1 {
			for _, v := range tr.Vertices {
				lo = math.Min(lo, m.Positions[v][0])
				hi = math.Max(hi, m.Positions[v][0])
			}
		}
	}
	if math.Abs(hi-lo-10) > 1e-7 {
		t.Fatalf("child failed to inherit/cancel parent rotation: %v", hi-lo)
	}
	a.Parts[0].Sides = 2
	if _, e := BuildAssembly(a, Vec3{100, 100, 40}); e == nil {
		t.Fatal("invalid prism accepted")
	}
}

func TestAssemblyRepeatedPartsRespectGapsOnResize(t *testing.T) {
	a := &Assembly{Parts: []AssemblyPart{{ID: "ribs", Fixed: Vec3{8, 0, 4}, Inset: Vec3{6, 6, 0}, Align: Vec3{.5, .5, 1}, Repeat: &AssemblyRepeat{Axis: "x", Count: 5, Gap: 4}}}}
	for _, w := range []float64{100, 180} {
		m, e := BuildAssembly(a, Vec3{w, 60, 20})
		if e != nil {
			t.Fatal(e)
		}
		bounds := map[int][2]float64{}
		for _, tr := range m.Triangles {
			b, ok := bounds[tr.Instance]
			if !ok {
				b = [2]float64{math.Inf(1), math.Inf(-1)}
			}
			for _, v := range tr.Vertices {
				b[0] = math.Min(b[0], m.Positions[v][0])
				b[1] = math.Max(b[1], m.Positions[v][0])
			}
			bounds[tr.Instance] = b
		}
		if len(bounds) != 5 {
			t.Fatal("repeat count changed", len(bounds))
		}
		for i := 0; i < 5; i++ {
			b := bounds[i]
			if math.Abs(b[1]-b[0]-8) > 1e-7 {
				t.Fatal("fixed rib width stretched")
			}
			if i > 0 && b[0]-bounds[i-1][1] < 4-1e-7 {
				t.Fatal("minimum gap violated")
			}
		}
	}
	if _, e := BuildAssembly(a, Vec3{40, 60, 20}); e == nil {
		t.Fatal("overfull repeat silently dropped parts")
	}
	a.Parts[0].Repeat.Count = 17
	if _, e := BuildAssembly(a, Vec3{100, 60, 20}); e == nil {
		t.Fatal("unbounded repeats accepted")
	}
}

func TestAssemblyNestedRotationMustFitItsParent(t *testing.T) {
	a := &Assembly{Parts: []AssemblyPart{{ID: "parent", Size: Vec3{.5, .5, 1}, Align: Vec3{.5, .5, 0}}, {ID: "child", Parent: "parent", Rotate: 45}}}
	if _, e := BuildAssembly(a, Vec3{100, 100, 40}); e == nil {
		t.Fatal("rotated child escaped parent inside root")
	}
}
