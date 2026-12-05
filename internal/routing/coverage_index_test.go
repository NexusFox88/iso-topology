package routing

import (
	"math"
	"math/rand"
	"reflect"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/geometry"
)

func indexedCoverageFixture(count int) ConnectorPaintPart {
	p := ConnectorPaintPart{Id: "model"}
	for i := 0; i < count; i++ {
		x, y := float64(i%32)*9, float64(i/32)*7
		p.Region = append(p.Region, [][2]float64{{x, y}, {x + 5, y}, {x + 2, y + 4}})
	}
	return p
}
func coverageLinearOracle(p coveragePart, point [2]float64) bool {
	for _, face := range p.faces {
		b := face.bounds
		if point[0] < b.X0-1e-8 || point[0] > b.X1+1e-8 || point[1] < b.Y0-1e-8 || point[1] > b.Y1+1e-8 {
			continue
		}
		if geometry.PolygonContains(point, face.poly) {
			return true
		}
	}
	return false
}
func TestModelCoverageIndexMatchesExactFaces(t *testing.T) {
	for _, n := range []int{1, 31, 32, 257, 2048} {
		part := indexedCoverageFixture(n)
		// Disconnected faces leave real gaps. Degenerate faces remain observable
		// under the historical boundary predicate rather than being silently dropped.
		part.Region = append(part.Region, [][2]float64{{-5, -5}}, [][2]float64{{-9, -9}, {-7, -7}})
		before := make(geometry.ScreenRegion, len(part.Region))
		for i, poly := range part.Region {
			before[i] = append([][2]float64{}, poly...)
		}
		p := prepareCoverage([]ConnectorPaintPart{part})[0]
		if n >= 32 && p.index == nil {
			t.Fatal("large model was not indexed")
		}
		if !reflect.DeepEqual(before, part.Region) {
			t.Fatal("index reordered authored faces")
		}
		check := func(point [2]float64) {
			t.Helper()
			if got, want := p.contains(point), coverageLinearOracle(p, point); got != want {
				t.Fatalf("%d faces at %v: got %v want %v", n, point, got, want)
			}
		}
		for _, poly := range part.Region {
			for _, point := range poly {
				for _, delta := range []float64{0, 1e-10, -1e-10, 1e-8, -1e-8, 2e-8, -2e-8} {
					check([2]float64{point[0] + delta, point[1]})
					check([2]float64{point[0], point[1] + delta})
				}
			}
		}
		rng := rand.New(rand.NewSource(17))
		for i := 0; i < 1000; i++ {
			check([2]float64{rng.Float64()*320 - 15, rng.Float64()*float64(n/32+2)*7 - 10})
		}
	}
}
func TestModelCoverageIndexPreservesDrawingSpans(t *testing.T) {
	parts := []ConnectorPaintPart{indexedCoverageFixture(128), {Id: "uncertain", Uncertain: true}, indexedCoverageFixture(64)}
	parts[2].Id = "front"
	indexed := prepareCoverage(parts)
	linear := append([]coveragePart{}, indexed...)
	for i := range linear {
		linear[i].index = nil
	}
	for _, before := range []int{0, 1, 2, 3, 4} {
		for _, draw := range []ConnectorDrawing{
			{Kind: "polyline", Points: [][2]float64{{-10, 2}, {300, 2}, {290, 30}}},
			{Kind: "quadratic", Points: [][2]float64{{0, 0}, {150, 100}, {300, 0}}},
		} {
			draw.PaintBeforePart = before
			got, want := observePreparedCoverage(&draw, indexed), observePreparedCoverage(&draw, linear)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("coverage spans changed at paint layer %d", before)
			}
		}
	}
}
func TestModelCoverageIndexNonfiniteBoundsFallBack(t *testing.T) {
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		part := indexedCoverageFixture(40)
		part.Region[0][0][0] = v
		p := prepareCoverage([]ConnectorPaintPart{part})[0]
		if p.index != nil {
			t.Fatal("nonfinite region indexed")
		}
		for _, q := range [][2]float64{{0, 0}, {10, 1}, {-10, -10}} {
			if p.contains(q) != coverageLinearOracle(p, q) {
				t.Fatal("fallback changed predicate")
			}
		}
	}
}

var coverageBenchmarkHit bool

func BenchmarkCoverageModelContains(b *testing.B) {
	p := prepareCoverage([]ConnectorPaintPart{indexedCoverageFixture(1024)})[0]
	for _, indexed := range []bool{false, true} {
		name := "linear"
		if indexed {
			name = "indexed"
		}
		b.Run(name, func(b *testing.B) {
			q := p
			if !indexed {
				q.index = nil
			}
			hit := false
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				hit = q.contains([2]float64{float64(i % 300), float64(i % 230)})
			}
			coverageBenchmarkHit = hit
		})
	}
}
