package render

import (
	"encoding/xml"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/motion"
)

// A build acts on the original paint hierarchy. In particular, arrowheads
// painted in a separate overlay must receive the same reveal as their line.
type visibility struct {
	start, end int
	dim        bool
}

func (c motionClock) exposure(v visibility) string {
	if v.end <= v.start {
		return ""
	}
	ramp := min(140, (v.end-v.start)/3)
	if v.dim && ramp == 0 {
		return ""
	}
	if c.frame >= 0 {
		opacity := 1.0
		if v.dim {
			if c.frame >= v.start && c.frame < v.end {
				opacity = 1 - .76*min(c.progress(v.start, v.start+ramp), 1-c.progress(v.end-ramp, v.end))
			}
		} else {
			opacity = c.progress(v.start, v.end)
		}
		if opacity >= 1 {
			return ""
		}
		return `<g opacity="` + number(opacity) + `">`
	}
	values, times := "0", "0"
	if v.dim {
		values = "1"
	}
	if v.start > 0 {
		values += ";" + values
		times += ";" + c.ratio(v.start)
	}
	if v.dim {
		values += ";0.24;0.24"
		times += ";" + c.ratio(v.start+ramp) + ";" + c.ratio(v.end-ramp)
	}
	values += ";1"
	times += ";" + c.ratio(v.end)
	if v.end < c.duration {
		values += ";1"
		times += ";1"
	}
	return fmt.Sprintf(`<g class="isotopo-reveal"><animate attributeName="opacity" dur="%dms" repeatCount="%s" keyTimes="%s" values="%s" fill="freeze"/>`, c.duration, c.repeat, times, values)
}

func (m MotionDrawing) visibility(t motion.Timeline, clock motionClock, inserts map[int][]string) error {
	build := map[string]visibility{}
	var focus []motion.Event
	for _, e := range t.Events {
		switch e.Effect {
		case "build":
			if _, ok := build[e.Node]; ok {
				return fmt.Errorf("build %s only once per scene", e.Node)
			}
			build[e.Node] = visibility{e.Start, e.End, false}
		case "focus":
			if len(focus) > 0 && focus[len(focus)-1].Until > e.Start {
				return fmt.Errorf("focus on one object at a time")
			}
			focus = append(focus, e)
		}
	}
	if len(build)+len(focus) == 0 {
		return nil
	}
	if len(focus) > 16 {
		return fmt.Errorf("limit focus to 16 cuts per scene")
	}
	edgeTime := map[int]visibility{}
	neighbours := map[string]map[string]bool{}
	for _, r := range m.Routes {
		a, b := model.ConnectorTarget(r.From), model.ConnectorTarget(r.To)
		for _, id := range []string{a, b} {
			if neighbours[id] == nil {
				neighbours[id] = map[string]bool{}
			}
		}
		neighbours[a][b], neighbours[b][a] = true, true
		ready := max(build[a].end, build[b].end)
		if ready > 0 {
			if ready+150 > t.Duration {
				return fmt.Errorf("leave 150 ms after placing %s and %s for the wire", a, b)
			}
			edgeTime[r.Index] = visibility{ready, ready + 150, false}
		}
	}
	for _, e := range t.Events {
		if e.Effect == "build" {
			continue
		}
		ready := build[e.Node].end
		if e.Route != nil {
			ready = edgeTime[e.Route.Index].end
		}
		if e.Start < ready {
			return fmt.Errorf("track %s starts before the component or wire is ready at %d ms", e.Track, ready)
		}
	}
	if clock.frame < 0 {
		pos := strings.IndexByte(m.SVG, '>') + 1
		inserts[pos] = append(inserts[pos], `<style>@media (prefers-reduced-motion: reduce){svg:not(.manual-motion) .isotopo-reveal{opacity:1!important}}@media print{.isotopo-reveal{opacity:1!important}}</style>`)
	}
	return m.wrapPaint(clock, inserts, edgeTime, build, neighbours, focus)
}

// WireFrame changes only the approved connectors in the submitted drawing.
// Labels and independently painted arrowheads fade with the same line.
func (m MotionDrawing) WireFrame(edges map[int]bool, alpha int) (string, error) {
	inserts := map[int][]string{}
	times := map[int]visibility{}
	for id := range edges {
		if _, ok := m.strokes[id]; !ok {
			return "", fmt.Errorf("no rendered path for connection %d", id)
		}
		times[id] = visibility{0, 100, false}
	}
	if err := m.wrapPaint(motionClock{frame: alpha}, inserts, times, nil, nil, nil); err != nil {
		return "", err
	}
	return m.insertPaint(inserts), nil
}

func (m MotionDrawing) wrapPaint(clock motionClock, inserts map[int][]string, edgeTime map[int]visibility, build map[string]visibility, neighbours map[string]map[string]bool, focus []motion.Event) error {
	type parent struct{ id, close string }
	stack := []parent{{}}
	d := xml.NewDecoder(strings.NewReader(m.SVG))
	for {
		pos := int(d.InputOffset())
		token, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if _, ok := token.(xml.EndElement); ok {
			el := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			// Close before any new additions after a self-closing element.
			if el.close != "" {
				inserts[int(d.InputOffset())] = slices.Insert(inserts[int(d.InputOffset())], 0, el.close)
			}
			continue
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		id := stack[len(stack)-1].id
		part := ""
		edge := -1
		for _, a := range start.Attr {
			switch a.Name.Local {
			case "data-part-id":
				part = a.Value
				id = part
			case "data-connector", "data-connector-label":
				edge, err = strconv.Atoi(a.Value)
				if err != nil {
					return err
				}
			case "points":
				if i, found := m.arrows[a.Value]; found {
					edge = i
				}
			}
		}
		entry := parent{id: id}
		wrap := func(v visibility) {
			if open := clock.exposure(v); open != "" {
				inserts[pos] = append(inserts[pos], open)
				entry.close += "</g>"
			}
		}
		if edge >= 0 {
			wrap(edgeTime[edge])
		}
		if part != "" {
			wrap(build[part])
			for _, e := range focus {
				if part != e.Node && !neighbours[e.Node][part] {
					wrap(visibility{e.Start, e.Until, true})
				}
			}
		}
		if start.Name.Local == "text" && id != "" && build[id].end > 0 {
			ready := build[id].end
			if ready+250 > clock.duration {
				return fmt.Errorf("leave time for the label after placing %s", id)
			}
			wrap(visibility{ready + 100, ready + 250, false})
		}
		stack = append(stack, entry)
	}
}
