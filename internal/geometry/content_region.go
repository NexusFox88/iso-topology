package geometry

func ContentCovered(lines, paint ScreenRegion, threshold float64) bool {
	if len(paint) == 0 {
		return false
	}
	pb := RegionBounds(paint)
	for _, line := range lines {
		r := ScreenRegion{line}
		if !OccOverlap(RegionBounds(r), pb) {
			continue
		}
		area := RegionArea(r)
		if area > 0 && RegionIntersectionArea(r, paint)/area >= threshold {
			return true
		}
	}
	return false
}
