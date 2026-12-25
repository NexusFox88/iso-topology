// Package motion binds an independent, versioned explanation to a drawing.
// It has no document mutation, file access, SVG or browser dependencies.
package motion

import (
	"bytes"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

type Score struct {
	Version int     `json:"version" yaml:"version"`
	Scenes  []Scene `json:"scenes" yaml:"scenes"`
}
type Scene struct {
	ID         string  `json:"id" yaml:"id"`
	Title      string  `json:"title" yaml:"title"`
	Summary    string  `json:"summary" yaml:"summary"`
	Projection string  `json:"projection,omitempty" yaml:"projection,omitempty"`
	Duration   int     `json:"duration_ms" yaml:"duration_ms"`
	Repeat     int     `json:"repeat,omitempty" yaml:"repeat,omitempty"`
	Tracks     []Track `json:"tracks" yaml:"tracks"`
}
type Track struct {
	WaitFor []string `json:"wait_for,omitempty" yaml:"wait_for,omitempty"`
	Timeout int      `json:"timeout_ms,omitempty" yaml:"timeout_ms,omitempty"`
	Batch   int      `json:"batch,omitempty" yaml:"batch,omitempty"`
	Spacing int      `json:"spacing_ms,omitempty" yaml:"spacing_ms,omitempty"`
	Tail    int      `json:"tail_ms,omitempty" yaml:"tail_ms,omitempty"`
	ID      string   `json:"id" yaml:"id"`
	Start   int      `json:"start_ms,omitempty" yaml:"start_ms,omitempty"`
	Effect  string   `json:"effect" yaml:"effect"`
	Color   string   `json:"color,omitempty" yaml:"color,omitempty"`
	Size    int      `json:"size,omitempty" yaml:"size,omitempty"`
	Steps   []Step   `json:"steps" yaml:"steps"`
}
type Step struct {
	Chapter  string `json:"chapter,omitempty" yaml:"chapter,omitempty"`
	Lift     int    `json:"lift,omitempty" yaml:"lift,omitempty"`
	FromPct  *int   `json:"from_pct,omitempty" yaml:"from_pct,omitempty"`
	ToPct    *int   `json:"to_pct,omitempty" yaml:"to_pct,omitempty"`
	State    string `json:"state,omitempty" yaml:"state,omitempty"`
	Result   string `json:"result,omitempty" yaml:"result,omitempty"`
	From     string `json:"from,omitempty" yaml:"from,omitempty"`
	To       string `json:"to,omitempty" yaml:"to,omitempty"`
	Node     string `json:"node,omitempty" yaml:"node,omitempty"`
	Face     string `json:"face,omitempty" yaml:"face,omitempty"`
	Duration int    `json:"duration_ms,omitempty" yaml:"duration_ms,omitempty"`
	Speed    int    `json:"speed,omitempty" yaml:"speed,omitempty"`
	Hold     int    `json:"hold_ms,omitempty" yaml:"hold_ms,omitempty"`
	Caption  string `json:"caption" yaml:"caption"`
	Color    string `json:"color,omitempty" yaml:"color,omitempty"`
}

type Diagnostic struct {
	Field      string `json:"field"`
	Reason     string `json:"reason"`
	Suggestion string `json:"suggestion"`
}

func (d Diagnostic) Error() string           { return d.Field + ": " + d.Reason + ". " + d.Suggestion }
func invalid(path, reason, fix string) error { return Diagnostic{path, reason, fix} }

var identifier = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,47}$`)
var colorHex = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

const MaxSize = 256 << 10

func NodeEffects() []string {
	return []string{"pulse", "progress", "level", "stack", "sweep", "state", "lift", "build", "focus"}
}
func Effects() []string {
	return append([]string{"dot", "ring", "diamond", "cube", "trace", "dashes"}, NodeEffects()...)
}

func Parse(data []byte) (Score, error) {
	var s Score
	if len(data) > MaxSize {
		return s, invalid("$", "score too large", "Keep it under 256 KiB")
	}
	var tree yaml.Node
	if err := yaml.Unmarshal(data, &tree); err != nil {
		return s, invalid("$", err.Error(), "Check the score syntax")
	}
	if err := checkNode(&tree, 0); err != nil {
		return s, err
	}
	d := yaml.NewDecoder(bytes.NewReader(data))
	d.KnownFields(true)
	if err := d.Decode(&s); err != nil {
		return s, invalid("$", err.Error(), "Check the score fields and types")
	}
	if d.Decode(new(any)) != io.EOF {
		return s, invalid("$", "extra document", "Use one score with multiple scenes")
	}
	return s, s.Validate()
}

func short(s string) bool { return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= 240 }
func (s Score) Validate() error {
	if s.Version != 1 {
		return invalid("version", "unsupported motion version", "Use version 1")
	}
	if len(s.Scenes) < 1 || len(s.Scenes) > 16 {
		return invalid("scenes", "invalid count", "Provide 1–16 scenes")
	}
	used := map[string]bool{}
	for i, c := range s.Scenes {
		p := fmt.Sprintf("scenes[%d]", i)
		if !identifier.MatchString(c.ID) || used[c.ID] {
			return invalid(p+".id", "invalid or duplicate scene ID", "Give each scene a unique name")
		}
		used[c.ID] = true
		if !short(c.Title) || !short(c.Summary) {
			return invalid(p, "missing or long description", "Write a title and summary up to 240 characters each")
		}
		if c.Duration < 200 || c.Duration > 120000 {
			return invalid(p+".duration_ms", "duration out of range", "Use 200–120000 ms")
		}
		if c.Repeat < -1 || c.Repeat > 100 {
			return invalid(p+".repeat", "invalid repeat count", "Use 1–100 plays, omit for once or use -1 to loop")
		}
		if c.Projection != "" && c.Projection != "iso" && c.Projection != "top" {
			return invalid(p+".projection", "unknown view", "Use iso or top")
		}
		if len(c.Tracks) < 1 || len(c.Tracks) > 32 {
			return invalid(p+".tracks", "invalid count", "Provide 1–32 tracks")
		}
		ids := map[string]bool{}
		total := 0
		for j, t := range c.Tracks {
			q := fmt.Sprintf("%s.tracks[%d]", p, j)
			if !identifier.MatchString(t.ID) || ids[t.ID] {
				return invalid(q+".id", "invalid or duplicate track ID", "Give each track a unique ID")
			}
			ids[t.ID] = true
			if !slices.Contains(Effects(), t.Effect) {
				return invalid(q+".effect", "unknown effect", "Choose "+strings.Join(Effects(), ", "))
			}
			if t.Start < 0 || t.Start >= c.Duration {
				return invalid(q+".start_ms", "outside scene", "Start within the scene")
			}
			if t.Size != 0 && (t.Size < 4 || t.Size > 48) {
				return invalid(q+".size", "invalid size", "Use 4–48 SVG units")
			}
			if t.Color != "" && !colorHex.MatchString(t.Color) {
				return invalid(q+".color", "invalid paint", "Use #RRGGBB")
			}
			total += len(t.Steps)
			if len(t.Steps) == 0 || total > 128 {
				return invalid(q+".steps", "invalid count", "Use at least one step per track and at most 128 per scene")
			}
			if err := validateSchedule(t, q, c.Duration); err != nil {
				return err
			}
			for k, u := range t.Steps {
				f := fmt.Sprintf("%s.steps[%d]", q, k)
				if u.Color != "" && !colorHex.MatchString(u.Color) {
					return invalid(f+".color", "invalid paint", "Use #RRGGBB")
				}
				if u.Chapter != "" && !short(u.Chapter) {
					return invalid(f+".chapter", "invalid chapter title", "Use 1–240 characters")
				}
				if t.Effect == "lift" && len(s.Scenes) != 1 {
					return invalid(q+".effect", "multiple scenes with lift", "Use one dedicated layer scene")
				}
				if !short(u.Caption) {
					return invalid(f+".caption", "missing or long caption", "Describe this step in 1–240 characters")
				}
				if (u.Duration > 0) == (u.Speed > 0) || u.Speed < 0 || u.Speed > 5000 || u.Duration < 0 || u.Duration > c.Duration || u.Hold < 0 || u.Hold > c.Duration {
					return invalid(f, "invalid timing", "Choose one positive duration_ms or speed up to 5000 units/s and a nonnegative hold_ms")
				}
				if u.Lift < 0 || u.Lift > 800 || t.Effect != "lift" && u.Lift != 0 {
					return invalid(f+".lift", "invalid height", "Use a lift track and 0–800 world units")
				}
				if err := validateResponse(t.Effect, u, f); err != nil {
					return err
				}
				if slices.Contains(NodeEffects(), t.Effect) {
					if u.Node == "" || u.From != "" || u.To != "" || u.Speed != 0 {
						return invalid(f, "invalid node response", "Supply node and duration_ms only")
					}
				} else if u.Node != "" || u.From == "" || u.To == "" {
					return invalid(f, "incomplete connection", "Set both from and to, including ports when necessary")
				}
				switch u.Face {
				case "", "top", "left", "right":
				default:
					return invalid(f+".face", "invalid face", "Choose top, left or right")
				}
			}
		}
	}
	return nil
}
func (s Score) Select(id string) (Scene, error) {
	if id == "" && len(s.Scenes) == 1 {
		return s.Scenes[0], nil
	}
	for _, c := range s.Scenes {
		if id == c.ID {
			return c, nil
		}
	}
	return Scene{}, invalid("scene", "missing or unknown scene "+id, "Select one of the scene IDs")
}

// Reject indirect or implicit values before typed decoding. Editing a shared
// anchor would silently change every alias, including steps in other scenes.
func checkNode(n *yaml.Node, depth int) error {
	if depth > 12 || n.Kind == yaml.AliasNode || n.Anchor != "" || n.Tag == "!!null" || n.Tag == "!!merge" || n.Tag == "!!float" || n.Style&yaml.TaggedStyle != 0 {
		return invalid(fmt.Sprintf("line %d", n.Line), "unsupported YAML value", "Use explicit values and integer timings without anchors, tags or null")
	}
	for _, child := range n.Content {
		if err := checkNode(child, depth+1); err != nil {
			return err
		}
	}
	return nil
}
