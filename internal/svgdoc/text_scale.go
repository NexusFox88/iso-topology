package svgdoc

import (
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/NexusFox88/iso-topology/textmetrics"
)

// TextScale observes submitted font em sizes after SVG transforms. It does not
// measure glyph ink, contrast, clipping, font fallback or accessibility. Unknown
// transforms/CSS remain unmeasured rather than receiving a reassuring estimate.
type TextScale struct {
	Text, ID              string
	FontSize, ProjectedEm float64
}
type TypographyScale struct {
	Width      float64
	Height     float64
	Text       []TextScale
	Unmeasured int
}
type textScaleFrame struct {
	matrix                [4]float64
	font                  float64
	known, hidden, inDefs bool
	id                    string
	visibility            string
}

// CompactFontData removes the cost of scanning base64 font bytes for
// read-only observers. Never use the result as output or for offset lookups.
func CompactFontData(svg string) string {
	// A single embedded face can contain hundreds of KiB of base64. Only
	// collapse exact immutable font resources. Keep the XML elements and
	// attributes, including their boundaries with any author styles.
	for _, font := range textmetrics.FontsInSVG(svg) {
		css := font.CSS()
		if start := strings.Index(css, ";base64,"); start >= 0 {
			start += len(";base64,")
			if end := strings.IndexByte(css[start:], ')'); end >= 0 {
				svg = strings.ReplaceAll(svg, css, css[:start]+"AA=="+css[start+end:])
			}
		}
	}
	return svg
}

func InspectTypographyScale(svg string) (TypographyScale, error) {
	var out TypographyScale
	root, err := FindRootSVG(svg)
	if err != nil {
		return out, err
	}
	_, _, out.Width, out.Height, err = ParseViewBox(ExtractAttr(root.Tag(), "viewBox"))
	if err != nil {
		return out, err
	}
	svg = CompactFontData(svg)
	dec := xml.NewDecoder(strings.NewReader(svg))
	// Only emitted attributes and inline styles are measured. A stylesheet that
	// can override sizing or visibility makes the estimate incomplete, even if
	// it occurs after the text. Embedded font resources do not change em size.
	knownCSS := true
	for _, style := range textStyleBlock.FindAllStringSubmatch(svg, -1) {
		css := textFontFace.ReplaceAllString(style[1], "")
		if textSizingCSS.MatchString(css) {
			knownCSS = false
		}
	}
	frames := []textScaleFrame{{matrix: [4]float64{1, 0, 0, 1}, known: knownCSS}}
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return out, err
		}
		switch e := tok.(type) {
		case xml.StartElement:
			f := frames[len(frames)-1]
			attrs := map[string]string{}
			for _, a := range e.Attr {
				attrs[a.Name.Local] = a.Value
			}
			for _, decl := range strings.Split(attrs["style"], ";") {
				key, value, ok := strings.Cut(decl, ":")
				if ok {
					attrs[strings.TrimSpace(key)] = strings.TrimSpace(value)
				}
			}
			if id := attrs["data-part-id"]; id != "" {
				f.id = id
			} else if id := attrs["id"]; id != "" {
				f.id = id
			}
			if v, ok := attrs["font-size"]; ok {
				f.font, err = strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(v), "px"), 64)
				if err != nil {
					f.font = 0
				}
			}
			if attrs["font"] != "" {
				f.known = false
			}
			if v := attrs["visibility"]; v != "" {
				f.visibility = v
			}
			if attrs["display"] == "none" || attrs["opacity"] == "0" {
				f.hidden = true
			}
			f.inDefs = f.inDefs || e.Name.Local == "defs" || e.Name.Local == "symbol" || e.Name.Local == "clipPath" || e.Name.Local == "mask" || e.Name.Local == "pattern"
			if transform := attrs["transform"]; transform != "" {
				m, ok := textTransform(transform)
				f.known = f.known && ok
				f.matrix = multiplyTextLinear(f.matrix, m)
			}
			if e.Name.Local == "svg" && len(frames) > 1 {
				f.known = false
			} // nested viewport scaling is outside this observer
			if e.Name.Local == "text" {
				var body struct {
					Text     string     `xml:",chardata"`
					Children []struct{} `xml:",any"`
				}
				if err := dec.DecodeElement(&body, &e); err != nil {
					return out, err
				}
				if f.hidden || f.visibility == "hidden" || f.visibility == "collapse" || f.inDefs || strings.TrimSpace(body.Text) == "" && len(body.Children) == 0 {
					continue
				}
				if !f.known || f.font <= 0 || math.IsNaN(f.font) || math.IsInf(f.font, 0) || len(body.Children) > 0 || attrs["textLength"] != "" {
					out.Unmeasured++
					continue
				}
				scale := textMinimumScale(f.matrix)
				if math.IsNaN(scale) || math.IsInf(scale, 0) || math.IsInf(f.font*scale, 0) {
					out.Unmeasured++
					continue
				}
				if scale > 0 {
					out.Text = append(out.Text, TextScale{Text: body.Text, ID: f.id, FontSize: f.font, ProjectedEm: f.font * scale})
				}
				continue
			}
			frames = append(frames, f)
		case xml.EndElement:
			if len(frames) <= 1 {
				return out, fmt.Errorf("unbalanced SVG")
			}
			frames = frames[:len(frames)-1]
		}
	}
}

