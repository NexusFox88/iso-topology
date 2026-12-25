package motion

import (
	"strings"
	"testing"
)

func TestScoreWaitAndRetry(t *testing.T) {
	r := []Route{{From: "a", To: "join", Length: 100}, {From: "b", To: "join", Length: 80}, {From: "join", To: "end", Length: 90}}
	a := Track{ID: "a", Effect: "cube", Batch: 3, Spacing: 100, Tail: 100, Steps: []Step{{From: "a", To: "join", Caption: "Batch", Duration: 500}}}
	b := Track{ID: "b", Effect: "ring", Steps: []Step{{From: "b", To: "join", Duration: 800, Caption: "Event"}}}
	c := Track{ID: "c", Effect: "dot", WaitFor: []string{"a", "b"}, Timeout: 900, Steps: []Step{{From: "join", To: "end", Duration: 100, Caption: "Complete"}}}
	scene := Scene{ID: "join", Duration: 1500, Tracks: []Track{c, a, b}}
	out, err := Compile(scene, "iso", nil, r)
	if err != nil || out.Events[0].End != 700 || out.Events[0].WaitUntil != 800 || out.Events[2].Start != 800 {
		t.Fatal(out, err)
	}
	scene.Tracks[0].Timeout = 790
	if _, err := Compile(scene, "iso", nil, r); err == nil {
		t.Fatal("missed timeout")
	}
	scene.Tracks[1].WaitFor = []string{"c"}
	if _, err := Compile(scene, "iso", nil, r); err == nil || !strings.Contains(err.Error(), "cyclic") {
		t.Fatal(err)
	}
	step := Step{From: "a", To: "join", Duration: 300, Caption: "Call", Result: "retry", Hold: 200}
	attempts := Track{ID: "retry", Effect: "ring", Steps: []Step{step, step, step}}
	attempts.Steps[1].Hold = 400
	attempts.Steps[2].Result = "failed"
	if err := validateSchedule(attempts, "test", 2000); err != nil {
		t.Fatal(err)
	}
	out, err = Compile(Scene{ID: "retry", Tracks: []Track{attempts}, Duration: 2000}, "iso", nil, r)
	if err != nil || out.Events[2].Attempt != 3 || out.Events[2].Start != 1200 {
		t.Fatal(err, out)
	}
	attempts.Steps[1].Hold = 150
	if validateSchedule(attempts, "test", 2000) == nil {
		t.Fatal("backoff regressed")
	}
}
