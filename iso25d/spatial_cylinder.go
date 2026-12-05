package iso25d

import (
	"fmt"
	"math"
	"strings"
)

// Cylinder surfaces are inscribed facets with a bounded world-space sagitta.
// Collision queries retain the analytic circle, independently of tessellation.
// The original ellipse/arc SVG is still painted, without subdivision seams.
func cylinderSpatialBody(shape string, o ConvertOpts, w, d, h float64) SpatialBody {
	out := SpatialBody{Size: [3]float64{w, d, h}}
	c := DefaultIsoCylinder()
	applyCylinder(o, &c)
	paint := ShapePaint(shape, o, 1)
	// Clipped face details can make paint coverage conservative, but cannot
	// erase an already opaque underlying face. Require all three solid fills.
	if len(paint.Polygons) != 3 {
		out.Reason = "non-opaque cylinder surface"
		return out
	}
	for _, name := range []string{"top", "left", "right"} {
		if f := surfaceFor(c.FaceSurfaces, name); f != nil && len(f.Strokes) > 0 {
			out.Reason = "layered face stroke"
			return out
		}
	}
	width := c.StrokeWidth
	if strings.EqualFold(strings.TrimSpace(c.Stroke), "none") || strings.TrimSpace(c.Stroke) == "" {
		width = 0
	} else if c.StrokeDasharray != "" || fillAlpha(c.Stroke).lo != 1 {
		out.Reason = "non-solid face stroke"
		return out
	}
	// Projecting a world XY circle scales its horizontal radius by sqrt(3/2).
	// The existing cylinder emits rx=w/2, ry=rx/sqrt(3), centered at (w/2,d/2).
	radius := w / math.Sqrt(6)
	const tolerance = .005
	count := 32
	if radius > tolerance {
		count = int(math.Ceil(math.Pi / math.Acos(1-tolerance/radius)))
	}
	count = (count + 3) / 4 * 4
	if count > 512 || count < 4 {
		out.Reason = "cylinder surface approximation budget"
		return out
	}
	out.CylinderRadius = radius
	out.SurfaceError = radius * (1 - math.Cos(math.Pi/float64(count)))
	top := make([][3]float64, count)
	bottom := make([][3]float64, count)
	// theta=0 is the right screen tangent; theta=pi the left tangent.
	for i := range top {
		theta := 2 * math.Pi * float64(i) / float64(count)
		sx, sy := w/2*math.Cos(theta), w/2/math.Sqrt(3)*math.Sin(theta)
		top[i] = [3]float64{w/2 + sy + sx/(2*cos30), d/2 + sy - sx/(2*cos30), h}
		bottom[i] = top[i]
		bottom[i][2] = 0
	}
	out.Faces = append(out.Faces, SpatialFace{Name: "top", World: top})
	for i := 0; i < count/2; i++ {
		out.Faces = append(out.Faces, SpatialFace{Name: fmt.Sprintf("side-%d", i), World: [][3]float64{top[i], top[i+1], bottom[i+1], bottom[i]}})
	}
	add := func(a, b [3]float64) {
		if width > 0 {
			out.Strokes = append(out.Strokes, SpatialStroke{World: [2][3]float64{a, b}, Width: width})
		}
	}
	for i := range top {
		add(top[i], top[(i+1)%count])
	}
	for i := 0; i < count/2; i++ {
		add(bottom[i], bottom[i+1])
	}
	add(top[0], bottom[0])
	add(top[count/2], bottom[count/2])
	return out
}
