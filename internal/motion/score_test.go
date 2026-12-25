package motion

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"testing"
)

const sample = `version: 1
scenes:
  - id: query
    title: Query
    summary: Check before execution.
    duration_ms: 4000
    tracks:
      - id: demo
        effect: cube
        steps:
          - {from: draft, to: check, caption: 校验, duration_ms: 1000, hold_ms: 1000} # keep
          - {from: check, to: run, caption: Execute, duration_ms: 1000}
`

func TestBinding(t *testing.T) {
	s, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(s)
	if _, err := Parse(raw); err != nil {
		t.Fatal(err)
	}
	edited, before, err := EditHold([]byte(sample), "query", HoldEdit{"demo", 0, 1500})
	if err != nil || before != 1000 || string(edited) != strings.Replace(sample, "hold_ms: 1000", "hold_ms: 1500", 1) {
		t.Fatal(err, string(edited))
	}
	changed, _, err := EditHold(raw, "query", HoldEdit{"demo", 0, 1500})
	if err != nil || !bytes.Contains(changed, []byte(`"hold_ms":1500`)) {
		t.Fatal(err)
	}
	r := []Route{{From: "check.port-left", To: "run.port-right", Points: []Point{{0, 0}, {15, 0}}}, {From: "draft.port-front", To: "check.port-back", Points: []Point{{0, 0}, {10, 0}, {10, 40}}}}
	for i := range r {
		r[i].Measure()
	}
	scene := s.Scenes[0]
	timeline, err := Compile(scene, "iso", nil, r)
	if err != nil || timeline.Events[0].Route.At(.5) != (Point{10, 15}) || timeline.Events[1].Start != 2000 || timeline.Events[1].Effect != "diamond" {
		t.Fatal(err, timeline)
	}
	if math.Abs(timeline.Events[0].Route.Length-50) > 1e-6 {
		t.Fatal("length")
	}
	for _, bad := range [][]Route{r[:1], append(r, r[0]), {{From: "check", To: "draft", Length: 1}}, {{From: "draft", To: "check", Length: 0}}} {
		if _, err := Compile(scene, "iso", nil, bad); err == nil {
			t.Fatal("bad binding", bad)
		}
	}
	for _, bad := range [][2]string{{"version: 1", "version: 2"}, {"version: 1", "version: 1\nscript: fn"}, {"duration_ms: 1000", "speed: 3, duration_ms: 1000"}, {"hold_ms: 1000", "hold_ms: -1"}, {"effect: cube", "effect: url()"}, {"version: 1", "version: 1\nversion: 1"}} {
		if _, err := Parse([]byte(strings.Replace(sample, bad[0], bad[1], 1))); err == nil {
			t.Fatal(bad)
		}
	}
}

func TestAddMissingHold(t *testing.T) {
	for _, src := range []string{
		strings.Replace(sample, ", hold_ms: 1000", "", 1),
		strings.Replace(sample, "{from: draft, to: check, caption: 校验, duration_ms: 1000, hold_ms: 1000}", "from: draft\n            to: check\n            caption: 校验\n            duration_ms: 1000", 1),
	} {
		data := []byte(strings.ReplaceAll(src, "\n", "\r\n"))
		got, old, err := EditHold(data, "query", HoldEdit{"demo", 0, 200})
		if err != nil || old != 0 || !bytes.Contains(got, []byte("# keep\r\n")) {
			t.Fatalf("%s %v", got, err)
		}
		parsed, err := Parse(got)
		if err != nil || parsed.Scenes[0].Tracks[0].Steps[0].Hold != 200 {
			t.Fatal(err)
		}
	}
}
