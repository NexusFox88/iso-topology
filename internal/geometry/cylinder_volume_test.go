package geometry

import (
	"math"
	"testing"
)

func TestSpatialCylinderVolume(t *testing.T) {
	for _, offset := range [][3]float64{{0, 0, 0}, {1e7, -1e7, 200}} {
		box, e := WithCylinderVolume(SpatialBox{Lo: offset, Hi: [3]float64{offset[0] + 100, offset[1] + 20, offset[2] + 40}}, 30)
		if e != nil {
			t.Fatal(e)
		}
		// A depth of 20 is a framing convention, not an elliptical solid. The
		// physical circle extends from y=-20 to 40 and must participate in queries.
		if box.Lo[1] != offset[1]-20 || box.Hi[1] != offset[1]+40 {
			t.Fatal("wrong physical bound", box)
		}
		for _, tc := range []struct {
			name   string
			a, b   [3]float64
			hit    bool
			lo, hi float64
		}{
			{"diameter", [3]float64{0, 10, 20}, [3]float64{100, 10, 20}, true, .2, .8},
			{"tangent", [3]float64{0, 40, 20}, [3]float64{100, 40, 20}, false, 0, 0},
			{"top contact", [3]float64{0, 10, 40}, [3]float64{100, 10, 40}, false, 0, 0},
			{"vertical outside framing", [3]float64{50, 30, -10}, [3]float64{50, 30, 50}, true, 1. / 6, 5. / 6},
			{"corner void", [3]float64{21, -19, -10}, [3]float64{21, -19, 50}, false, 0, 0},
			{"slanted", [3]float64{0, 10, -30}, [3]float64{100, 10, 70}, true, .3, .7},
		} {
			a, b := tc.a, tc.b
			for k := range a {
				a[k] += offset[k]
				b[k] += offset[k]
			}
			got, e := box.ExactIntervals(a, b)
			if e != nil || len(got) > 0 != tc.hit {
				t.Fatalf("%s %v %v", tc.name, got, e)
			}
			if tc.hit && (math.Abs(got[0][0]-tc.lo) > 1e-8 || math.Abs(got[0][1]-tc.hi) > 1e-8) {
				t.Fatalf("%s %v", tc.name, got)
			}
		}
	}
}
func TestSpatialCylinderInvalidAndTiny(t *testing.T) {
	b := SpatialBox{Hi: [3]float64{2, 2, 1e-10}}
	for _, r := range []float64{0, -1, math.Inf(1), math.NaN()} {
		if _, e := WithCylinderVolume(b, r); e == nil {
			t.Fatal("invalid radius accepted", r)
		}
	}
	c, e := WithCylinderVolume(b, 1)
	if e != nil {
		t.Fatal(e)
	}
	got, e := c.ExactIntervals([3]float64{1, 1, -1e-10}, [3]float64{1, 1, 2e-10})
	if e != nil || len(got) != 1 || math.Abs(got[0][0]-1./3) > 1e-8 {
		t.Fatal("tiny height lost", got, e)
	}
	if _, e := c.ExactIntervals([3]float64{math.NaN(), 0, 0}, [3]float64{}); e == nil {
		t.Fatal("invalid query reported clear")
	}
}
