package motion

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestScoreRoundTrip(t *testing.T) {
	s, _ := Parse([]byte(sample))
	j, _ := json.Marshal(s)
	for _, src := range [][]byte{j, []byte(sample)} {
		out, err := AddTrack(src, Timeline{ID: "query", Events: []Event{{Until: 3800}}}, Track{Effect: "trace", Steps: []Step{{From: "draft", To: "check", Duration: 900, Caption: "检查 📝"}}})
		if err != nil {
			t.Fatal(err)
		}
		if json.Valid(src) && !json.Valid(out) || !json.Valid(src) && !bytes.Contains(out, []byte("# keep")) {
			t.Fatal(string(out))
		}
		score, err := Parse(out)
		if err != nil || score.Scenes[0].Duration != 5000 || score.Scenes[0].Tracks[0].Start != 3800 {
			t.Fatal(err, string(out))
		}
	}
	for _, bad := range []string{"hold_ms: null", "hold_ms: 1.8", "hold_ms: &shared 10", "hold_ms: !!int 10"} {
		if _, err := Parse([]byte(strings.Replace(sample, "hold_ms: 1000", bad, 1))); err == nil {
			t.Fatal(bad)
		}
	}
}

func TestScoreScenes(t *testing.T) {
	s, _ := Parse([]byte(sample))
	j, _ := json.Marshal(s)
	for _, src := range [][]byte{[]byte(sample), j} {
		out, key, err := EditScene(src, "query", SceneEdit{"copy", "Timeout"})
		if err != nil || key == "query" || json.Valid(src) != json.Valid(out) {
			t.Fatal(key, err)
		}
		out, _, err = EditScene(out, key, SceneEdit{"earlier", ""})
		if err != nil {
			t.Fatal(err)
		}
		out, _, err = EditScene(out, key, SceneEdit{"rename", "Retry"})
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := Parse(out)
		if err != nil || parsed.Scenes[0].Title != "Retry" || parsed.Scenes[1].Title != "Query" {
			t.Fatal(err)
		}
		if !json.Valid(src) && bytes.Count(out, []byte("# keep")) != 2 {
			t.Fatal(string(out))
		}
	}
}
