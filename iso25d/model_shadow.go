package iso25d

import (
	"fmt"
	"image/color"
	"math"
)

// Native assemblies use a bounded orthographic shadow map from the same actual
// triangles and fixed world light as their material shader. Shadows darken only
// visible receiver surfaces, never create opaque geometry or routing obstacles.
// The old GLB path is deliberately unchanged. This is a local surface shadow,
// not a claimed scene-wide ground shadow or ambient-occlusion simulation.
type assemblyShadow struct {
	u, v, light             [3]float64
	minX, minY, scale, bias float64
	size                    int
	depth                   []float64
}

func newAssemblyShadow(o ConvertOpts, light [3]float64) (*assemblyShadow, error) {
	if !o.Model.AssemblyShadowEnabled() {
		return nil, nil
	}
	const resolution = 256
	s := &assemblyShadow{light: light, size: resolution}
	s.u = modelUnit(modelCross(light, [3]float64{0, 0, 1}))
	s.v = modelCross(s.u, light)
	w, d, h := modelDimensions(o)
	extent := o.Model.Size()
	points := make([][3]float64, len(o.Model.Positions))
	s.minX, s.minY = math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for i, p := range o.Model.Positions {
		q := [3]float64{(p[0] - o.Model.Min[0]) * w / extent[0], (p[1] - o.Model.Min[1]) * d / extent[1], (p[2] - o.Model.Min[2]) * h / extent[2]}
		points[i] = [3]float64{modelDot(q, s.u), modelDot(q, s.v), modelDot(q, light)}
		s.minX = math.Min(s.minX, points[i][0])
		s.minY = math.Min(s.minY, points[i][1])
		maxX = math.Max(maxX, points[i][0])
		maxY = math.Max(maxY, points[i][1])
	}
	s.scale = float64(resolution-3) / math.Max(maxX-s.minX, maxY-s.minY)
	s.minX -= 1 / s.scale
	s.minY -= 1 / s.scale
	s.bias = 1.8 / s.scale
	s.depth = make([]float64, resolution*resolution)
	for i := range s.depth {
		s.depth[i] = math.Inf(-1)
	}
	// Geometry count is already bounded by the native assembly compiler. Bound
	// fill work as well; no partially built map may shade a successful result.
	budget := 8000000
	for _, tr := range o.Model.Triangles {
		var p [3][2]float64
		var z [3]float64
		x0, y0, x1, y1 := resolution, resolution, 0, 0
		for j, index := range tr.Vertices {
			q := points[index]
			p[j] = [2]float64{(q[0] - s.minX) * s.scale, (q[1] - s.minY) * s.scale}
			z[j] = q[2]
			x0 = min(x0, int(math.Floor(p[j][0])))
			y0 = min(y0, int(math.Floor(p[j][1])))
			x1 = max(x1, int(math.Ceil(p[j][0])))
			y1 = max(y1, int(math.Ceil(p[j][1])))
		}
		area := modelEdge(p[0], p[1], p[2])
		if math.Abs(area) < 1e-10 {
			continue
		}
		x0, y0, x1, y1 = max(0, x0), max(0, y0), min(resolution-1, x1), min(resolution-1, y1)
		budget -= (x1 - x0 + 1) * (y1 - y0 + 1)
		if budget < 0 {
			return nil, fmt.Errorf("native assembly exceeds shadow work budget; reduce decorative copies or explicitly disable assembly.shadow")
		}
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				q := [2]float64{float64(x) + .5, float64(y) + .5}
				a := modelEdge(p[1], p[2], q) / area
				b := modelEdge(p[2], p[0], q) / area
				c := 1 - a - b
				if a >= -1e-9 && b >= -1e-9 && c >= -1e-9 {
					index := y*resolution + x
					s.depth[index] = math.Max(s.depth[index], a*z[0]+b*z[1]+c*z[2])
				}
			}
		}
	}
	return s, nil
}

func (s *assemblyShadow) visibility(p, n [3]float64) float64 {
	incidence := modelDot(n, s.light)
	// Back-facing surfaces already receive only ambient fill. Applying their
	// self-shadow to ambient light invents striping and double-darkening.
	if incidence <= .01 {
		return 1
	}
	fx := (modelDot(p, s.u) - s.minX) * s.scale
	fy := (modelDot(p, s.v) - s.minY) * s.scale
	x, y := int(fx), int(fy)
	z := modelDot(p, s.light) + s.bias
	slopeU, slopeV := -modelDot(n, s.u)/incidence, -modelDot(n, s.v)/incidence
	blocked, total := 0., 0.
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			sx, sy := x+dx, y+dy
			if sx >= 0 && sy >= 0 && sx < s.size && sy < s.size {
				total++
				// Compare at the neighbouring sample's receiver-plane depth,
				// rather than treating every sloped receiver as horizontal.
				receiver := z + slopeU*(float64(sx)+.5-fx)/s.scale + slopeV*(float64(sy)+.5-fy)/s.scale
				if s.depth[sy*s.size+sx] > receiver {
					blocked++
				}
			}
		}
	}
	if total == 0 {
		return 1
	}
	return 1 - .24*blocked/total
}

func shadeModelShadow(c color.NRGBA, visibility float64) color.NRGBA {
	channels := []*uint8{&c.R, &c.G, &c.B}
	for _, ch := range channels {
		s := float64(*ch) / 255
		linear := s / 12.92
		if s > .04045 {
			linear = math.Pow((s+.055)/1.055, 2.4)
		}
		*ch = modelSRGB(linear * visibility)
	}
	return c
}
