package svgdoc

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Sentinel errors for the Checked helpers. All of them mean "the input
// was left untouched"; they exist so callers/tests can tell WHY.
var (
	ErrNoSVGTag       = errors.New("svgutil: no root <svg> open tag found")
	ErrUnclosedSVGTag = errors.New("svgutil: root <svg> open tag is unterminated")
	ErrNoViewBox      = errors.New("svgutil: root <svg> has no viewBox attribute")
	ErrBadViewBox     = errors.New("svgutil: malformed viewBox attribute")
	ErrBadDims        = errors.New("svgutil: viewBox is non-finite or overflows integer snapping")
	ErrBadCanvasBg    = errors.New("svgutil: canvas-bg rect is not a self-closing tag")
)

// rootSVG is the located root <svg ...> open tag of a document.
type rootSVG struct {
	doc   string
	start int // index of '<'
	end   int // index just past '>'
}

func (r rootSVG) Tag() string { return r.doc[r.start:r.end] }

func (r rootSVG) Body() string { return r.doc[r.end:] }

// Rebuild re-assembles the document around a modified tag/body.
func (r rootSVG) Rebuild(newTag, newBody string) string {
	return r.doc[:r.start] + newTag + newBody
}

// FindRootSVG locates the root <svg ...> open tag. Unlike a bare
// strings.Index(svg, ">"), the closing '>' search honours quoted attribute
// values, so a '>' inside e.g. a font-family or aria-label attribute can't
// truncate the header.
func FindRootSVG(svg string) (rootSVG, error) {
	from := 0
	for {
		i := strings.Index(svg[from:], "<svg")
		if i < 0 {
			return rootSVG{}, ErrNoSVGTag
		}
		i += from
		// Require a real tag boundary after "<svg" so "<svgfoo" (or an
		// element like <svgdef>) is not mistaken for the root element.
		after := i + len("<svg")
		if after >= len(svg) {
			return rootSVG{}, ErrUnclosedSVGTag
		}
		if c := svg[after]; c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '>' || c == '/' {
			end := tagCloseIndex(svg, i)
			if end < 0 {
				return rootSVG{}, ErrUnclosedSVGTag
			}
			return rootSVG{doc: svg, start: i, end: end + 1}, nil
		}
		from = after
	}
}

// tagCloseIndex returns the index of the '>' that closes the tag opened at
// s[lt] == '<', skipping any '>' inside quoted attribute values.
// Returns -1 when the tag never closes.
func tagCloseIndex(s string, lt int) int {
	var quote byte
	for i := lt + 1; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '>':
			return i
		}
	}
	return -1
}

func isXMLSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

// attrValueSpan scans ONE element open tag (`<name a="v" b="w" ...>` or the
// self-closing form) and returns the byte range [valStart, valEnd) of the
// value of the attribute whose FULL name is name. Order-independent and
// immune to prefix/suffix collisions (searching "width" will not hit
// "stroke-width", searching "viewBox" will not hit "data-viewBox").
// ok=false when the attribute is absent or the tag is malformed.
func attrValueSpan(tag, name string) (valStart, valEnd int, ok bool) {
	i := 0
	// Skip '<' and the element name.
	if i < len(tag) && tag[i] == '<' {
		i++
	}
	for i < len(tag) && !isXMLSpace(tag[i]) && tag[i] != '>' {
		i++
	}
	for i < len(tag) {
		for i < len(tag) && isXMLSpace(tag[i]) {
			i++
		}
		if i >= len(tag) || tag[i] == '>' || tag[i] == '/' {
			return 0, 0, false // end of attribute list
		}
		// Attribute name.
		ns := i
		for i < len(tag) && tag[i] != '=' && !isXMLSpace(tag[i]) && tag[i] != '>' {
			i++
		}
		aname := tag[ns:i]
		for i < len(tag) && isXMLSpace(tag[i]) {
			i++
		}
		if i >= len(tag) || tag[i] != '=' {
			continue // valueless attribute — keep scanning
		}
		i++
		for i < len(tag) && isXMLSpace(tag[i]) {
			i++
		}
		if i >= len(tag) {
			return 0, 0, false
		}
		q := tag[i]
		if q != '"' && q != '\'' {
			return 0, 0, false // unquoted value — refuse to guess
		}
		i++
		vs := i
		for i < len(tag) && tag[i] != q {
			i++
		}
		if i >= len(tag) {
			return 0, 0, false // unterminated quote
		}
		if aname == name {
			return vs, i, true
		}
		i++ // past the closing quote
	}
	return 0, 0, false
}

