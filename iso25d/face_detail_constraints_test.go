package iso25d

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestFaceDetailConstraintsSurviveResize(t *testing.T) {
	radius, spacing := 2.0, 4.0
	d := FaceDetail{Kind: "slots", X: .1, Y: .1, W: .8, H: .8, Radius: .5, Count: 8, RadiusLimit: &radius, MinSpacing: &spacing, Fill: "#789"}
	for _, shape := range []string{"rectangle", "cylinder", "hexprism"} {
		for _, size := range [][3]float64{{80, 120, 16}, {320, 80, 48}, {120, 240, 120}} {
			o := ConvertOpts{Width: size[0], Depth: size[1], Height: size[2]}
			before := ShapeBody(shape, o)
			o.FaceSurfaces = map[string]*FaceSurface{"*": {Details: []FaceDetail{d}}}
			svg := Convert2DTo25D(shape, o)
			if !strings.Contains(svg, `data-detail="slots"`) {
				t.Fatalf("%s omitted decoration", shape)
			}
			if !reflect.DeepEqual(before, ShapeBody(shape, o)) {
				t.Fatalf("%s changed physical geometry", shape)
			}
			if got := detailRadius(d, size[0], size[2]); got > radius {
				t.Fatalf("radius stretched: %g", got)
			}
			n := detailSlotCount(d, .8*size[2])
			if n > 1 && .8*size[2]/float64(2*n-1) < spacing {
				t.Fatal("insufficient spacing")
			}
		}
	}
}

func TestFaceDetailConstraintsValidateAndRemainOptional(t *testing.T) {
	d := FaceDetail{Kind: "inset", W: 1, H: 1, Radius: .3}
	if got := detailRadius(d, 80, 40); got != 12 {
		t.Fatalf("legacy radius changed: %g", got)
	}
	for _, value := range []float64{-1, math.NaN(), math.Inf(1)} {
		d.RadiusLimit = &value
		if FaceDetailError(d) == "" {
			t.Fatal("invalid radius limit accepted")
		}
	}
	d.RadiusLimit = nil
	spacing := 4.0
	d.MinSpacing = &spacing
	if FaceDetailError(d) == "" {
		t.Fatal("spacing accepted on non-slot decoration")
	}
	d.Kind = "slots"
	d.Count = 8
	if detailSlotCount(d, 4) != 1 {
		t.Fatal("tiny face must reduce decorative repetition")
	}
	d.MinSpacing = nil
	if detailSlotCount(d, 4) != 8 {
		t.Fatal("legacy authored repetition changed")
	}
}
