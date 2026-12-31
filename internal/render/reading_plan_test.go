package render

import (
	"math"
	"testing"
)

func TestReadingCaptionHalfCent(t *testing.T) {
	for _, a := range []float64{467.355, 569.835, -5.125} {
		left, right := readingCoordinate(math.Nextafter(a, math.Inf(-1))), readingCoordinate(math.Nextafter(a, math.Inf(1)))
		if left != right || math.Abs(left-a) > .005001 {
			t.Fatalf("asymmetric projection %.6f: %.2f vs %.2f", a, left, right)
		}
	}
}
