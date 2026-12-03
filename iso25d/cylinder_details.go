package iso25d

import (
	"fmt"
	"math"
	"strings"
)

// Cylinder wall decorations follow the curved surface instead of pasting a
// flat rectangle over it. u is angular distance around one visible half;
// v is distance down from the top rim. The rim and all bands share the same
// ellipse, so material subdivisions cannot detach when the radius changes.
func emitCylinderWallDetails(sb *strings.Builder, name string, cx, cy, rx, ry, height float64, surface *FaceSurface) {
	if surface == nil || len(surface.Details) == 0 || rx <= 0 || height <= 0 {
		return
	}
	point := func(u, v float64) [2]float64 {
		angle := u * math.Pi / 2
		if name == "right" {
			angle += math.Pi / 2
		}
		return [2]float64{cx - rx*math.Cos(angle), cy + ry*math.Sin(angle) + v*height}
	}
	var ink strings.Builder
	for i, d := range surface.Details {
		if FaceDetailError(d) != "" {
			continue
		}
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
		emit := func(x, y, w, h float64, ellipse, divider bool) {
			var pts [][2]float64
			if ellipse {
				for j := 0; j < 48; j++ {
					a := 2 * math.Pi * float64(j) / 48
					pts = append(pts, point(x+w*(1+math.Cos(a))/2, y+h*(1+math.Sin(a))/2))
				}
			} else if divider {
				for j := 0; j <= 24; j++ {
					pts = append(pts, point(x+w*float64(j)/24, y+h/2))
				}
			} else {
				// Sample the four rounded corners in surface units. Radius
				// is a fraction of the smaller physical dimension, as on boxes.
				r := d.Radius * math.Min(w*rx*math.Pi/2, h*height)
				ru, rv := r/(rx*math.Pi/2), r/height
				corners := [][3]float64{{x + w - ru, y + rv, -math.Pi / 2}, {x + w - ru, y + h - rv, 0}, {x + ru, y + h - rv, math.Pi / 2}, {x + ru, y + rv, math.Pi}}
				// Curved horizontal edges are sampled in surface space.
				var sampled [][2]float64
				if r == 0 {
					for j := 0; j <= 24; j++ {
						sampled = append(sampled, point(x+w*float64(j)/24, y))
					}
					for j := 24; j >= 0; j-- {
						sampled = append(sampled, point(x+w*float64(j)/24, y+h))
					}
					pts = sampled
				} else {
					// Join the rounded ends with samples along the top/bottom
					// rim. Interpolate in local coordinates before projection.
					pts = nil
					for k, c := range corners {
						for j := 0; j <= 8; j++ {
							a := c[2] + math.Pi/2*float64(j)/8
							pts = append(pts, point(c[0]+ru*math.Cos(a), c[1]+rv*math.Sin(a)))
						}
						next := corners[(k+1)%4]
						a := c[2] + math.Pi/2
						u0, v0 := c[0]+ru*math.Cos(a), c[1]+rv*math.Sin(a)
						u1, v1 := next[0]+ru*math.Cos(next[2]), next[1]+rv*math.Sin(next[2])
						for j := 1; j < 24; j++ {
							t := float64(j) / 24
							pts = append(pts, point(u0+(u1-u0)*t, v0+(v1-v0)*t))
						}
					}
				}
			}
			path := polygonDetailPath(pts)
			if divider {
				path = strings.TrimSuffix(path, "Z")
			}
			fmt.Fprintf(&ink, `<path data-detail="%s" data-detail-index="%d" d="%s" fill="%s" stroke="%s" stroke-width="%.2f"/>`, d.Kind, i, path, escapeAttr(fill), escapeAttr(stroke), sw)
		}
		switch d.Kind {
		case "slots":
			n := d.Count
			if n == 0 {
				n = 3
			}
			h := d.H / float64(2*n-1)
			for j := 0; j < n; j++ {
				emit(d.X, d.Y+2*float64(j)*h, d.W, h, false, false)
			}
		case "indicator":
			emit(d.X, d.Y, d.W, d.H, true, false)
		default:
			emit(d.X, d.Y, d.W, d.H, false, d.Kind == "divider")
		}
	}
	if ink.Len() > 0 {
		a, b, c, d := point(0, 0), point(0, 1), point(1, 1), point(1, 0)
		clip := fmt.Sprintf("M %.2f %.2f L %.2f %.2f A %.2f %.2f 0 0 0 %.2f %.2f L %.2f %.2f A %.2f %.2f 0 0 1 %.2f %.2f Z", a[0], a[1], b[0], b[1], rx, ry, c[0], c[1], d[0], d[1], rx, ry, a[0], a[1])
		id := "detail-clip-" + name
		fmt.Fprintf(sb, `<defs><clipPath id="%s" clipPathUnits="userSpaceOnUse"><path d="%s"/></clipPath></defs><g data-face="%s-details" pointer-events="none" clip-path="url(#%s)">%s</g>`, id, clip, name, id, ink.String())
	}
}