// ExtractAttr returns the value of the named attribute inside one element
// open tag, or "" when absent/malformed.
func ExtractAttr(tag, name string) string {
	vs, ve, ok := attrValueSpan(tag, name)
	if !ok {
		return ""
	}
	return tag[vs:ve]
}

// ReplaceAttr rewrites the named attribute's value in place, leaving every
// other byte of the tag untouched. No-op when the attribute is absent —
// this mirrors the historical behaviour the callers rely on.
func ReplaceAttr(tag, name, val string) string {
	vs, ve, ok := attrValueSpan(tag, name)
	if !ok {
		return tag
	}
	return tag[:vs] + val + tag[ve:]
}

// ParseViewBox parses "minX minY width height". Rejects anything that is
// not exactly four finite numbers — better to refuse than to operate on a
// half-parsed frame.
func ParseViewBox(vb string) (x, y, w, h float64, err error) {
	fields := strings.Fields(vb)
	if len(fields) != 4 {
		return 0, 0, 0, 0, ErrBadViewBox
	}
	var vals [4]float64
	for i, f := range fields {
		v, perr := strconv.ParseFloat(f, 64)
		if perr != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, 0, 0, 0, ErrBadViewBox
		}
		vals[i] = v
	}
	return vals[0], vals[1], vals[2], vals[3], nil
}

// GrowViewBox expands the root viewBox rightward/downward so that
// (needW, needH) fits. Never fails: on any parse error the document is
// returned unchanged (see growViewBoxChecked for the error detail).
func GrowViewBox(svg string, needW, needH float64) string {
	out, err := GrowViewBoxChecked(svg, needW, needH)
	if err != nil {
		return svg
	}
	return out
}

func GrowViewBoxChecked(svg string, needW, needH float64) (string, error) {
	root, err := FindRootSVG(svg)
	if err != nil {
		return svg, err
	}
	tag := root.Tag()
	vb := ExtractAttr(tag, "viewBox")
	if vb == "" {
		return svg, ErrNoViewBox
	}
	x, y, w, h, err := ParseViewBox(vb)
	if err != nil {
		return svg, err
	}
	grew := false
	if needW > x+w {
		w = needW - x
		grew = true
	}
	if needH > y+h {
		h = needH - y
		grew = true
	}
	if !grew {
		return svg, nil
	}
	newVB := fmt.Sprintf("%.2f %.2f %.2f %.2f", x, y, w, h)
	tag = ReplaceAttr(tag, "viewBox", newVB)
	tag = ReplaceAttr(tag, "width", fmt.Sprintf("%.2f", w))
	tag = ReplaceAttr(tag, "height", fmt.Sprintf("%.2f", h))
	return root.Rebuild(tag, root.Body()), nil
}

// stripXMLCtrl drops characters XML 1.0 forbids (control chars except tab, LF,
// CR), which would otherwise make labels/attributes non-well-formed.
func stripXMLCtrl(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' {
			return r
		}
		if r < 0x20 {
			return -1
		}
		return r
	}, s)
}

func EscapeXML(s string) string {
	s = stripXMLCtrl(s)
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}

type MinSvgRect struct {
	MinX, MinY, MaxX, MaxY float64
}

// GrowViewBoxAround expands the SVG's viewBox in all four directions to
// contain the requested rect (in SVG user-space coords). It also
// updates any data-layer="canvas-bg" rect so the backdrop continues to
// fill the full viewBox after expansion. Idempotent — no-op if the
// existing viewBox already contains the rect. Never fails: any parse
// error returns the document unchanged (growViewBoxAroundChecked has the
// error detail).
func GrowViewBoxAround(svg string, need MinSvgRect) string {
	out, err := growViewBoxAroundChecked(svg, need)
	if err != nil {
		return svg
	}
	return out
}

