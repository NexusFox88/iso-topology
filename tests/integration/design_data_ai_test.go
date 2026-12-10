package integration_test

import (
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"os"
	"strings"
	"testing"
)

func TestDesignDataAIFeedback(t *testing.T) {
	source, err := os.ReadFile("docs/assets/data-ai-feedback.yaml")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := iso.ParseYAML(source)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := json.Marshal(doc)
	first, err := iso.DesignScene(doc, iso.DesignOptions{Purpose: "deployment", Width: 1600})
	if err != nil {
		t.Fatal(err)
	}
	check := func(label string, r iso.DesignResult, edges int) {
		t.Helper()
		q := r.Report.Readability
		t.Logf("%s: %s, %+v, display %+v", label, r.Candidate, q, r.Report.Display.Targets)
		if q.Occlusions+q.BodyOcclusions+q.Overlaps+q.Tunnels+q.Crossings != 0 {
			t.Errorf("%s: visual regression: %+v", label, q)
		}
		if len(r.Scene.Routes) != edges {
			t.Errorf("%s: lost relationships", label)
		}
		if r.Report.Display.Targets[0].MinimumEmPX < 12 {
			t.Errorf("%s: labels too small", label)
		}
		for _, d := range r.Report.Defects {
			if d.Kind == "group-caption-route" || d.Kind == "route-covered" {
				t.Errorf("%s: caption hit: %+v", label, d)
			}
		}
	}
	check("first", first, 20)
	after, _ := json.Marshal(doc)
	if string(before) != string(after) {
		t.Fatal("design mutated source")
	}
	reopened, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &first.State})
	if err != nil {
		t.Fatal(err)
	}
	if reopened.Scene.SVG != first.Scene.SVG {
		t.Error("reopen changed submitted SVG")
	}
	previous := first.State
	revisions := []struct {
		name, source string
		edges        int
	}{
		{"rename", strings.Replace(string(source), "label: API}", "label: Gateway}", 1), 20},
		{"insert", strings.Replace(strings.Replace(string(source), "label: API}", "label: Gateway}", 1), "          - {id: registry", "          - {id: audit, shape: rectangle, label: Audit}\n          - {id: registry", 1) + "      - {from: traces, to: audit, routing: orthogonal, arrow: triangle}\n", 21},
		{"remove", string(source), 20},
	}
	for _, rev := range revisions {
		d, e := iso.ParseYAML([]byte(rev.source))
		if e != nil {
			t.Fatal(e)
		}
		r, e := iso.DesignScene(d, iso.DesignOptions{Previous: &previous})
		if e != nil {
			t.Fatal(e)
		}
		check(rev.name, r, rev.edges)
		if rev.name == "rename" {
			a, _ := json.Marshal(previous.Positions)
			b, _ := json.Marshal(r.State.Positions)
			if string(a) != string(b) {
				t.Error("rename moved existing nodes")
			}
		}
		again, e := iso.DesignScene(d, iso.DesignOptions{Previous: &r.State})
		if e != nil || again.Scene.SVG != r.Scene.SVG {
			t.Errorf("%s replay changed: %v", rev.name, e)
		}
		dir := "tmp/data-ai-quality/acceptance/" + rev.name
		os.MkdirAll(dir, 0755)
		os.WriteFile(dir+"/topology.svg", []byte(r.Scene.SVG), 0644)
		project, _ := json.MarshalIndent(iso.DesignProject{Version: 1, Format: "yaml", Source: rev.source, State: r.State}, "", "  ")
		os.WriteFile(dir+"/project.isotopo.json", project, 0644)
		previous = r.State
	}
	for _, theme := range []string{"theme: {text: {size: 28}}\n", "theme: {text: {size: 28, orient: screen}}\n"} {
		d, e := iso.ParseYAML([]byte(theme + string(source)))
		if e != nil {
			t.Fatal(e)
		}
		r, e := iso.DesignScene(d, iso.DesignOptions{Purpose: "deployment", Width: 1600})
		if e != nil {
			t.Fatal(e)
		}
		if !strings.Contains(r.Scene.SVG, "#24362B") || !strings.Contains(r.Scene.SVG, "#E9EAE3") {
			t.Error("partial typography discarded default ink or palette")
		}
		dir := "tmp/data-ai-quality/acceptance/theme"
		if strings.Contains(theme, "screen") {
			dir += "-screen"
		}
		os.MkdirAll(dir, 0755)
		os.WriteFile(dir+"/topology.svg", []byte(r.Scene.SVG), 0644)
		check(theme, r, 20)
	}
}
