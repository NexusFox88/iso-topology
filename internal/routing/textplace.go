package routing

import (
	"math"
	"sort"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
	"github.com/MarkovWangRR/iso-topology/internal/scene"
)

// PartScreenRects projects every part's world bbox into composite
// screen coords (same tx/ty as every injector) and returns one
// axis-aligned obstacle rect per part.
func PartScreenRects(infos []scene.PartInfo) []geometry.ScreenRect {
	tx, ty := scene.PartsScreenOrigin(infos)
	out := make([]geometry.ScreenRect, 0, len(infos))
	for _, p := range infos {
		r := geometry.ScreenRect{X0: math.Inf(1), Y0: math.Inf(1), X1: math.Inf(-1), Y1: math.Inf(-1)}
		corners := [8][3]float64{
			{p.OffWX, p.OffWY, p.OffWZ},
			{p.OffWX + p.W, p.OffWY, p.OffWZ},
			{p.OffWX + p.W, p.OffWY + p.D, p.OffWZ},
			{p.OffWX, p.OffWY + p.D, p.OffWZ},
			{p.OffWX, p.OffWY, p.OffWZ + p.H},
			{p.OffWX + p.W, p.OffWY, p.OffWZ + p.H},
			{p.OffWX + p.W, p.OffWY + p.D, p.OffWZ + p.H},
			{p.OffWX, p.OffWY + p.D, p.OffWZ + p.H},
		}
		for _, c := range corners {
			sx, sy := geometry.ProjectIso(c[0], c[1], c[2])
			r.X0 = math.Min(r.X0, sx+tx)
			r.Y0 = math.Min(r.Y0, sy+ty)
			r.X1 = math.Max(r.X1, sx+tx)
			r.Y1 = math.Max(r.Y1, sy+ty)
		}
		out = append(out, r)
	}
	return out
}

func SceneCenter(rects []geometry.ScreenRect) (float64, float64) {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, r := range rects {
		minX, minY = math.Min(minX, r.X0), math.Min(minY, r.Y0)
		maxX, maxY = math.Max(maxX, r.X1), math.Max(maxY, r.Y1)
	}
	return (minX + maxX) / 2, (minY + maxY) / 2
}

// PlaceTextBox positions a boxW×boxH text box for an element whose
// silhouette is anchor. The preferred position (the legacy spot) wins
// when it is already collision-free — scenes that were clean render
// unchanged. The search is DIRECTION-major for consistency: the
// Preferred direction (where the preferred spot sits relative to the
// anchor — below, for captions) is exhausted at every clearance
// before any other direction is tried, so sibling labels keep the
// same relative position; fallback directions are ordered
// periphery-first (away from the scene centre).
func PlaceTextBox(boxW, boxH float64, anchor geometry.ScreenRect, prefX, prefY float64, sceneCx, sceneCy float64, obstacles []geometry.ScreenRect) (float64, float64) {
	pref := geometry.ScreenRect{X0: prefX, Y0: prefY, X1: prefX + boxW, Y1: prefY + boxH}
	if !geometry.Collides(pref, obstacles) {
		return prefX, prefY
	}

	outX, outY := anchor.Cx()-sceneCx, anchor.Cy()-sceneCy
	if n := math.Hypot(outX, outY); n > 0.001 {
		outX, outY = outX/n, outY/n
	} else {
		outX, outY = 0, 1 // dead centre: fall outward = downward
	}

	type dir struct{ dx, dy float64 }
	dirs := []dir{{0, 1}, {1, 0}, {-1, 0}, {0, -1}} // below, right, left, above
	// Stable periphery-first sort: higher dot(dir, outward) first.
	for i := 0; i < len(dirs); i++ {
		for j := i + 1; j < len(dirs); j++ {
			si := dirs[i].dx*outX + dirs[i].dy*outY
			sj := dirs[j].dx*outX + dirs[j].dy*outY
			if sj > si+1e-9 {
				dirs[i], dirs[j] = dirs[j], dirs[i]
			}
		}
	}
	// Consistency beats periphery: the direction of the PREFERRED spot
	// goes first regardless of outwardness.
	prefDir := dir{0, 1}
	switch {
	case pref.Cy() < anchor.Y0:
		prefDir = dir{0, -1}
	case pref.Cx() > anchor.X1:
		prefDir = dir{1, 0}
	case pref.Cx() < anchor.X0:
		prefDir = dir{-1, 0}
	}
	ordered := []dir{prefDir}
	for _, d := range dirs {
		if d != prefDir {
			ordered = append(ordered, d)
		}
	}

	for _, d := range ordered {
		for _, g := range []float64{10, 34, 62, 96, 136} {
			var x, y float64
			switch {
			case d.dy > 0: // below
				x, y = anchor.Cx()-boxW/2, anchor.Y1+g
			case d.dy < 0: // above
				x, y = anchor.Cx()-boxW/2, anchor.Y0-g-boxH
			case d.dx > 0: // right
				x, y = anchor.X1+g, anchor.Cy()-boxH/2
			default: // left
				x, y = anchor.X0-g-boxW, anchor.Cy()-boxH/2
			}
			c := geometry.ScreenRect{X0: x, Y0: y, X1: x + boxW, Y1: y + boxH}
			if !geometry.Collides(c, obstacles) {
				return x, y
			}
		}
	}
	// The finite aesthetic candidates can all be blocked. Do not put the label
	// back into a known collision: solve the forbidden intervals on four outward
	// rays and choose the free result nearest the preferred position. For finite
	// obstacles every ray has a free tail, without an arbitrary distance cap.
	bestX, bestY, distance := prefX, prefY, math.Inf(1)
	for _, d := range ordered {
		x, y := anchor.Cx()-boxW/2, anchor.Cy()-boxH/2
		switch {
		case d.dy > 0:
			y = anchor.Y1 + 10
		case d.dy < 0:
			y = anchor.Y0 - 10 - boxH
		case d.dx > 0:
			x = anchor.X1 + 10
		default:
			x = anchor.X0 - 10 - boxW
		}
		x, y = freeTextBoxOnRay(geometry.ScreenRect{X0: x, Y0: y, X1: x + boxW, Y1: y + boxH}, d.dx, d.dy, obstacles)
		if delta := math.Hypot(x-prefX, y-prefY); delta < distance-1e-9 {
			bestX, bestY, distance = x, y, delta
		}
	}
	return bestX, bestY
}