var textTransformOp = regexp.MustCompile(`([A-Za-z]+)\s*\(([^()]*)\)`)
var textTransformNum = regexp.MustCompile(`[+-]?(?:\d*\.\d+|\d+\.?\d*)(?:[eE][+-]?\d+)?`)
var textStyleBlock = regexp.MustCompile(`(?is)<style\b[^>]*>(.*?)</style\s*>`)
var textFontFace = regexp.MustCompile(`(?is)@font-face\s*\{[^}]*\}`)
var textSizingCSS = regexp.MustCompile(`(?i)(?:font(?:-size)?|transform|display|visibility|opacity)\s*:|@import`)

func textTransform(s string) ([4]float64, bool) {
	result := [4]float64{1, 0, 0, 1}
	last := 0
	for _, idx := range textTransformOp.FindAllStringSubmatchIndex(s, -1) {
		if strings.Trim(s[last:idx[0]], " ,\t\r\n") != "" {
			return result, false
		}
		name, raw := s[idx[2]:idx[3]], s[idx[4]:idx[5]]
		nums := textTransformNum.FindAllString(raw, -1)
		if strings.Trim(textTransformNum.ReplaceAllString(raw, ""), " ,\t\r\n") != "" {
			return result, false
		}
		values := make([]float64, len(nums))
		for i, n := range nums {
			v, err := strconv.ParseFloat(n, 64)
			if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
				return result, false
			}
			values[i] = v
		}
		m := [4]float64{1, 0, 0, 1}
		switch name {
		case "matrix":
			if len(values) != 6 {
				return result, false
			}
			m = [4]float64{values[0], values[1], values[2], values[3]}
		case "translate":
			if len(values) < 1 || len(values) > 2 {
				return result, false
			}
		case "rotate":
			if len(values) != 1 && len(values) != 3 {
				return result, false
			}
			r := values[0] * math.Pi / 180
			m = [4]float64{math.Cos(r), math.Sin(r), -math.Sin(r), math.Cos(r)}
		case "scale":
			if len(values) < 1 || len(values) > 2 {
				return result, false
			}
			y := values[0]
			if len(values) == 2 {
				y = values[1]
			}
			m = [4]float64{values[0], 0, 0, y}
		case "skewX", "skewY":
			if len(values) != 1 {
				return result, false
			}
			k := math.Tan(values[0] * math.Pi / 180)
			if name == "skewX" {
				m[2] = k
			} else {
				m[1] = k
			}
		default:
			return result, false
		}
		result = multiplyTextLinear(result, m)
		last = idx[1]
	}
	return result, last > 0 && strings.Trim(s[last:], " ,\t\r\n") == ""
}
func multiplyTextLinear(a, b [4]float64) [4]float64 {
	return [4]float64{a[0]*b[0] + a[2]*b[1], a[1]*b[0] + a[3]*b[1], a[0]*b[2] + a[2]*b[3], a[1]*b[2] + a[3]*b[3]}
}

// Smallest singular value: the most compressed direction of a transformed em.
// Use determinant/largest-singular-value to avoid catastrophic cancellation.
func textMinimumScale(m [4]float64) float64 {
	q := m[0]*m[0] + m[1]*m[1] + m[2]*m[2] + m[3]*m[3]
	det := math.Abs(m[0]*m[3] - m[1]*m[2])
	largest := math.Sqrt((q + math.Sqrt(math.Max(0, q*q-4*det*det))) / 2)
	if largest == 0 {
		return 0
	}
	return det / largest
}

// ApplyLinearTransform composes the linear part of an SVG transform with the
// parent frame. Translation is irrelevant for checking directions and scale.
func ApplyLinearTransform(parent [4]float64, transform string) ([4]float64, bool) {
	m, ok := textTransform(transform)
	return multiplyTextLinear(parent, m), ok
}
