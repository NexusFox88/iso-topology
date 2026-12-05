package iso25d

import (
	"fmt"
	"strings"
)

func roundedSpatialBody(shape string, o ConvertOpts, b IsoBoxOpts, w, d, h float64) SpatialBody {
	out := SpatialBody{Size: [3]float64{w, d, h}}
	points, front := roundedBodyGeometry(w, d, h, b.CornerRadius)
	split := frontCornerSplit(points, front)
	splitFaces := b.FaceSplit && split > 0 && split < len(front)-1
	faces := 2
	if splitFaces {
		faces = 3
	}
	// Reuse the emitter-aligned material precedence. A missing opaque face or
	// uncertain coverage must not be replaced by an invented solid surface.
	paint := ShapePaint(shape, o, 1)
	if paint.Uncertain || len(paint.Polygons) != faces {
		out.Reason = "non-opaque rounded surface"
		return out
	}
	for _, name := range []string{"top", "left", "right", "side"} {
		if fs := surfaceFor(b.FaceSurfaces, name); fs != nil && len(fs.Strokes) > 0 {
			out.Reason = "layered face stroke"
			return out
		}
	}
	stroke, width := b.Stroke, b.StrokeWidth
	if stroke == "" {
		stroke = "#1F2433"
	}
	if width <= 0 {
		width = 1.4
	}
	if strings.EqualFold(strings.TrimSpace(stroke), "none") {
		width = 0
	} else if strings.TrimSpace(b.StrokeDasharray) != "" || fillAlpha(stroke).lo != 1 {
		out.Reason = "non-solid face stroke"
		return out
	}
	outline := sampleRoundedRectCW(w, d, roundedRadius(w, d, b.CornerRadius))
	out.PrismFootprint = outline
	top := make([][3]float64, len(outline))
	bottom := make([][3]float64, len(outline))
	for i, q := range outline {
		top[i] = [3]float64{q[0], q[1], h}
		bottom[i] = [3]float64{q[0], q[1], 0}
	}
	// A rounded side band is not a plane. Each visible outline segment creates
	// its own physical quad; the top uses the same complete polygon as the SVG.
	out.Faces = append(out.Faces, SpatialFace{Name: "top", World: top})
	for i := 0; i+1 < len(front); i++ {
		a, z := front[i], front[i+1]
		out.Faces = append(out.Faces, SpatialFace{Name: fmt.Sprintf("side-%d", i), World: [][3]float64{top[a], top[z], bottom[z], bottom[a]}})
	}
	addStroke := func(a, z [3]float64) {
		if width > 0 {
			out.Strokes = append(out.Strokes, SpatialStroke{World: [2][3]float64{a, z}, Width: width})
		}
	}
	for i, a := range top {
		addStroke(a, top[(i+1)%len(top)])
	}
	if len(front) >= 2 {
		addStroke(top[front[0]], bottom[front[0]])
		for i := 0; i+1 < len(front); i++ {
			addStroke(bottom[front[i]], bottom[front[i+1]])
		}
		last := front[len(front)-1]
		addStroke(bottom[last], top[last])
		if splitFaces {
			i := front[split]
			addStroke(top[i], bottom[i])
		}
	}
	return out
}