func growViewBoxAroundChecked(svg string, need MinSvgRect) (string, error) {
	root, err := FindRootSVG(svg)
	if err != nil {
		return svg, err
	}
	tag := root.Tag()
	vb := ExtractAttr(tag, "viewBox")
	if vb == "" {
		return svg, ErrNoViewBox
	}
	x, y, w, h, err := ParseViewBox(vb)
	if err != nil {
		return svg, err
	}
	x2, y2 := x+w, y+h
	if need.MinX < x {
		x = need.MinX
	}
	if need.MinY < y {
		y = need.MinY
	}
	if need.MaxX > x2 {
		x2 = need.MaxX
	}
	if need.MaxY > y2 {
		y2 = need.MaxY
	}
	w, h = x2-x, y2-y
	newVB := fmt.Sprintf("%.2f %.2f %.2f %.2f", x, y, w, h)
	tag = ReplaceAttr(tag, "viewBox", newVB)
	tag = ReplaceAttr(tag, "width", fmt.Sprintf("%.2f", w))
	tag = ReplaceAttr(tag, "height", fmt.Sprintf("%.2f", h))
	// Resize the canvas-bg rect to track the new viewBox.
	body, err := ResizeCanvasBgChecked(root.Body(), x, y, w, h)
	if err != nil {
		return svg, err
	}
	return root.Rebuild(tag, body), nil
}

// ResizeCanvasBg finds the data-layer="canvas-bg" rect and rewrites its
// x/y/width/height so it always covers the full viewBox after growth.
// A body without a canvas-bg rect is a normal no-op; a malformed rect
// leaves the body unchanged (resizeCanvasBgChecked reports why).
func ResizeCanvasBg(body string, x, y, w, h float64) string {
	out, err := ResizeCanvasBgChecked(body, x, y, w, h)
	if err != nil {
		return body
	}
	return out
}

func ResizeCanvasBgChecked(body string, x, y, w, h float64) (string, error) {
	marker := `<rect data-layer="canvas-bg"`
	i := strings.Index(body, marker)
	if i < 0 {
		return body, nil // no backdrop rect — nothing to track
	}
	// Locate this rect's own tag close (quote-aware), instead of grabbing
	// the first "/>" anywhere downstream — which could belong to a LATER
	// element if this rect were ever emitted non-self-closing, splicing the
	// document apart mid-tag.
	close := tagCloseIndex(body, i)
	if close < 0 {
		return body, ErrBadCanvasBg
	}
	if body[close-1] != '/' {
		// Not a self-closing rect — refuse rather than orphan a </rect>.
		return body, ErrBadCanvasBg
	}
	tag := body[i : close+1]
	rewritten := fmt.Sprintf(
		`<rect data-layer="canvas-bg" x="%.2f" y="%.2f" width="%.2f" height="%.2f"`,
		x, y, w, h,
	)
	// Preserve the original fill attr by appending whatever was after
	// width=... up to "/>". Simplest robust path: extract fill and append.
	if fill := ExtractAttr(tag, "fill"); fill != "" {
		rewritten += fmt.Sprintf(` fill="%s"`, fill)
	}
	if stroke := ExtractAttr(tag, "stroke"); stroke != "" {
		rewritten += fmt.Sprintf(` stroke="%s"`, stroke)
	}
	rewritten += `/>`
	return resizeCanvasGrid(body[:i]+rewritten+body[close+1:], x, y, w, h), nil
}

// CeilOuterDims integer-snaps the root <svg> frame: the viewBox origin floors,
// its far edge ceils, and width/height + the canvas-bg rect follow. The viewBox
// is just the canvas WINDOW — sub-pixel precision buys nothing visible, but it
// puts coordinates on .xx5 rounding boundaries that flip across CPUs (the Go
// compiler may fuse multiply-add differently on arm64 vs amd64), so the SAME
// scene produced byte-different goldens on two machines. Integers are
// deterministic and visually identical. (Also keeps 1:1 raster captures
// scrollbar-free, the original intent.) Never fails: parse errors return the
// document unchanged (ceilOuterDimsChecked has the error detail).
func CeilOuterDims(svg string) string {
	out, err := CeilOuterDimsChecked(svg)
	if err != nil {
		return svg
	}
	return out
}

