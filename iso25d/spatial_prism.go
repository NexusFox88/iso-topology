package iso25d

import "strings"

func prismSpatialBody(shape string, b IsoBoxOpts, w, d, h float64) SpatialBody {
	out := SpatialBody{Size: [3]float64{w, d, h}}
	sides := 6
	switch shape {
	case "triprism":
		sides = 3
	case "octprism":
		sides = 8
	}
	base := prismBase(w, d, sides)
	out.PrismFootprint = base
	stroke, width := b.Stroke, b.StrokeWidth
	if stroke == "" {
		stroke = "#1F2433"
	}
	if width <= 0 {
		width = 1.4
	}
	if strings.EqualFold(strings.TrimSpace(stroke), "none") {
		width = 0
	} else if b.StrokeDasharray != "" || fillAlpha(stroke).lo != 1 {
		out.Reason = "non-solid face stroke"
		return out
	}
	// The existing provider determines visible sides and painter order. World
	// vertices retain the emitter's bottom/top edge order for depth interpolation.
	provider := PrismShapeProvider{}
	for _, f := range provider.Faces(w, d, h, map[string]any{"sides": sides}) {
		if !f.Visible {
			continue
		}
		a := gradientAlpha(b.TopFill, b.TopGradient)
		if f.Name != "top" {
			if f.Normal[0] >= f.Normal[1] {
				a = gradientAlpha(b.RightFill, b.RightGradient)
			} else {
				a = gradientAlpha(b.LeftFill, b.LeftGradient)
			}
		}
		if overrideAlpha(a, b.FaceSurfaces, f.Name).lo != 1 {
			out.Reason = "non-opaque face: " + f.Name
			return out
		}
		if fs := surfaceFor(b.FaceSurfaces, f.Name); fs != nil && len(fs.Strokes) > 0 {
			out.Reason = "layered face stroke"
			return out
		}
		face := SpatialFace{Name: f.Name, StrokeWidth: width}
		// Provider coordinates are exactly isometric projections on a known plane.
		// Top vertices have z=h; each side has bottom/top/top/bottom vertices.
		for i, p := range f.Points {
			z := h
			if f.Name != "top" && (i == 0 || i == 3) {
				z = 0
			}
			sx, sy := p[0]-d*cos30, p[1]-h
			face.World = append(face.World, [3]float64{sy + z + sx/(2*cos30), sy + z - sx/(2*cos30), z})
		}
		out.Faces = append(out.Faces, face)
	}
	return out
}
