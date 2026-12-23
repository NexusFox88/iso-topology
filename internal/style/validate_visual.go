package style

import (
	"math"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/iso25d"
)

// IconHasColorSuffix returns true when the iso:// URI ends with a 6-hex-digit
// color override (e.g. "iso://glyph/database/4B5563"). These always have the
// form "…/<6 hex chars>" at the end.
func IconHasColorSuffix(uri string) bool {
	parts := strings.Split(uri, "/")
	if len(parts) == 0 {
		return false
	}
	last := parts[len(parts)-1]
	if len(last) != 6 {
		return false
	}
	for _, c := range last {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

// ParseHex parses #RRGGBB or #RGB; returns (r,g,b,true) or (0,0,0,false).
func ParseHex(s string) (r, g, b uint8, ok bool) {
	s = strings.TrimSpace(s)
	if len(s) == 0 || s[0] != '#' {
		return
	}
	s = s[1:]
	switch len(s) {
	case 6:
		var v uint32
		for _, c := range s {
			v <<= 4
			switch {
			case c >= '0' && c <= '9':
				v |= uint32(c - '0')
			case c >= 'a' && c <= 'f':
				v |= uint32(c-'a') + 10
			case c >= 'A' && c <= 'F':
				v |= uint32(c-'A') + 10
			default:
				return
			}
		}
		r, g, b = uint8(v>>16), uint8(v>>8), uint8(v)
		ok = true
	case 3:
		var v uint32
		for _, c := range s {
			v <<= 4
			var nib uint32
			switch {
			case c >= '0' && c <= '9':
				nib = uint32(c - '0')
			case c >= 'a' && c <= 'f':
				nib = uint32(c-'a') + 10
			case c >= 'A' && c <= 'F':
				nib = uint32(c-'A') + 10
			default:
				return
			}
			v |= nib
		}
		r = uint8((v >> 8) & 0xf * 17)
		g = uint8((v >> 4) & 0xf * 17)
		b = uint8(v & 0xf * 17)
		ok = true
	}
	return
}

func sRGBLinear(c uint8) float64 {
	f := float64(c) / 255
	if f <= 0.04045 {
		return f / 12.92
	}
	return math.Pow((f+0.055)/1.055, 2.4)
}

func relativeLuminance(r, g, b uint8) float64 {
	return 0.2126*sRGBLinear(r) + 0.7152*sRGBLinear(g) + 0.0722*sRGBLinear(b)
}

// LumOf parses a hex colour and returns (luminance, true) or (0, false).
func LumOf(hex string) (float64, bool) {
	r, g, b, ok := ParseHex(hex)
	if !ok {
		return 0, false
	}
	return relativeLuminance(r, g, b), true
}

// ServiceCaption resolves a detached service label against its own box or
// the canvas. A transparent export has no known host background, so supply
// a neutral backing when neither ink nor backing was chosen.
func ServiceCaption(ink, box, canvas string) (string, string) {
	if ink != "" {
		return ink, box
	}
	backing := box
	if backing == "" || backing == "none" || backing == "transparent" {
		backing = canvas
	}
	lum, known := CaptionLuminance(backing)
	if !known {
		if box == "" {
			box = "#FFFFFF"
		}
		return "#000000", box
	}
	if (lum+.05)/.05 > 1.05/(lum+.05) {
		return "#000000", box
	}
	return "#FFFFFF", box
}

func CaptionLuminance(value string) (float64, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "white":
		return 1, true
	case "black":
		return 0, true
	}
	return LumOf(value)
}

// TopFillColors returns EVERY candidate colour the renderer may paint on the
// top face, in the renderer's own precedence: the v3.3 per-face `faces.top`
// override (which OUTRANKS palette) first, then palette, then the default box
// fill. A gradient contributes all its stops so the contrast check can test the
// worst one. Reading `faces` is what stops a `faces`-styled dark node (every
// preset uses faces, not palette) from being silently checked against the light
// default fill — the cause of dark-text-on-dark-faces passing validation.
func TopFillColors(st *model.Style) []string {
	if st != nil && st.Faces != nil {
		if fs := st.Faces["top"]; fs != nil && fs.Fill != nil {
			if cs := fillSpecColors(fs.Fill); len(cs) > 0 {
				return cs
			}
		}
	}
	if st != nil && st.Palette != nil {
		if st.Palette.Top != "" {
			return []string{st.Palette.Top}
		}
		if g := st.Palette.TopGradient; g != nil {
			var out []string
			if g.From != "" {
				out = append(out, g.From)
			}
			if g.To != "" {
				out = append(out, g.To)
			}
			if len(out) > 0 {
				return out
			}
		}
	}
	// Single source of truth: the same default the renderer paints.
	return []string{iso25d.DefaultIsoBox().TopFill}
}

// fillSpecColors returns a FillSpec's representative colours: the solid colour,
// or every gradient stop.
func fillSpecColors(f *model.FillSpec) []string {
	if f == nil {
		return nil
	}
	var out []string
	if f.Color != "" {
		out = append(out, f.Color)
	}
	for _, s := range f.Stops {
		if s.Color != "" {
			out = append(out, s.Color)
		}
	}
	// A pattern face (hatch/dots) paints its ink colour over the face; that ink
	// is the surface a label sits against, so it must be read too — otherwise a
	// pattern-topped node falls through to the default fill and is checked
	// against a colour that is never painted.
	if f.Pattern != nil && f.Pattern.Color != "" {
		out = append(out, f.Pattern.Color)
	}
	return out
}

// TopFillColor returns a single representative top-face fill (the first
// candidate) for checks that need one colour (vs canvas background, vs icon).
func TopFillColor(st *model.Style) string {
	if cs := TopFillColors(st); len(cs) > 0 {
		return cs[0]
	}
	return iso25d.DefaultIsoBox().TopFill
}
