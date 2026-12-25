package render

import (
	"fmt"
	"hash/fnv"
	"html"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/motion"
	"github.com/NexusFox88/iso-topology/internal/svgdoc"
)

// A negative frame requests a standalone animation. A non-negative frame
// samples the same timeline and emits only static drawing instructions.
type motionClock struct {
	duration int
	repeat   string
	frame    int
}

func number(v float64) string { return strconv.FormatFloat(v, 'f', 4, 64) }

func (c motionClock) tween(attribute string, start, end int, a, b float64) string {
	if c.frame >= 0 {
		return ""
	}
	values, times := []string{number(a)}, []string{"0"}
	if start > 0 {
		values = append(values, number(a))
		times = append(times, c.ratio(start))
	}
	values = append(values, number(b))
	times = append(times, c.ratio(end))
	if end < c.duration {
		times = append(times, "1")
		values = append(values, number(b))
	}
	return fmt.Sprintf(`<animate attributeName="%s" dur="%dms" repeatCount="%s" values="%s" keyTimes="%s" fill="freeze"/>`, attribute, c.duration, c.repeat, strings.Join(values, ";"), strings.Join(times, ";"))
}
func (c motionClock) ratio(t int) string {
	return strconv.FormatFloat(float64(t)/float64(c.duration), 'f', 8, 64)
}
func (c motionClock) group(start, end int, content string) string {
	if end <= start {
		return ""
	}
	ramp := min(float64(end-start)*.18, 85)
	if c.frame >= 0 {
		if c.frame < start || c.frame >= end {
			return ""
		}
		opacity := min(1.0, float64(c.frame-start)/ramp, float64(end-c.frame)/ramp)
		return `<g pointer-events="none" opacity="` + number(opacity) + `">` + content + "</g>"
	}
	times, values := "0", "0"
	if start > 0 {
		times += ";" + c.ratio(start)
		values += ";0"
	}
	times += ";" + c.ratioFloat(float64(start)+ramp) + ";" + c.ratioFloat(float64(end)-ramp) + ";" + c.ratio(end)
	values += ";1;1;0"
	if end < c.duration {
		times += ";1"
		values += ";0"
	}
	return fmt.Sprintf(`<g class="isotopo-motion" pointer-events="none" opacity="0"><animate attributeName="opacity" dur="%dms" repeatCount="%s" values="%s" keyTimes="%s" fill="freeze"/>%s</g>`, c.duration, c.repeat, values, times, content)
}
func (c motionClock) ratioFloat(t float64) string {
	return strconv.FormatFloat(t/float64(c.duration), 'f', 8, 64)
}
func (c motionClock) progress(start, end int) float64 {
	if c.frame < 0 {
		return 0
	}
	return math.Min(1, math.Max(0, float64(c.frame-start)/float64(end-start)))
}

func packet(effect, color string, size int) string {
	var shape string
	switch effect {
	case "cube":
		// The vertical axis stays fixed through each turn.
		shape = `<path fill="#162033" opacity=".17" d="M-9 4 L0 -1 9 4 0 9Z"/><path fill="currentColor" d="M-8 -4.6 L0 -9.2 8 -4.6 8 4.6 0 9.2 -8 4.6Z"/><path fill="#fff" opacity=".42" d="M-8 -4.6 L0 -9.2 8 -4.6 0 0Z"/><path fill="#091c44" opacity=".34" d="M0 0 L8 -4.6 8 4.6 0 9.2Z"/><path d="M-8 -4.6 L0 -9.2 8 -4.6 8 4.6 0 9.2 -8 4.6Z" fill="none" stroke="#fff" stroke-width=".85"/>`
	case "diamond":
		shape = `<path d="M0 -9L9 0 0 9 -9 0Z" fill="currentColor" stroke="#fff" stroke-width="1.6"/>`
	case "ring":
		shape = `<circle r="7" fill="none" stroke="#fff" stroke-width="6"/><circle r="7" fill="none" stroke="currentColor" stroke-width="3.5"/>`
	default:
		shape = `<circle r="7" fill="currentColor" stroke="#fff" stroke-width="2"/>`
	}
	return fmt.Sprintf(`<g color="%s" transform="scale(%s)">%s</g>`, color, number(float64(size)/16), shape)
}