// Each intersecting obstacle forbids an open interval of translations. Sorting
// and merging intervals finds the first legal point, including narrow gaps
// between distant obstacles. The small guard covers two-decimal SVG rounding.
func freeTextBoxOnRay(box geometry.ScreenRect, dx, dy float64, obstacles []geometry.ScreenRect) (float64, float64) {
	type interval struct{ lo, hi float64 }
	var blocked []interval
	for _, obstacle := range obstacles {
		o := obstacle.Inflate(geometry.TextClearance + .02)
		var lo, hi float64
		if dy != 0 {
			if box.X0 >= o.X1 || o.X0 >= box.X1 {
				continue
			}
			lo, hi = o.Y0-box.Y1, o.Y1-box.Y0
		} else {
			if box.Y0 >= o.Y1 || o.Y0 >= box.Y1 {
				continue
			}
			lo, hi = o.X0-box.X1, o.X1-box.X0
		}
		if dx < 0 || dy < 0 {
			lo, hi = -hi, -lo
		}
		if hi > 0 {
			blocked = append(blocked, interval{lo, hi})
		}
	}
	sort.Slice(blocked, func(i, j int) bool { return blocked[i].lo < blocked[j].lo })
	t := 0.0
	for _, b := range blocked {
		if t <= b.lo {
			break
		}
		t = math.Max(t, b.hi)
	}
	return box.X0 + dx*t, box.Y0 + dy*t
}

// LeaderStart returns the point on the anchor silhouette's boundary
// facing (tx, ty) — annotation leader lines start HERE instead of at
// the top-face centre, so a leader can never lie across its own node.
func LeaderStart(anchor geometry.ScreenRect, tx, ty float64) (float64, float64) {
	cx, cy := anchor.Cx(), anchor.Cy()
	dx, dy := tx-cx, ty-cy
	if math.Abs(dx) < 0.001 && math.Abs(dy) < 0.001 {
		return cx, anchor.Y1
	}
	halfW, halfH := (anchor.X1-anchor.X0)/2, (anchor.Y1-anchor.Y0)/2
	t := math.Inf(1)
	if dx != 0 {
		t = math.Min(t, halfW/math.Abs(dx))
	}
	if dy != 0 {
		t = math.Min(t, halfH/math.Abs(dy))
	}
	return cx + dx*t, cy + dy*t
}
