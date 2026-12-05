package geometry

import (
	"math"
	"testing"
)

func TestSpatialPrismVolumeUsesCutCorners(t *testing.T) {
	outline := [][2]float64{{20, 0}, {80, 0}, {100, 20}, {100, 80}, {80, 100}, {20, 100}, {0, 80}, {0, 20}}
	for _, origin := range [][3]float64{{0, 0, 0}, {1200, -3400, 71}, {1e7, -1e7, 1000}} {
		box, err := WithPrismVolume(SpatialBox{Lo: origin, Hi: [3]float64{origin[0] + 100, origin[1] + 100, origin[2] + 40}}, outline)
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			name   string
			a, b   [3]float64
			lo, hi float64
			hit    bool
		}{
			{"corner void", [3]float64{1, 1, -10}, [3]float64{1, 1, 50}, 0, 0, false},
			{"center", [3]float64{-10, 50, 20}, [3]float64{110, 50, 20}, 1. / 12, 11. / 12, true},
			{"diagonal", [3]float64{-10, -10, 20}, [3]float64{110, 110, 20}, 1. / 6, 5. / 6, true},
			{"top contact", [3]float64{-10, 50, 40}, [3]float64{110, 50, 40}, 0, 0, false},
			{"side contact", [3]float64{20, 0, 20}, [3]float64{80, 0, 20}, 0, 0, false},
			{"vertical", [3]float64{50, 50, -10}, [3]float64{50, 50, 50}, 1. / 6, 5. / 6, true},
		} {
			a, b := tc.a, tc.b
			for k := range a {
				a[k] += origin[k]
				b[k] += origin[k]
			}
			ranges, err := box.ExactIntervals(a, b)
			if err != nil {
				t.Fatal(err)
			}
			if (len(ranges) > 0) != tc.hit {
				t.Fatalf("%s origin %v: %v", tc.name, origin, ranges)
			}
			if tc.hit && (len(ranges) != 1 || math.Abs(ranges[0][0]-tc.lo) > 1e-8 || math.Abs(ranges[0][1]-tc.hi) > 1e-8) {
				t.Fatalf("%s: %v", tc.name, ranges)
			}
		}
	}
}

func TestSpatialPrismVolumeValidationAndOwnership(t *testing.T) {
	box := SpatialBox{Lo: [3]float64{}, Hi: [3]float64{100, 100, 1e-10}}
	outline := [][2]float64{{0, 0}, {0, 100}, {100, 100}, {100, 0}}
	exact, err := WithPrismVolume(box, outline)
	if err != nil {
		t.Fatal(err)
	}
	outline[0] = [2]float64{50, 50}
	ranges, err := exact.ExactIntervals([3]float64{10, 10, -1e-10}, [3]float64{10, 10, 2e-10})
	if err != nil || len(ranges) != 1 || math.Abs(ranges[0][0]-1./3) > 1e-9 {
		t.Fatal("tiny solid or source ownership lost", ranges, err)
	}
	for _, p := range [][][2]float64{nil, {{0, 0}, {1, 0}, {2, 0}}, {{0, 0}, {100, 0}, {50, 50}, {100, 100}, {0, 100}}, {{0, 0}, {100, 0}, {100, 0}, {0, 100}}, {{0, 0}, {math.NaN(), 0}, {0, 100}}, {{-1, 0}, {100, 0}, {0, 100}}} {
		if _, err := WithPrismVolume(box, p); err == nil {
			t.Fatal("accepted invalid prism", p)
		}
	}
	if _, err := exact.ExactIntervals([3]float64{math.NaN(), 0, 0}, [3]float64{}); err == nil {
		t.Fatal("invalid query reported clear")
	}
}