func CeilOuterDimsChecked(svg string) (string, error) {
	root, err := FindRootSVG(svg)
	if err != nil {
		return svg, err
	}
	tag := root.Tag()

	vb := ExtractAttr(tag, "viewBox")
	if vb == "" {
		// No viewBox — just ceil the width/height (legacy fallback).
		out := tag
		for _, attr := range []string{"width", "height"} {
			vs, ve, ok := attrValueSpan(out, attr)
			if !ok {
				continue
			}
			var v float64
			if _, err := fmt.Sscanf(out[vs:ve], "%f", &v); err != nil {
				continue
			}
			out = out[:vs] + fmt.Sprintf("%d", int(math.Ceil(v))) + out[ve:]
		}
		return root.Rebuild(out, root.Body()), nil
	}

	x, y, w, h, err := ParseViewBox(vb)
	if err != nil {
		return svg, err
	}
	// Defence in depth: a non-finite or astronomically large viewBox overflows
	// the int() conversions below into width=0 / int64-max garbage. Validate
	// already errors on such geometry; if it still reaches here, leave the frame
	// as-is rather than emit a corrupt one. (parseViewBox already rejects
	// NaN/Inf; the magnitude guard lives here.)
	for _, v := range []float64{x, y, w, h} {
		if math.Abs(v) > 1e15 {
			return svg, ErrBadDims
		}
	}
	nx, ny := math.Floor(x), math.Floor(y)
	nw, nh := math.Ceil(x+w)-nx, math.Ceil(y+h)-ny
	out := ReplaceAttr(tag, "viewBox", fmt.Sprintf("%d %d %d %d", int(nx), int(ny), int(nw), int(nh)))
	out = ReplaceAttr(out, "width", fmt.Sprintf("%d", int(nw)))
	out = ReplaceAttr(out, "height", fmt.Sprintf("%d", int(nh)))
	body, err := ResizeCanvasBgChecked(root.Body(), nx, ny, nw, nh)
	if err != nil {
		return svg, err
	}
	return root.Rebuild(out, body), nil
}

// EnforceAspectRatio expands the SVG canvas so its width/height ratio is
// at least minRatio (width÷height). When the content is already wider
// than minRatio the SVG is returned unchanged. When it is taller, the
// width is expanded symmetrically (equal whitespace left and right) so
// the content stays centred. The canvas-bg rect is grown to fill the
// new viewBox. minRatio ≤ 0 is a no-op, as is any parse failure.
func EnforceAspectRatio(svg string, minRatio float64) string {
	out, err := enforceAspectRatioChecked(svg, minRatio)
	if err != nil {
		return svg
	}
	return out
}

func enforceAspectRatioChecked(svg string, minRatio float64) (string, error) {
	if minRatio <= 0 {
		return svg, nil
	}
	root, err := FindRootSVG(svg)
	if err != nil {
		return svg, err
	}
	vb := ExtractAttr(root.Tag(), "viewBox")
	if vb == "" {
		return svg, ErrNoViewBox
	}
	x, y, w, h, err := ParseViewBox(vb)
	if err != nil {
		return svg, err
	}
	if h <= 0 {
		return svg, ErrBadViewBox
	}
	ratio := w / h
	if ratio >= minRatio {
		return svg, nil // already wide enough
	}
	// Expand width symmetrically around the current content centre.
	newW := h * minRatio
	dx := (newW - w) / 2
	return growViewBoxAroundChecked(svg, MinSvgRect{
		MinX: x - dx, MinY: y,
		MaxX: x + w + dx, MaxY: y + h,
	})
}

// PadViewBox grows the root viewBox (and width/height) uniformly by pad
// on every side. Used for canvas.padding and backglow halo reserve.
// Never fails: parse errors return the document unchanged.
func PadViewBox(svg string, pad float64) string {
	out, err := padViewBoxChecked(svg, pad)
	if err != nil {
		return svg
	}
	return out
}

func padViewBoxChecked(svg string, pad float64) (string, error) {
	root, err := FindRootSVG(svg)
	if err != nil {
		return svg, err
	}
	vb := ExtractAttr(root.Tag(), "viewBox")
	if vb == "" {
		return svg, ErrNoViewBox
	}
	x, y, w, h, err := ParseViewBox(vb)
	if err != nil {
		return svg, err
	}
	return growViewBoxAroundChecked(svg, MinSvgRect{
		MinX: x - pad, MinY: y - pad,
		MaxX: x + w + pad, MaxY: y + h + pad,
	})
}
