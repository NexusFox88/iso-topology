package routing

import "testing"

func TestReadingCrowdedLanes(t *testing.T) {
	p := func(gap, run float64) float64 {
		return trackPenalty(readingPoint{0, 0}, readingPoint{100, 0}, readingPoint{run, gap}, readingPoint{0, gap})
	}
	if p(0, 90) <= p(0, 20) || p(0, 20) <= p(18, 20) || p(18, 20) < 50000 || p(23, 90) != 0 {
		t.Fatal("long coincident runs must rank last")
	}
}
