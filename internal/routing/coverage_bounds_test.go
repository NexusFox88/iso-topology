package routing

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	"math/rand"
	"testing"
)

func TestCoveragePreparedFacesPreserveUnion(t *testing.T) {
	r := rand.New(rand.NewSource(91))
	region := geometry.ScreenRegion{{{0, 0}}, {{0, 0}, {3, 0}}, {{0, 0}, {3, 0}, {0, 3}}}
	for i := 0; i < 300; i++ {
		x, y := r.Float64()*500, r.Float64()*500
		region = append(region, [][2]float64{{x, y}, {x + 4, y}, {x, y + 7}})
	}
	p := coveragePart{}
	for _, poly := range region {
		p.faces = append(p.faces, coverageFace{poly, geometry.RegionBounds(geometry.ScreenRegion{poly})})
	}
	check := func(pt [2]float64) {
		t.Helper()
		if got, want := p.contains(pt), region.Contains(pt); got != want {
			t.Fatalf("point %v: got %v want %v", pt, got, want)
		}
	}
	for i := 0; i < 1000; i++ {
		check([2]float64{r.Float64()*510 - 5, r.Float64()*510 - 5})
	}
	for _, poly := range region {
		for _, v := range poly {
			for _, delta := range []float64{-2e-8, -5e-9, 0, 5e-9, 2e-8} {
				check([2]float64{v[0] + delta, v[1]})
				check([2]float64{v[0], v[1] + delta})
			}
		}
	}
}