// Each packet follows the very same path. Short, delayed samples form a
// trailing line around bends without interpolating across a corner.
func (c motionClock) packets(e motion.Event, d string) string {
	var s strings.Builder
	distance := 1.0
	if e.Result == "retry" || e.Result == "failed" {
		distance = .76
	}
	count := max(1, e.Batch)
	ms := e.End - e.Start - (count-1)*e.Spacing
	draw := func(begin, end int, body string) string {
		if c.frame >= 0 {
			if c.frame < begin || c.frame >= end {
				return ""
			}
			p := e.Route.At(c.progress(begin, end) * distance)
			return fmt.Sprintf(`<g transform="translate(%.3f %.3f)">%s</g>`, p[0], p[1], body)
		}
		limit := "1"
		if distance != 1 {
			limit = number(distance)
		}
		times, keys := "0", "0"
		if begin > 0 {
			times += ";" + c.ratio(begin)
			keys += ";0"
		}
		times += ";" + c.ratio(end)
		keys += ";" + limit
		if end < c.duration {
			times += ";1"
			keys += ";" + limit
		}
		return fmt.Sprintf(`<g><animateMotion path="%s" dur="%dms" calcMode="linear" keyPoints="%s" keyTimes="%s" repeatCount="%s" fill="freeze"/>%s</g>`, d, c.duration, keys, times, c.repeat, body)
	}
	for i := 0; i < count; i++ {
		start := e.Start + i*e.Spacing
		end := start + ms
		if e.Tail > 0 {
			for j := 5; j > 0; j-- {
				delay := j * min(ms/2, e.Tail) / 5
				if delay == 0 {
					continue
				}
				trail := fmt.Sprintf(`<circle r="%.2f" fill="%s" opacity="%.2f"/>`, float64(e.Size)*float64(7-j)/20, e.Color, float64(6-j)*.10)
				// Clip the delayed sample at the lead packet's arrival. It must
				// never extend beyond the final key time or outlive a failed attempt.
				if end+delay <= c.duration {
					s.WriteString(c.group(start+delay, end, draw(start+delay, end+delay, trail)))
				}
			}
		}
		body := draw(start, end, packet(e.Effect, e.Color, e.Size))
		if count > 1 {
			body = c.group(start, end, body)
		}
		s.WriteString(body)
	}
	return s.String()
}

func (c motionClock) stroke(e motion.Event, path motionElement) string {
	d := svgdoc.EscAttr(path.shape)
	width := number(float64(e.Size) * .40)
	var s strings.Builder
	if path.clip != "" {
		fmt.Fprintf(&s, `<g clip-path="%s">`, svgdoc.EscAttr(path.clip))
	}
	base := fmt.Sprintf(`<path d="%s" fill="none" stroke="%s" stroke-width="%s" stroke-linejoin="round" stroke-linecap="round"`, d, e.Color, width)
	s.WriteString(base + ` opacity=".22"/>`)
	begin, end := e.Start, e.End
	t := c.progress(begin, end)
	if e.Effect == "dashes" {
		dist := -float64(end-begin) * .13
		fmt.Fprintf(&s, `%s stroke-dasharray="18 12" stroke-dashoffset="%s">%s</path>`, base, number(t*dist), c.tween("stroke-dashoffset", begin, end, 0, dist))
	} else {
		if e.Effect == "trace" {
			fmt.Fprintf(&s, `%s pathLength="100" stroke-dasharray="100 100" stroke-dashoffset="%s">%s</path>`, base, number(100*(1-t)), c.tween("stroke-dashoffset", begin, end, 100, 0))
		}
		s.WriteString(c.packets(e, d))
	}
	if path.clip != "" {
		s.WriteString("</g>")
	}
	current := c.group(begin, end, s.String())
	if e.Effect != "trace" {
		return current
	}
	// Keep a thin route over the completed portion until the final beat.
	// The underlying arrows and labels retain their original paint order.
	trail := base + ` opacity=".38"/>`
	if path.clip != "" {
		trail = `<g clip-path="` + svgdoc.EscAttr(path.clip) + `">` + trail + "</g>"
	}
	return current + c.group(end, c.duration, trail)
}

