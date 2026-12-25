package main

import (
	"encoding/json"
	"os"
	"testing"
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
		{"store", "solutions/store-current"}, {"sql", "field-notes/langchain-sql-agent"}, {"team", "field-notes/langchain-multi-agent"},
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
