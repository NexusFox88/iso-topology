package geometry

import "testing"

func TestModelSurfaceCaptionCoverage(t *testing.T) {
	box := func(x, y, w, h float64) ScreenRegion {
		return ScreenRegion{{{x, y}, {x + w, y}, {x + w, y + h}}, {{x, y}, {x + w, y + h}, {x, y + h}}}
	}
	rect := ScreenRect{X0: 10000, Y0: -3000, X1: 10010, Y1: -2990}
	full := box(10000, -3000, 10, 10)
	if !TrianglesCoverRect(full, rect) {
		t.Fatal("shared diagonal became a hole")
	}
	duplicate := append(append(ScreenRegion{}, full...), full...)
	if !TrianglesCoverRect(duplicate, rect) {
		t.Fatal("overlap broke union")
	}
	ring := box(10000, -3000, 10, 4)
	ring = append(ring, box(10000, -2994, 10, 4)...)
	ring = append(ring, box(10000, -2996, 4, 2)...)
	ring = append(ring, box(10006, -2996, 4, 2)...)
	if TrianglesCoverRect(ring, rect) {
		t.Fatal("corners and perimeter concealed an interior hole")
	}
	if TrianglesCoverRect(nil, rect) {
		t.Fatal("empty body accepted")
	}
}
