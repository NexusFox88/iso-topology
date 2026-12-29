package main

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/cmd/internal/review"
)

func fixture(t *testing.T, name, file string) exercise {
	t.Helper()
	read := func(path string) []byte {
		b, err := os.ReadFile("../../" + path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	ex := exercise{Name: name, Expect: read("tools/diagram_review/rules/" + name + ".json"), Device: "lane2", Switch: "new"}
	if err := json.Unmarshal(read("docs/assets/"+file+".isotopo.json"), &ex.Before); err != nil {
		t.Fatal(err)
	}
	return ex
}

func TestExerciseRoundTrip(t *testing.T) {
	for _, tc := range []struct{ name, file string }{
		{"queue", "articles/queue-edit/before"}, {"store", "solutions/store-current"}, {"sql", "field-notes/langchain-sql-agent"}, {"team", "field-notes/langchain-multi-agent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ex := fixture(t, tc.name, tc.file)
			req := request{Exercise: &ex, Source: ex.Before.Source, Previous: &ex.Before.State}
			render := func(status string) response {
				t.Helper()
				b, err := json.Marshal(req)
				if err != nil {
					t.Fatal(err)
				}
				r := process(string(b))
				if r.Error != "" || r.Comparison == nil {
					t.Fatalf("render: %s", r.Error)
				}
				c := r.Comparison
				if c.Error != "" || c.Original == "" || c.Verdict == nil {
					t.Fatalf("check: %s", c.Error)
				}
				if c.Verdict.Status != status {
					t.Fatalf("%s: %v", c.Verdict.Status, c.Verdict.Violations)
				}
				return r
			}
			first := render("violation")
			if first.SVG != first.Comparison.Original {
				t.Error("initial view drift")
			}
			ex.Apply = true
			if tc.name == "store" {
				ex.Device = "lane1"
				wrong := render("violation")
				if len(wrong.Comparison.Verdict.Report.Connections.Added) != 1 {
					t.Error("unexpected edge count")
				}
				ex.Device = "lane2"
			}
			after := render("pass")
			ex.Apply = false
			req.Source, req.Previous = after.Source, after.State
			restored := render("pass")
			if restored.SVG != after.SVG {
				t.Error("reopen drift")
			}
			ex.Top = true
			flat := render("pass")
			if flat.SVG == restored.SVG || flat.Source != after.Source {
				t.Error("projection changed source or failed to render")
			}
		})
	}
}

func TestExerciseRoundTripQueueGuardrails(t *testing.T) {
	ex := fixture(t, "queue", "articles/queue-edit/before")
	after := fixture(t, "queue", "articles/queue-edit/after").Before
	apply := func(s string) (string, error) {
		d, err := iso.ParseYAML([]byte(s))
		if err != nil {
			t.Fatal(err)
		}
		b, err := ex.edit(d, []byte(s))
		return string(b), err
	}
	const note = "# reviewed by operations\n"
	if got, err := apply(note + ex.Before.Source); err != nil || got != note+after.Source {
		t.Fatalf("changed content outside the dispatch edit: %v", err)
	}
	for _, s := range []string{after.Source, strings.Replace(ex.Before.Source, "wy: 287.5", "wy: 288.5", 1)} {
		if _, err := apply(s); err == nil {
			t.Fatal("unexpected overwrite")
		}
	}
	verify := func(candidate iso.DesignProject) review.Verdict {
		t.Helper()
		b, err := json.Marshal(ex.Before)
		if err != nil {
			t.Fatal(err)
		}
		c, err := json.Marshal(candidate)
		if err != nil {
			t.Fatal(err)
		}
		v, err := review.Verify(context.Background(), b, c, ex.Expect)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	if v := verify(after); v.Status != "pass" || v.Report.Routes.Unchanged != 4 {
		t.Fatalf("reference: %+v", v.Violations)
	}
	for _, tc := range []struct{ kind, rule string }{
		{"shift", "preserve.positions"}, {"lock", "nodes.fields"}, {"endpoint", "connections.add"}, {"detour", "preserve.routes"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			c := fixture(t, "queue", "articles/queue-edit/after").Before
			pos := c.State.Positions["worker"]
			switch tc.kind {
			case "shift":
				pos.X++
			case "lock":
				pos.Locked = !pos.Locked
			case "endpoint":
				c.Source = strings.Replace(c.Source, "to: worker.port-left", "to: db.port-left", 1)
			case "detour":
				c.Source = strings.Replace(c.Source, "to: api.port-left", "to: api.port-left\n      waypoints: [{wx: -300, wy: -170}]", 1)
			}
			c.State.Positions["worker"] = pos
			v := verify(c)
			for _, problem := range v.Violations {
				if problem.Rule == tc.rule {
					return
				}
			}
			t.Fatalf("missing %s: %+v", tc.rule, v.Violations)
		})
	}
}
