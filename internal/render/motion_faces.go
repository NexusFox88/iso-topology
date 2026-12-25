package render

import (
	"fmt"
	"math"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/motion"
)

// Capacity follows a vertical generator of the authored solid. The first
// two points of each planar side, or of a cylinder half, share an x value.
func sideHeight(shape string) float64 {
	var x1, x2, y1, y2 float64
	switch {
	case strings.HasPrefix(shape, "<polygon"):
		_, after, found := strings.Cut(shape, `points="`)
		if !found {
			return 0
		}
		if _, err := fmt.Sscanf(after, "%f,%f %f,%f", &x1, &y1, &x2, &y2); err != nil {
			return 0
		}
	case strings.HasPrefix(shape, "<path"):
		_, after, found := strings.Cut(shape, `d="`)
		if !found {
			return 0
		}
		if _, err := fmt.Sscanf(after, "M %f %f L %f %f", &x1, &y1, &x2, &y2); err != nil {
			return 0
		}
	}
	if math.Abs(x1-x2) > .01 {
		return 0
	}
	return math.Abs(y1 - y2)
}

func (c motionClock) fraction(e motion.Event) (float64, float64, float64) {
	a, b := 0.0, 1.0
	if e.FromPct != nil {
		a = float64(*e.FromPct) / 100
	}
	if e.ToPct != nil {
		b = float64(*e.ToPct) / 100
	}
	return a, b, a + (b-a)*c.progress(e.Start, e.End)
}

func (c motionClock) capacity(e motion.Event, side motionElement, id string, height float64) string {
	a, b, current := c.fraction(e)
	y := func(fraction float64) float64 { return height * (1 - fraction) }
	transform := c.tween("transform", e.Start, e.End, y(a), y(b))
	transform = strings.ReplaceAll(transform, "animate", "animateTransform")
	transform = strings.Replace(transform, `attributeName="transform"`, `attributeName="transform" type="translate"`, 1)
	if transform != "" {
		before, tail, _ := strings.Cut(transform, `values="`)
		values, after, _ := strings.Cut(tail, `"`)
		transform = before + `values="0 ` + strings.ReplaceAll(values, ";", ";0 ") + `"` + after
	}
	var stripes strings.Builder
	if e.Effect == "stack" {
		for i := 1; i < 4; i++ {
			fmt.Fprintf(&stripes, `<g transform="translate(0 %.3f)">%s fill="none" stroke="#111318" stroke-width="2"/></g>`, height*float64(i)/4, side.shape)
		}
	}
	// The side itself clips the translated shape, including both elliptical
	// boundaries on a cylinder. Neither foreground labels nor logos move.
	content := fmt.Sprintf(`<defs><clipPath id="%s">%s/></clipPath></defs><g clip-path="url(#%s)"><g transform="translate(0 %s)">%s%s fill="%s" fill-opacity=".80"/></g>%s</g>`, id, side.shape, id, number(y(current)), transform, side.shape, e.Color, stripes.String())
	return c.group(e.Start, e.Until, content)
}

func (c motionClock) surface(e motion.Event, face motionElement, id string) string {
	if e.Effect == "sweep" || e.Effect == "progress" {
		a, b, at := c.fraction(e)
		var stops strings.Builder
		stop := func(x, y, z, opacity float64) {
			fmt.Fprintf(&stops, `<stop stop-color="%s" stop-opacity="%.2f" offset="%s">%s</stop>`, e.Color, opacity, number(z), c.tween("offset", e.Start, e.End, x, y))
		}
		if e.Effect == "sweep" {
			stop(0, .78, .78*at, 0)
			stop(.11, .89, .11+.78*at, .58)
			stop(.22, 1, .22+.78*at, 0)
		} else {
			stop(a, b, at, .64)
			stop(a, b, at, 0)
		}
		return fmt.Sprintf(`<defs><linearGradient id="%s">%s</linearGradient></defs>%s fill="url(#%s)" stroke="none"/>`, id, stops.String(), face.shape, id)
	}
	dash := ""
	switch e.State {
	case "unknown":
		dash = ` stroke-dasharray="3 12" stroke-linecap="round"`
	case "waiting":
		dash = ` stroke-dasharray="9 7"`
	case "degraded", "draining":
		dash = ` stroke-dasharray="24 5 4 5"`
	case "failed":
		dash = ` stroke-dasharray="22 4 4 4"`
	}
	width, tint := 5, ".10"
	if e.Effect == "state" {
		width, tint = 8, ".19"
	}
	return fmt.Sprintf(`%s fill="%s" fill-opacity="%s" stroke="%s" stroke-width="%d" stroke-linejoin="round"%s/>`, face.shape, e.Color, tint, e.Color, width, dash)
}
