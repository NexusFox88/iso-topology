package motion

import (
	"fmt"
	"math"
	"sort"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
)

type Point = [2]float64
type Route struct {
	Index    int
	From, To string
	Points   []Point
	Lengths  []float64
	Length   float64
}

func (r *Route) Measure() {
	r.Length = 0
	r.Lengths = make([]float64, len(r.Points))
	for i := 1; i < len(r.Points); i++ {
		a, b := r.Points[i-1], r.Points[i]
		r.Length += math.Hypot(b[0]-a[0], b[1]-a[1])
		r.Lengths[i] = r.Length
	}
}
func (r Route) At(progress float64) Point {
	if len(r.Points) == 0 {
		return Point{}
	}
	if progress <= 0 {
		return r.Points[0]
	}
	d := progress * r.Length
	i := sort.Search(len(r.Lengths), func(i int) bool { return r.Lengths[i] >= d })
	if i >= len(r.Points) {
		return r.Points[len(r.Points)-1]
	}
	if i == 0 {
		return r.Points[0]
	}
	a, b := r.Points[i-1], r.Points[i]
	t := (d - r.Lengths[i-1]) / (r.Lengths[i] - r.Lengths[i-1])
	return Point{a[0] + t*(b[0]-a[0]), a[1] + t*(b[1]-a[1])}
}

type Event struct {
	Segment   string `json:"segment,omitempty"`
	Chapter   string `json:"chapter,omitempty"`
	Lift      int    `json:"lift,omitempty"`
	FromPct   *int   `json:"from_pct,omitempty"`
	ToPct     *int   `json:"to_pct,omitempty"`
	State     string `json:"state,omitempty"`
	WaitUntil int    `json:"wait_until_ms,omitempty"`
	Batch     int    `json:"batch,omitempty"`
	Spacing   int    `json:"spacing_ms,omitempty"`
	Tail      int    `json:"tail_ms,omitempty"`
	Result    string `json:"result,omitempty"`
	Attempt   int    `json:"attempt,omitempty"`
	Track     string `json:"track"`
	Step      int    `json:"step"`
	Start     int    `json:"start_ms"`
	End       int    `json:"arrival_ms"`
	Until     int    `json:"until_ms"`
	Effect    string `json:"effect"`
	Color     string `json:"color"`
	Size      int    `json:"size"`
	Caption   string `json:"caption"`
	Node      string `json:"node"`
	Face      string `json:"face"`
	From      string `json:"from,omitempty"`
	To        string `json:"to,omitempty"`
	Route     *Route `json:"-"`
}
type Timeline struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Summary    string   `json:"summary"`
	Projection string   `json:"projection"`
	Duration   int      `json:"duration_ms"`
	Repeat     int      `json:"repeat"`
	Events     []Event  `json:"events"`
	Fallbacks  []string `json:"fallbacks,omitempty"`
}

func match(ref, actual string) bool {
	id, port, explicit := model.SplitConnectorRef(ref)
	key, at, _ := model.SplitConnectorRef(actual)
	return key == id && (!explicit || port == at)
}

func bind(path string, s Step, routes []Route) (*Route, error) {
	var selected *Route
	var choices []string
	for i := range routes {
		r := &routes[i]
		if match(s.From, r.From) && match(s.To, r.To) {
			selected = r
			choices = append(choices, r.From+" → "+r.To)
		}
	}
	switch len(choices) {
	case 0:
		return nil, invalid(path, "missing directed connection "+s.From+" → "+s.To, "Choose existing endpoints in their declared direction")
	case 1:
		if selected.Length <= 0 || math.IsNaN(selected.Length) || math.IsInf(selected.Length, 0) {
			return nil, invalid(path, "empty route", "Separate the two ports or choose another edge")
		}
		return selected, nil
	default:
		if len(choices) > 8 {
			choices = choices[:8]
		}
		return nil, invalid(path, "ambiguous connection", "Specify distinct ports or disambiguate in the source: "+strings.Join(choices, ", "))
	}
}

