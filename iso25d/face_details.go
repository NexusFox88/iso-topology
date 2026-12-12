package iso25d

import (
	"fmt"
	"math"
	"strings"
)

// FaceDetail describes a procedural component on a face, in normalized local
// coordinates. Fill and stroke are explicit; count is bounded to keep repeated
// slots cheap. Decorations never create hit targets or change node geometry.
type FaceDetail struct {
	RadiusLimit, MinSpacing *float64
	Kind                    string
	X, Y, W, H              float64
	Fill, Stroke            string
	StrokeWidth, Radius     float64
	Count                   int
}

// FaceDetailError is the shared contract for renderer and diagnostic callers.
// Invalid details are omitted by rendering and identified by validation.
func FaceDetailError(d FaceDetail) string {
	for _, limit := range []*float64{d.RadiusLimit, d.MinSpacing} {
		if limit != nil && (math.IsNaN(*limit) || math.IsInf(*limit, 0) || *limit < 0) {
			return "radiusLimit and minSpacing must be finite and non-negative"
		}
	}
	if d.MinSpacing != nil && d.Kind != "slots" {
		return "minSpacing is only supported for decorative slots"
	}
	switch d.Kind {
	case "inset", "divider", "slots", "indicator":
	default:
		return "kind must be inset, divider, slots or indicator"
	}
	for _, v := range []float64{d.X, d.Y, d.W, d.H, d.StrokeWidth, d.Radius} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "detail coordinates and paint sizes must be finite"
		}
	}
	if d.X < 0 || d.Y < 0 || d.W <= 0 || d.H <= 0 || d.X+d.W > 1+1e-9 || d.Y+d.H > 1+1e-9 {
		return "detail region must have positive dimensions and fit inside normalized face bounds [0,1]"
	}
	if d.Radius < 0 || d.Radius > .5 || d.StrokeWidth < 0 || d.Count < 0 || d.Count > 32 {
		return "radius must be 0..0.5, strokeWidth non-negative, and count 0..32"
	}
	return ""
}

// emitFaceDetails clips in projected space, then draws in the face's local
// coordinate system. This keeps rounded corners, lighting orientation, scaling,
// SVG export and native/WASM behavior consistent without raster textures.
func emitFaceDetails(sb *strings.Builder, name, clipPath string, frame [6]float64, width, height float64, surface *FaceSurface) {
	if surface == nil || len(surface.Details) == 0 || width <= 0 || height <= 0 {
		return
	}
	var content strings.Builder
	for i, d := range surface.Details {
		if FaceDetailError(d) != "" {
			continue
		}
		x, y, w, h := d.X*width, d.Y*height, d.W*width, d.H*height
		fill, stroke := d.Fill, d.Stroke
		if fill == "" {
			fill = "none"
		}
		if stroke == "" {
			stroke = "none"
		}
		sw := d.StrokeWidth
		if sw == 0 {
			sw = 1
		}
		attrs := fmt.Sprintf(` data-detail="%s" data-detail-index="%d" fill="%s" stroke="%s" stroke-width="%.2f"`, d.Kind, i, escapeAttr(fill), escapeAttr(stroke), sw)
		switch d.Kind {
		case "inset":
			fmt.Fprintf(&content, `<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="%.2f"%s/>`, x, y, w, h, detailRadius(d, w, h), attrs)
		case "divider":
			fmt.Fprintf(&content, `<path d="M %.2f %.2f L %.2f %.2f"%s/>`, x, y+h/2, x+w, y+h/2, attrs)
		case "indicator":
			fmt.Fprintf(&content, `<ellipse cx="%.2f" cy="%.2f" rx="%.2f" ry="%.2f"%s/>`, x+w/2, y+h/2, w/2, h/2, attrs)
		case "slots":
			n := detailSlotCount(d, h)
			slotH := h / float64(2*n-1)
			for j := 0; j < n; j++ {
				fmt.Fprintf(&content, `<rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" rx="%.2f"%s/>`, x, y+2*float64(j)*slotH, w, slotH, detailRadius(d, w, slotH), attrs)
			}
		}
	}
	if content.Len() == 0 {
		return
	}
	id := "detail-clip-" + name
	fmt.Fprintf(sb, `<defs><clipPath id="%s" clipPathUnits="userSpaceOnUse"><path d="%s"/></clipPath></defs>`, id, clipPath)
	fmt.Fprintf(sb, `<g data-face="%s-details" pointer-events="none" clip-path="url(#%s)"><g transform="matrix(%.6f %.6f %.6f %.6f %.2f %.2f)">%s</g></g>`, name, id, frame[0], frame[1], frame[2], frame[3], frame[4], frame[5], content.String())
}

func polygonDetailPath(points [][2]float64) string {
	var b strings.Builder
	for i, p := range points {
		op := "L"
		if i == 0 {
			op = "M"
		}
		fmt.Fprintf(&b, "%s %.2f %.2f ", op, p[0], p[1])
	}
	b.WriteString("Z")
	return b.String()
}

func boxDetailFrame(name string, w, d, ox, oy float64) [6]float64 {
	switch name {
	case "left":
		return [6]float64{cos30, sin30, 0, 1, ox - cos30*d, oy + sin30*d}
	case "right":
		return [6]float64{cos30, -sin30, 0, 1, ox + cos30*(w-d), oy + sin30*(w+d)}
	default:
		return [6]float64{cos30, sin30, -cos30, sin30, ox, oy}
	}
}

// Limits are measured in face-local world units, not SVG/CSS pixels. The
// legacy normalized path is unchanged when no explicit limit is supplied.
func detailRadius(d FaceDetail, w, h float64) float64 {
	r := d.Radius * math.Min(w, h)
	if d.RadiusLimit != nil {
		r = math.Min(r, *d.RadiusLimit)
	}
	return r
}

// Count is the maximum decorative repetition when minSpacing is enabled.
// The height of a slot and the gap between slots are equal. Reduce only
// decorative repetitions; never create or remove architectural objects.
func detailSlotCount(d FaceDetail, height float64) int {
	n := d.Count
	if n == 0 {
		n = 3
	}
	if d.MinSpacing != nil && *d.MinSpacing > 0 {
		for n > 1 && height/float64(2*n-1) < *d.MinSpacing {
			n--
		}
	}
	return n
}
