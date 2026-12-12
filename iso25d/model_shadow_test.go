package iso25d

import (
	"github.com/NexusFox88/iso-topology/meshasset"
	"reflect"
	"testing"
)

func TestAssemblyShadowsUseActualReceiversAndRemainOptional(t *testing.T) {
	a := &meshasset.Assembly{Parts: []meshasset.AssemblyPart{{ID: "floor", Fixed: meshasset.Vec3{0, 0, 4}}, {ID: "tower", Fixed: meshasset.Vec3{30, 30, 30}, Align: meshasset.Vec3{.5, .5, 0}}}}
	m, err := meshasset.BuildAssembly(a, meshasset.Vec3{120, 100, 40})
	if err != nil {
		t.Fatal(err)
	}
	o := ConvertOpts{Model: m, Width: 120, Depth: 100, Height: 40}
	light := modelUnit([3]float64{-.4, .8, 1.5})
	shadow, err := newAssemblyShadow(o, light)
	if err != nil || shadow == nil {
		t.Fatal(err)
	}
	darkest := 1.
	for y := 35.; y < 65; y++ {
		for x := 40.; x < 85; x++ {
			if x >= 45 && x <= 75 && y >= 35 && y <= 65 {
				continue
			}
			v := shadow.visibility([3]float64{x, y, 4}, [3]float64{0, 0, 1})
			if v < darkest {
				darkest = v
			}
		}
	}
	if darkest >= 1 {
		t.Fatal("raised part failed to shadow a real receiving surface")
	}
	if shadow.visibility([3]float64{5, 5, 4}, [3]float64{0, 0, 1}) != 1 {
		t.Fatal("unrelated surface darkened")
	}
	before := ShapeBody("model", o)
	first, err := RenderModel(o)
	if err != nil {
		t.Fatal(err)
	}
	disabled := false
	a.Shadow = &disabled
	m, err = meshasset.BuildAssembly(a, meshasset.Vec3{120, 100, 40})
	if err != nil {
		t.Fatal(err)
	}
	o.Model = m
	if s, e := newAssemblyShadow(o, light); e != nil || s != nil {
		t.Fatal("disabled shadow remained active", e)
	}
	second, err := RenderModel(o)
	if err != nil || first == second {
		t.Fatal("shadow setting did not change pixels", err)
	}
	after := ShapeBody("model", o)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("pure paint changed port/body geometry")
	}
}

func TestAssemblyRasterCacheInvalidatesActualGeometry(t *testing.T) {
	a := &meshasset.Assembly{Parts: []meshasset.AssemblyPart{{ID: "body"}}}
	m, e := meshasset.BuildAssembly(a, meshasset.Vec3{80, 60, 30})
	if e != nil {
		t.Fatal(e)
	}
	o := ConvertOpts{Model: m, Width: 80, Depth: 60, Height: 30}
	first, e := RenderModel(o)
	if e != nil {
		t.Fatal(e)
	}
	again, e := RenderModel(o)
	if e != nil || first != again {
		t.Fatal("cache changed submitted output", e)
	}
	m.Materials[0].BaseColor[0] = 1
	changed, e := RenderModel(o)
	if e != nil || first == changed {
		t.Fatal("mutable mesh with unchanged SHA reused stale pixels", e)
	}
	o.Width = 90
	resized, e := RenderModel(o)
	if e != nil || changed == resized {
		t.Fatal("resize reused stale pixels", e)
	}
	m.Positions[0][0] = 1000000
	if _, e := RenderModel(o); e == nil {
		t.Fatal("cached result masked invalid geometry")
	}
}

func TestAssemblyHighlightSwitchPreservesGeometry(t *testing.T) {
	a := &meshasset.Assembly{Parts: []meshasset.AssemblyPart{{ID: "body", Bevel: 3, Material: "metal"}}}
	on, err := meshasset.BuildAssembly(a, meshasset.Vec3{160, 112, 48})
	if err != nil {
		t.Fatal(err)
	}
	disabled := false
	a.Highlights = &disabled
	off, err := meshasset.BuildAssembly(a, meshasset.Vec3{160, 112, 48})
	if err != nil {
		t.Fatal(err)
	}
	x, err := RenderModel(ConvertOpts{Model: on})
	if err != nil {
		t.Fatal(err)
	}
	y, err := RenderModel(ConvertOpts{Model: off})
	if err != nil {
		t.Fatal(err)
	}
	if x == y {
		t.Fatal("highlight toggle was hidden by cache")
	}
	if !reflect.DeepEqual(on.Positions, off.Positions) || !reflect.DeepEqual(on.Triangles, off.Triangles) {
		t.Fatal("material toggle changed docking geometry")
	}
}
