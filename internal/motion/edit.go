package motion

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

type HoldEdit struct {
	Track string `json:"track"`
	Step  int    `json:"step"`
	Hold  int    `json:"hold_ms"`
}

func field(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

func named(n *yaml.Node, id string) *yaml.Node {
	if n != nil {
		for _, entry := range n.Content {
			if key := field(entry, "id"); key != nil && key.Value == id {
				return entry
			}
		}
	}
	return nil
}

// Change just a decimal duration token, without rewriting the document or its
// comments. Refuse aliases or nondecimal scalar spellings rather than guessing.
func EditHold(src []byte, sceneID string, edit HoldEdit) ([]byte, int, error) {
	score, err := Parse(src)
	if err != nil {
		return nil, 0, err
	}
	scene, err := score.Select(sceneID)
	if err != nil {
		return nil, 0, err
	}
	var doc yaml.Node
	if err = yaml.Unmarshal(src, &doc); err != nil {
		return nil, 0, err
	}
	node := named(field(doc.Content[0], "scenes"), scene.ID)
	track := named(field(node, "tracks"), edit.Track)
	steps := field(track, "steps")
	if steps == nil || edit.Step < 0 || edit.Step >= len(steps.Content) {
		return nil, 0, fmt.Errorf("select an existing track and step")
	}
	step := steps.Content[edit.Step]
	token := field(step, "hold_ms")
	if token == nil {
		if step.Kind != yaml.MappingNode || step.Anchor != "" || edit.Hold < 0 {
			return nil, 0, fmt.Errorf("choose an explicit step with a nonnegative hold")
		}
		offset, err := sourceOffset(src, step)
		if err != nil {
			return nil, 0, err
		}
		field := "hold_ms: " + strconv.Itoa(edit.Hold)
		if step.Style&yaml.FlowStyle != 0 {
			if offset >= len(src) || src[offset] != '{' {
				return nil, 0, fmt.Errorf("cannot locate step mapping")
			}
			offset++
			field = `"hold_ms": ` + strconv.Itoa(edit.Hold) + ", "
		} else {
			eol := "\n"
			if bytes.Contains(src, []byte("\r\n")) {
				eol = "\r\n"
			}
			field += eol + strings.Repeat(" ", step.Column-1)
		}
		out := append([]byte{}, src[:offset]...)
		out = append(out, field...)
		out = append(out, src[offset:]...)
		if _, err := Parse(out); err != nil {
			return nil, 0, err
		}
		return out, 0, nil
	}
	if token.Kind != yaml.ScalarNode || token.Style != 0 || token.Anchor != "" {
		return nil, 0, fmt.Errorf("set an explicit decimal hold_ms on this step before editing it")
	}
	old, err := strconv.Atoi(token.Value)
	if err != nil || old < 0 || strconv.Itoa(old) != token.Value || edit.Hold < 0 {
		return nil, 0, fmt.Errorf("expected nonnegative decimal hold_ms")
	}
	offset, err := sourceOffset(src, token)
	if err != nil {
		return nil, 0, err
	}
	if !strings.HasPrefix(string(src[offset:]), token.Value) {
		return nil, 0, fmt.Errorf("could not locate the hold duration")
	}
	out := append([]byte{}, src[:offset]...)
	out = strconv.AppendInt(out, int64(edit.Hold), 10)
	out = append(out, src[offset+len(token.Value):]...)
	if _, err := Parse(out); err != nil {
		return nil, 0, err
	}
	return out, old, nil
}

func sourceOffset(src []byte, token *yaml.Node) (int, error) {
	line := 0
	for i := 1; i < token.Line; i++ {
		n := bytes.IndexByte(src[line:], '\n')
		if n < 0 {
			return 0, fmt.Errorf("invalid line")
		}
		line += n + 1
	}
	offset := line
	for col := 1; col < token.Column && offset < len(src); col++ {
		_, n := utf8.DecodeRune(src[offset:])
		offset += n
	}
	return offset, nil
}

// AddTrack appends a beat to the selected timeline without reserializing the
// file. Prepend to the YAML sequence so even trailing comments survive. The
// explicit start time determines the playback order.
func AddTrack(src []byte, timeline Timeline, track Track) ([]byte, error) {
	score, err := Parse(src)
	if err != nil {
		return nil, err
	}
	if len(track.Steps) != 1 || track.Steps[0].Duration < 1 {
		return nil, fmt.Errorf("choose one timed step")
	}
	scene, err := score.Select(timeline.ID)
	if err != nil {
		return nil, err
	}
	for _, e := range timeline.Events {
		track.Start = max(track.Start, e.Until)
	}
	for i := 1; ; i++ {
		track.ID = "step-" + strconv.Itoa(i)
		found := false
		for _, t := range scene.Tracks {
			if t.ID == track.ID {
				found = true
				break
			}
		}
		if !found {
			break
		}
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return nil, err
	}
	node := named(field(doc.Content[0], "scenes"), scene.ID)
	tracks, duration := field(node, "tracks"), field(node, "duration_ms")
	if tracks == nil || duration == nil || duration.Value != strconv.Itoa(scene.Duration) {
		return nil, fmt.Errorf("use a decimal scene duration")
	}
	at, err := sourceOffset(src, tracks)
	if err != nil {
		return nil, err
	}
	d, err := sourceOffset(src, duration)
	if err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(track)
	if err != nil {
		return nil, err
	}
	var insert string
	if tracks.Style&yaml.FlowStyle != 0 {
		at++
		insert = string(encoded) + ", "
	} else {
		eol := "\n"
		if bytes.Contains(src, []byte("\r\n")) {
			eol = "\r\n"
		}
		insert = "- " + string(encoded) + eol + strings.Repeat(" ", tracks.Column-1)
	}
	dur := max(scene.Duration, track.Start+track.Steps[0].Duration+track.Steps[0].Hold+300)
	for i := range score.Scenes {
		if score.Scenes[i].ID == scene.ID {
			score.Scenes[i].Duration = dur
			score.Scenes[i].Tracks = append([]Track{track}, scene.Tracks...)
		}
	}
	if err := score.Validate(); err != nil {
		return nil, err
	}
	raw := string(src[:at]) + insert + string(src[at:])
	if at < d {
		d += len(insert)
	}
	out := []byte(raw[:d] + strconv.Itoa(dur) + raw[d+len(duration.Value):])
	actual, err := Parse(out)
	if err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(score, actual) {
		return nil, fmt.Errorf("could not preserve the rest of the score")
	}
	return out, nil
}
