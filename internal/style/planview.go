package style

import (
	"fmt"
	"math"

	"github.com/NexusFox88/iso-topology/internal/brand"
	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
)

const (
	PlanPad       = 28.0 // breathing margin around the content bbox (px)
	PlanRadius    = 6.0
	PlanFontTitle = 13.0
	PlanFontLabel = 11.0
)

func PlanLineW(r geometry.PlanRect) float64 {
	if r.Container {
		return 1.4
	}
	return 1.2
}

// PlanIsDark reports whether a colour is dark enough to want light ink on top
// (relative luminance < 0.5). Non-hex inputs default to light (false).
func PlanIsDark(hex string) bool {
	r, g, b, ok := ParseHex6(hex)
	if !ok {
		return false
	}
	lum := (0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b)) / 255
	return lum < 0.5
}

func ParseHex6(s string) (r, g, b int, ok bool) {
	if len(s) != 7 || s[0] != '#' {
		return 0, 0, 0, false
	}
	var v int
	if _, err := fmt.Sscanf(s[1:], "%06x", &v); err != nil {
		return 0, 0, 0, false
	}
	return v >> 16 & 0xff, v >> 8 & 0xff, v & 0xff, true
}

// PlanEdgeStyle resolves paint values shared by routing clearance and rendering.
// Dash is a numeric pattern; only the renderer serializes SVG attributes.
func PlanEdgeStyle(c *model.Connector) (string, string, float64, string) {
	stroke := "#27364b"
	casing := "#eef2f8"
	if c.Stroke != nil && c.Stroke.Color != "" {
		stroke = c.Stroke.Color
		// keep the halo opposite the ink so a custom colour still pops.
		if PlanIsDark(stroke) {
			casing = "#f1f5f9"
		} else {
			casing = "#1e293b"
		}
	}
	sw := 2.4 // bolder than iso hairlines so the flow reads at a glance
	if c.Stroke != nil && c.Stroke.Width != nil && *c.Stroke.Width > 0 {
		sw = *c.Stroke.Width
	}
	dash := ""
	if c.Stroke != nil {
		dash, _ = ConnectorDash(c.Stroke.Dash)
	}
	return stroke, casing, sw, dash
}

// PlanIcon reserves a strip inside the existing footprint. Both title
// measurement and paint consume this same budget, leaving ports unchanged.
func PlanIcon(r geometry.PlanRect) (size, reserve float64) {
	if r.ServiceIcon == "" || r.Container {
		return 0, 0
	}
	size = math.Max(0, math.Min(r.W-16, r.D-12))
	if i, ok := brand.Identify(r.ServiceIcon); ok && i.Size > 0 {
		if r.Label == "" {
			return i.Size, 0
		}
		return i.Size, i.Size + 6
	}
	if r.Label == "" {
		return size * .8, 0
	}
	// A single rounding step keeps half-centipixel icon origins on the
	// same side of the SVG rounding boundary on ARM64 and WASM.
	available := math.FMA(-2.35, r.FontSize, size) - 6
	size = math.Max(0, math.Min(size*.58, available))
	if size == 0 {
		return 0, 0
	}
	return size, size + 6
}