func Compile(c Scene, mode string, nodes map[string]bool, routes []Route) (Timeline, error) {
	out := Timeline{ID: c.ID, Title: c.Title, Summary: c.Summary, Projection: mode, Duration: c.Duration, Repeat: c.Repeat}
	if out.Repeat == 0 {
		out.Repeat = 1
	}
	ordered, err := orderedTracks(c)
	if err != nil {
		return out, err
	}
	final := map[string]int{}
	for _, t := range ordered {
		clock := t.Start
		for _, dep := range t.WaitFor {
			e := out.Events[final[dep]]
			if e.Result == "failed" {
				return out, invalid("tracks."+t.ID+".wait_for", "failed prerequisite "+dep, "Do not schedule work after a failed attempt")
			}
			clock = max(clock, e.Until)
		}
		if clock-t.Start > t.Timeout {
			return out, invalid("tracks."+t.ID+".timeout_ms", "wait limit exceeded", "Increase timeout_ms or shorten the prerequisite")
		}
		for _, dep := range t.WaitFor {
			e := &out.Events[final[dep]]
			if e.Until < clock {
				e.WaitUntil = max(e.WaitUntil, clock)
			}
		}
		attempt := 1
		previous := ""
		for i, u := range t.Steps {
			p := fmt.Sprintf("scenes.%s.tracks.%s.steps[%d]", c.ID, t.ID, i)
			e := Event{Lift: u.Lift, FromPct: u.FromPct, ToPct: u.ToPct, State: u.State, Batch: t.Batch, Spacing: t.Spacing, Tail: t.Tail, Result: u.Result, Track: t.ID, Step: i, Start: clock, Color: t.Color, Caption: u.Caption, Size: t.Size, Effect: t.Effect, Node: u.Node, Face: u.Face}
			if u.Result != "" {
				e.Attempt = attempt
			}
			if e.Face == "" {
				e.Face = "top"
			}
			if u.Color != "" {
				e.Color = u.Color
			}
			if e.Color == "" {
				e.Color = "#006BBD"
			}
			if e.Size == 0 {
				e.Size = 16
			}
			ms := u.Duration
			if u.Node != "" {
				if mode == "top" && (e.Effect == "stack" || e.Effect == "level") {
					e.Effect = "progress"
					out.Fallbacks = append(out.Fallbacks, p+" shows capacity on the top face in plan view")
				}
				if !nodes[u.Node] {
					return out, invalid(p+".node", "unknown node "+u.Node, "Choose an existing stable ID")
				}
			} else {
				r, err := bind(p, u, routes)
				if err != nil {
					return out, err
				}
				if previous != "" && model.ConnectorTarget(r.From) != previous {
					return out, invalid(p+".from", "disconnected sequence", "Continue from "+previous+" or use a separate track")
				}
				e.Route = r
				e.From, e.To = r.From, r.To
				e.Node = model.ConnectorTarget(r.To)
				previous = e.Node
				if u.Result == "retry" || u.Result == "failed" {
					previous = model.ConnectorTarget(r.From)
					attempt++
				} else {
					attempt = 1
				}
				if u.Speed > 0 {
					ms = max(1, int(math.Round(1000*r.Length/float64(u.Speed))))
				}
				if e.Effect == "cube" && (mode == "top" || r.Length < float64(e.Size)*2) {
					e.Effect = "diamond"
					out.Fallbacks = append(out.Fallbacks, p+" uses a flat diamond in top view or on a short edge")
				}
			}
			extra := max(0, t.Batch-1) * t.Spacing
			if ms < 1 || ms > c.Duration-clock-u.Hold-extra {
				return out, invalid(p, "step exceeds scene duration", "Extend duration_ms or shorten the step and hold")
			}
			e.Chapter = u.Chapter
			e.End = clock + ms + extra
			e.Until = e.End + u.Hold
			clock = e.Until
			final[t.ID] = len(out.Events)
			out.Events = append(out.Events, e)
		}
	}
	sort.SliceStable(out.Events, func(i, j int) bool { return out.Events[i].Start < out.Events[j].Start })
	previous := -1
	for _, e := range out.Events {
		if e.Chapter == "" {
			continue
		}
		if previous == e.Start {
			return out, invalid("tracks."+e.Track+".chapter", "chapters start together", "Name one step at a given time")
		}
		previous = e.Start
	}
	if err := validateOverlaps(out.Events); err != nil {
		return out, err
	}
	return out, nil
}
