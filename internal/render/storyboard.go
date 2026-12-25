package render

import (
	"fmt"
	"html"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/motion"
	"github.com/NexusFox88/iso-topology/internal/svgdoc"
)

// Each snapshot is a complete render from a resolved world, never a group
// translated relative to its old endpoints. Align all origins before sampling.
type WorldFrame struct {
	At  int
	SVG string
}
type storyFrame struct {
	at      int
	tx, ty  float64
	content string
}
type Storyboard struct {
	open, style, paper string
	frames             []storyFrame
}

var embeddedFace = regexp.MustCompile(`(?s)<style data-isotopo-font="[^"]+"[^>]*>.*?</style>`)
var canvasRect = regexp.MustCompile(`^<rect data-layer="canvas-bg"[^>]*/>`)
var localIDs = regexp.MustCompile(` id="([^"]+)"`)

func NewStoryboard(frames []WorldFrame) (*Storyboard, error) {
	if len(frames) == 0 || frames[0].At != 0 {
		return nil, fmt.Errorf("expected an initial snapshot")
	}
	b := new(Storyboard)
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	fonts := map[string]bool{}
	size := 0
	for i, f := range frames {
		if i > 0 && frames[i-1].At >= f.At {
			return nil, fmt.Errorf("unordered snapshots")
		}
		open, body, found := strings.Cut(f.SVG, ">")
		if !found || !strings.HasPrefix(open, "<svg ") || !strings.HasSuffix(body, "</svg>") {
			return nil, fmt.Errorf("expected a rendered frame at %d ms", f.At)
		}
		body = strings.TrimSuffix(body, "</svg>")
		x, y, w, h, err := svgdoc.ParseViewBox(svgdoc.ExtractAttr(open, "viewBox"))
		if err != nil {
			return nil, err
		}
		tx, err := strconv.ParseFloat(svgdoc.ExtractAttr(open, "data-scene-tx"), 64)
		if err != nil {
			return nil, fmt.Errorf("missing world origin at %d ms", f.At)
		}
		ty, err := strconv.ParseFloat(svgdoc.ExtractAttr(open, "data-scene-ty"), 64)
		if err != nil {
			return nil, fmt.Errorf("missing world origin at %d ms", f.At)
		}
		x0, y0 = math.Min(x0, x-tx), math.Min(y0, y-ty)
		x1, y1 = math.Max(x1, x+w-tx), math.Max(y1, y+h-ty)
		body = embeddedFace.ReplaceAllStringFunc(body, func(style string) string {
			if !fonts[style] {
				fonts[style] = true
				b.style += style
			}
			return ""
		})
		if bg := canvasRect.FindString(body); bg != "" {
			if i == 0 {
				b.paper = svgdoc.ExtractAttr(bg, "fill")
			}
			body = body[len(bg):]
		}
		size += len(body)
		if size > 24<<20 {
			return nil, fmt.Errorf("snapshot budget exceeded, reduce scene complexity or duration")
		}
		b.frames = append(b.frames, storyFrame{f.At, tx, ty, body})
	}
	b.open = fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="%.2f" height="%.2f" viewBox="%.4f %.4f %.4f %.4f" data-scene-tx="0" data-scene-ty="0">`, x1-x0, y1-y0, x0, y0, x1-x0, y1-y0)
	if b.paper != "" {
		b.open += fmt.Sprintf(`<rect data-layer="canvas-bg" x="%.4f" y="%.4f" width="%.4f" height="%.4f" fill="%s"/>`, x0, y0, x1-x0, y1-y0, svgdoc.EscAttr(b.paper))
	}
	return b, nil
}

func isolateIDs(content, prefix string) string {
	var pairs []string
	for _, match := range localIDs.FindAllStringSubmatch(content, -1) {
		id := match[1]
		pairs = append(pairs, ` id="`+id+`"`, ` id="`+prefix+id+`"`, "url(#"+id+")", "url(#"+prefix+id+")", `href="#`+id+`"`, `href="#`+prefix+id+`"`)
	}
	if len(pairs) > 0 {
		return strings.NewReplacer(pairs...).Replace(content)
	}
	return content
}

func (b *Storyboard) frame(t motion.Timeline, c motionClock) string {
	var w strings.Builder
	w.WriteString(b.open)
	w.WriteString("<title>" + html.EscapeString(t.Title) + "</title><desc>" + html.EscapeString(t.Summary) + "</desc>")
	w.WriteString(b.style)
	if c.frame >= 0 {
		i := sort.Search(len(b.frames), func(i int) bool { return b.frames[i].at > c.frame }) - 1
		f := b.frames[max(i, 0)]
		fmt.Fprintf(&w, `<g transform="translate(%.4f %.4f)">%s</g>`, -f.tx, -f.ty, f.content)
	} else {
		w.WriteString(`<style>@media (prefers-reduced-motion: reduce){svg:not(.manual-motion) .isotopo-snapshot{display:none!important}svg:not(.manual-motion) .isotopo-first{display:inline!important}}@media print{.isotopo-snapshot{display:none!important}.isotopo-first{display:inline!important}}</style>`)
		for i, f := range b.frames {
			display, class := "none", "isotopo-snapshot"
			key, values := "0", "none"
			if i == 0 {
				display, class = "inline", "isotopo-first"
				values = "inline"
			} else {
				key += ";" + c.ratio(f.at)
				values += ";inline"
			}
			if i+1 < len(b.frames) {
				key += ";" + c.ratio(b.frames[i+1].at)
				values += ";none"
			}
			if i+1 == len(b.frames) {
				values += ";inline"
			} else {
				values += ";none"
			}
			key += ";1"
			fmt.Fprintf(&w, `<g class="%s" display="%s" transform="translate(%.4f %.4f)"><animate attributeName="display" calcMode="discrete" dur="%dms" repeatCount="%s" fill="freeze" keyTimes="%s" values="%s"/>%s</g>`, class, display, -f.tx, -f.ty, t.Duration, c.repeat, key, values, isolateIDs(f.content, fmt.Sprintf("s%d-", i)))
		}
	}
	w.WriteString("</svg>")
	return w.String()
}

// WithFrames attaches a precomputed read-only sequence to a drawing.
func (m *MotionDrawing) WithFrames(frames []WorldFrame) error {
	board, err := NewStoryboard(frames)
	if err == nil {
		m.board = board
	}
	return err
}
