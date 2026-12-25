package playback

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

// Exercise the projects a reader actually downloads. Only use inputs from the
// archive, never its precomputed frames or report as our expected answers.
func demoProject(t *testing.T, name string) []byte {
	t.Helper()
	z, err := zip.OpenReader("../../../docs/assets/motion/" + name + ".zip")
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	f, err := z.Open("project.isotopo.json")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	b, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func demoScore(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("../../../samples/motion/" + name + ".motion.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func frameAt(t *testing.T, out *Output, ms int) string {
	t.Helper()
	got, err := out.Drawing.Frame(out.Report.Timeline, ms)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestLiftRestoresSubmittedGeometry(t *testing.T) {
	project, score := demoProject(t, "layers"), demoScore(t, "layers")
	ctx := context.Background()
	if _, err := Prepare(ctx, project, score, Options{Projection: "top"}); err == nil || !strings.Contains(err.Error(), "isometric") {
		t.Fatalf("lift in top projection: %v", err)
	}
	out, err := Prepare(ctx, project, score, Options{})
	if err != nil {
		t.Fatal(err)
	}
	start := frameAt(t, out, 0)
	raised := frameAt(t, out, 3300)
	if start == raised || start != frameAt(t, out, 5300) || raised != frameAt(t, out, 3300) {
		t.Fatal("movement or restoration is not reproducible")
	}
	if !bytes.Equal(out.Files["project.isotopo.json"], demoProject(t, "layers")) {
		t.Fatal("height leaked into submitted project")
	}
}

func TestBuildWaitsForBothEnds(t *testing.T) {
	project, score := demoProject(t, "assembly"), demoScore(t, "assembly")
	ctx := context.Background()
	out, err := Prepare(ctx, project, score, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(frameAt(t, out, 200), `<g opacity="0.0000">`) || !strings.Contains(frameAt(t, out, 7100), `<g opacity="0.2400">`) {
		t.Fatal("expected hidden components then dimmed surroundings")
	}
	early := bytes.Replace(score, []byte("wait_for: [devices]\n        timeout_ms: 3600"), []byte("start_ms: 25"), 1)
	if _, err = Prepare(ctx, project, early, Options{}); err == nil || !strings.Contains(err.Error(), "before the component or wire is ready") {
		t.Fatalf("early traffic: %v", err)
	}
}

func TestCapacityClipsToSides(t *testing.T) {
	for _, name := range []string{"level", "clickhouse"} {
		out, err := Prepare(context.Background(), demoProject(t, name), demoScore(t, name), Options{})
		if err != nil {
			t.Fatal(err)
		}
		active := 0
		for _, e := range out.Report.Timeline.Events {
			if e.Effect != "level" && e.Effect != "stack" {
				continue
			}
			mid := frameAt(t, out, (e.Start+e.End)/2)
			if !strings.Contains(mid, `clip-path="url(#`) || !strings.Contains(mid, "<clipPath") {
				t.Fatal("unbounded capacity indicator", e.Track)
			}
			active++
		}
		if active == 0 {
			t.Fatal(name, "no capacity cues")
		}
	}
}

func TestReplayKeepsWrongEndpointViolation(t *testing.T) {
	base, err := os.ReadFile("../../../docs/assets/solutions/store-current.isotopo.json")
	if err != nil {
		t.Fatal(err)
	}
	policy, err := os.ReadFile("../../../tools/diagram_review/rules/store.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, status, removed string }{
		{"store", "pass", "SW-01 → Till 2"},
		{"store-wrong", "violation", "SW-01 → Till 1"},
	} {
		out, err := Changes(context.Background(), base, demoProject(t, tc.name), policy, "test")
		if err != nil {
			t.Fatal(err)
		}
		var v struct {
			Status string
			Report struct{ Routes struct{ Unchanged int } }
		}
		if err = json.Unmarshal(out.Files["review.json"], &v); err != nil || v.Status != tc.status {
			t.Fatalf("%s: %s %v", tc.name, v.Status, err)
		}
		// Till 1 and Till 2 each move in just one candidate. In both cases
		// the four untouched routes must agree on ARM, x86 and WASM.
		if v.Report.Routes.Unchanged != 4 {
			t.Fatal(tc.name, "expected four unchanged routes, got", v.Report.Routes.Unchanged)
		}
		// The line and its separately painted arrow should disappear together.
		for _, ms := range []int{1300, 2950} {
			fade := frameAt(t, out, ms)
			if strings.Count(fade, `<g opacity="`) < 2 {
				t.Fatal(tc.name, "missing wire or arrow transition at", ms)
			}
		}
		steps := string(out.Files["steps.txt"])
		if !strings.Contains(steps, "Disconnect "+tc.removed) || (tc.status == "violation" && !strings.Contains(steps, "Expected removal: SW-01 → Till 2")) {
			t.Fatal(steps)
		}
	}
}
