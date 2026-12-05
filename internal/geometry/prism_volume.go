package geometry

import (
	"fmt"
	"math"
)

// prismVolume is the renderer's convex world-XY footprint extruded vertically.
// It preserves cut-away corners rather than using the broad-phase box as solid.
type prismVolume struct {
	outline [][2]float64
	origin  [3]float64
	height  float64
}

func WithPrismVolume(box SpatialBox, outline [][2]float64) (SpatialBox, error) {
	if len(outline) < 3 || len(outline) > 512 {
		return box, fmt.Errorf("invalid prism footprint size")
	}
	for k := range box.Lo {
		if !ConnectorFinite(box.Lo[k]) || !ConnectorFinite(box.Hi[k]) || box.Hi[k] <= box.Lo[k] {
			return box, fmt.Errorf("invalid prism bounds")
		}
	}
	p := append([][2]float64(nil), outline...)
	for _, v := range p {
		if !ConnectorFinite(v[0]) || !ConnectorFinite(v[1]) || v[0] < -1e-8 || v[1] < -1e-8 || v[0] > box.Hi[0]-box.Lo[0]+1e-8 || v[1] > box.Hi[1]-box.Lo[1]+1e-8 {
			return box, fmt.Errorf("prism footprint outside bounds")
		}
	}
	area := PolygonSignedArea(p)
	if area == 0 || !ConnectorFinite(area) {
		return box, fmt.Errorf("degenerate prism footprint")
	}
	p = SpatialCCW(p)
	for i, a := range p {
		b := p[(i+1)%len(p)]
		dx, dy := b[0]-a[0], b[1]-a[1]
		length := math.Hypot(dx, dy)
		if length == 0 {
			return box, fmt.Errorf("duplicate prism vertex")
		}
		for _, v := range p {
			if (dx*(v[1]-a[1])-dy*(v[0]-a[0]))/length < -1e-8 {
				return box, fmt.Errorf("non-convex prism footprint")
			}
		}
	}
	box.prism = &prismVolume{p, box.Lo, box.Hi[2] - box.Lo[2]}
	return box, nil
}

func (b SpatialBox) HasExactVolume() bool {
	return b.model != nil || b.prism != nil || b.cylinder != nil
}
func (b SpatialBox) ExactIntervals(a, c [3]float64) ([][2]float64, error) {
	if b.model != nil {
		return b.ModelIntervals(a, c)
	}
	if b.cylinder != nil {
		return b.cylinder.intervals(a, c)
	}
	if b.prism == nil {
		return nil, fmt.Errorf("body has no exact volume")
	}
	p := b.prism
	for k := range a {
		if !ConnectorFinite(a[k]) || !ConnectorFinite(c[k]) {
			return nil, fmt.Errorf("invalid prism query")
		}
		a[k] -= p.origin[k]
		c[k] -= p.origin[k]
	}
	if a == c {
		return nil, nil
	}
	lo, hi := 0., 1.
	// Clip to strict interiors. A segment lying in a face is contact, not
	// penetration. Do not inflate a tiny positive solid away with a fixed epsilon.
	clip := func(fa, fc float64) bool {
		if fa <= 0 && fc <= 0 {
			return false
		}
		if fa <= 0 {
			lo = math.Max(lo, fa/(fa-fc))
		}
		if fc <= 0 {
			hi = math.Min(hi, fa/(fa-fc))
		}
		return hi > lo
	}
	if !clip(a[2], c[2]) || !clip(p.height-a[2], p.height-c[2]) {
		return nil, nil
	}
	for i, v := range p.outline {
		w := p.outline[(i+1)%len(p.outline)]
		dx, dy := w[0]-v[0], w[1]-v[1]
		if !clip(dx*(a[1]-v[1])-dy*(a[0]-v[0]), dx*(c[1]-v[1])-dy*(c[0]-v[0])) {
			return nil, nil
		}
	}
	return [][2]float64{{lo, hi}}, nil
}