func (m MotionDrawing) Frame(t motion.Timeline, frame int) (string, error) {
	if frame > t.Duration || frame < -1 {
		return "", fmt.Errorf("frame is outside the scene")
	}
	repeat := strconv.Itoa(t.Repeat)
	if t.Repeat < 0 {
		repeat = "indefinite"
	}
	c := motionClock{t.Duration, repeat, frame}
	if m.board != nil {
		return m.board.frame(t, c), nil
	}
	inserts := map[int][]string{}
	root := strings.IndexByte(m.SVG, '>') + 1
	if root == 0 {
		return "", fmt.Errorf("missing root SVG")
	}
	metadata := "<title>" + html.EscapeString(t.Title) + "</title><desc>" + html.EscapeString(t.Summary) + "</desc>"
	if frame < 0 {
		seen := map[string]bool{}
		var steps strings.Builder
		for _, e := range t.Events {
			key := strconv.Itoa(e.Start) + ":" + e.Caption
			if !seen[key] {
				fmt.Fprintf(&steps, " %d ms · %s", e.Start, html.EscapeString(e.Caption))
				seen[key] = true
			}
		}
		metadata = strings.TrimSuffix(metadata, "</desc>") + steps.String() + "</desc>"
		metadata += `<style>@media (prefers-reduced-motion: reduce),print{.isotopo-motion{display:none!important}}</style>`
	}
	inserts[root] = []string{metadata}
	hash := fnv.New64a()
	hash.Write([]byte(t.ID))
	hash.Write([]byte(m.SVG))
	for i, e := range t.Events {
		if e.Effect == "build" {
			continue
		}
		id := fmt.Sprintf("motion-%x-%d", hash.Sum64(), i)
		begin, end := e.Start, max(e.Until, e.WaitUntil)
		if e.Route != nil {
			p := m.strokes[e.Route.Index]
			if p.end == 0 {
				return "", fmt.Errorf("track %s: missing stroke", e.Track)
			}
			inserts[p.end] = append(inserts[p.end], c.stroke(e, p))
			begin = e.End
			end = min(c.duration, max(end, begin+300))
			if e.Result == "retry" || e.Result == "failed" {
				spot := e.Route.At(.76)
				marker := fmt.Sprintf(`<g transform="translate(%.3f %.3f)"><circle r="11" fill="#942B22" stroke="white" stroke-width="2"/><path d="M-4 -4 L4 4 M-4 4 L4 -4" fill="none" stroke="white" stroke-width="3"/></g>`, spot[0], spot[1])
				if p.clip != "" {
					marker = `<g clip-path="` + svgdoc.EscAttr(p.clip) + `">` + marker + "</g>"
				}
				inserts[p.end] = append(inserts[p.end], c.group(begin, end, marker))
				continue
			}
			for _, point := range []struct {
				at int
				p  motion.Point
			}{{e.Start, e.Route.At(0)}, {e.End, e.Route.At(1)}} {
				marker := fmt.Sprintf(`<circle cx="%.2f" cy="%.2f" r="%.2f" fill="none" stroke="%s" stroke-width="3"/>`, point.p[0], point.p[1], float64(e.Size)*.7, e.Color)
				inserts[p.end] = append(inserts[p.end], c.group(point.at, min(t.Duration, point.at+210), marker))
			}
		}
		if e.Effect == "level" || e.Effect == "stack" {
			for _, name := range []string{"left", "right"} {
				side := m.faces[e.Node][name]
				h := sideHeight(side.shape)
				if h <= 0 {
					return "", fmt.Errorf("track %s: node %s needs vertical sides for %s, use progress", e.Track, e.Node, e.Effect)
				}
				inserts[side.end] = append(inserts[side.end], c.capacity(e, side, id+name, h))
			}
			continue
		}
		face := m.faces[e.Node][e.Face]
		if face.end == 0 {
			face = m.faces[e.Node]["top"]
		}
		if face.end == 0 {
			if e.Route == nil {
				return "", fmt.Errorf("track %s: node %s has no paintable outline", e.Track, e.Node)
			}
			continue
		}
		markup := c.surface(e, face, id)
		inserts[face.end] = append(inserts[face.end], c.group(begin, end, markup))
	}
	if err := m.visibility(t, c, inserts); err != nil {
		return "", err
	}
	return m.insertPaint(inserts), nil
}

func (m MotionDrawing) insertPaint(inserts map[int][]string) string {
	var positions []int
	for pos := range inserts {
		positions = append(positions, pos)
	}
	sort.Ints(positions)
	var out strings.Builder
	cursor := 0
	for _, pos := range positions {
		out.WriteString(m.SVG[cursor:pos])
		for _, fragment := range inserts[pos] {
			out.WriteString(fragment)
		}
		cursor = pos
	}
	out.WriteString(m.SVG[cursor:])
	return out.String()
}
