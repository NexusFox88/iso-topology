package integration_test

import (
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"math"
	"os"
	"strconv"
	"testing"
)

func TestDesignCacheLabelsStayWithSubmittedRoutes(t *testing.T) {
	data, err := os.ReadFile("docs/assets/agent-session-2026-12-11/corrected-project.isotopo.json")
	if err != nil {
		t.Fatal(err)
	}
	project, err := iso.ParseDesignProject(data)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := iso.ParseYAML([]byte(project.Source))
	if err != nil {
		t.Fatal(err)
	}
	before, _ := json.Marshal(doc)
	result, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &project.State})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Scene.Routes) != 24 {
		t.Fatal("lost architecture relationships")
	}
	after, _ := json.Marshal(doc)
	if string(before) != string(after) {
		t.Fatal("mutated authored source")
	}
	positionsBefore, _ := json.Marshal(project.State.Positions)
	positionsAfter, _ := json.Marshal(result.State.Positions)
	if string(positionsBefore) != string(positionsAfter) {
		t.Fatal("routing repair moved nodes")
	}
	for _, r := range result.Scene.Routes {
		if r.Drawing == nil || r.Drawing.Label == nil {
			continue
		}
		l := r.Drawing.Label
		if l.Text != "hit" && l.Text != "check" {
			continue
		}
		distance := math.Inf(1)
		for i := 1; i < len(r.Drawing.Points); i++ {
			a, b := r.Drawing.Points[i-1], r.Drawing.Points[i]
			dx, dy := b[0]-a[0], b[1]-a[1]
			den := dx*dx + dy*dy
			if den == 0 {
				continue
			}
			u := math.Max(0, math.Min(1, ((l.Anchor[0]-a[0])*dx+(l.Anchor[1]-a[1])*dy)/den))
			distance = math.Min(distance, math.Hypot(l.Anchor[0]-a[0]-u*dx, l.Anchor[1]-a[1]-u*dy))
		}
		if distance > 40.02 {
			t.Errorf("%s label detached %.2f from submitted route", l.Text, distance)
		}
	}
	if result.Report.Readability.Crossings != 0 {
		t.Fatal("introduced crossing", result.Report.Readability)
	}
	reopened, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &result.State})
	if err != nil || reopened.Scene.SVG != result.Scene.SVG {
		t.Fatal("reopen changed drawing", err)
	}
}

func TestDesignDenseFeedbackDisplayBudget(t *testing.T) {
	source, err := os.ReadFile("tests/integration/testdata/data-ai-labels.yaml")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := iso.ParseYAML(source)
	if err != nil {
		t.Fatal(err)
	}
	original, _ := json.Marshal(doc)
	result, err := iso.DesignScene(doc, iso.DesignOptions{Purpose: "explanation", Width: 1600})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Scene.Routes) != 21 {
		t.Fatal("lost directed relationships")
	}
	q := result.Report.Readability
	if q.Crossings+q.BodyOcclusions+q.Occlusions+q.Tunnels+q.Overlaps != 0 {
		t.Fatal("dense feedback geometry regressed", q)
	}
	if result.Report.Display.Targets[0].MinimumEmPX < 12 {
		t.Fatal("compact candidate failed display budget", result.Report.Display)
	}
	after, _ := json.Marshal(doc)
	if string(original) != string(after) {
		t.Fatal("candidate persisted resolved geometry")
	}
	again, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &result.State})
	if err != nil || again.Scene.SVG != result.Scene.SVG {
		t.Fatal("compact layout changed on reopen", err)
	}
}

func TestDesignPositionFieldPreservesDisplayedAxes(t *testing.T) {
	source, err := os.ReadFile("tests/integration/testdata/data-ai-labels.yaml")
	if err != nil {
		t.Fatal(err)
	}
	doc, _ := iso.ParseYAML(source)
	first, err := iso.DesignScene(doc, iso.DesignOptions{Width: 1600})
	if err != nil {
		t.Fatal(err)
	}
	old := first.State.Positions["telemetry"]
	fields, err := first.Fields("yaml", source, "node", "telemetry", 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range fields {
		if f.Path == "offset.wx" {
			value, err := strconv.ParseFloat(f.Eff, 64)
			if err != nil || math.Abs(value-old.X) > .001 || f.Value != "" {
				t.Fatal("position hint does not match displayed geometry", f, old)
			}
		}
	}
	out, edited, err := iso.ApplyDesignOpText("yaml", source, iso.EditOp{Kind: "set-field", Target: "node", ID: "telemetry", Fields: map[string]string{"offset.wx": strconv.FormatFloat(old.X+12, 'f', -1, 64)}}, iso.DesignOptions{Previous: &first.State})
	if err != nil {
		t.Fatal(err)
	}
	got := edited.State.Positions["telemetry"]
	if got.X != old.X+12 || got.Y != old.Y || got.Z != old.Z {
		t.Fatal("one-axis edit reset other coordinates", old, got)
	}
	parsed, err := iso.ParseYAML(out)
	if err != nil {
		t.Fatal(err)
	}
	replay, err := iso.DesignScene(parsed, iso.DesignOptions{Previous: &edited.State})
	if err != nil || replay.Scene.SVG != edited.Scene.SVG {
		t.Fatal("position edit changed on reopen", err)
	}
}

func TestDesignNestedFeedbackReadability(t *testing.T) {
	source, err := os.ReadFile("tests/integration/testdata/data-ai-nested.yaml")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := iso.ParseYAML(source)
	if err != nil {
		t.Fatal(err)
	}
	saved, _ := json.Marshal(doc)
	first, err := iso.DesignScene(doc, iso.DesignOptions{Width: 1600, Purpose: "explanation"})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Scene.Routes) != 27 {
		t.Fatal("lost relationship")
	}
	if first.Report.Readability.Crossings > 10 || first.Report.Readability.Tunnels > 0 || first.Report.Display.Targets[0].MinimumEmPX < 11.5 {
		t.Fatal("nested readability regressed", first.Report.Readability, first.Report.Display)
	}
	for _, defect := range first.Report.Defects {
		if defect.Kind == "route-covered" || defect.Kind == "group-caption-route" {
			t.Fatal("content hidden", defect)
		}
	}
	after, _ := json.Marshal(doc)
	if string(saved) != string(after) {
		t.Fatal("mutated source")
	}
	again, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &first.State})
	if err != nil || again.Scene.SVG != first.Scene.SVG {
		t.Fatal("nested project changed on reopen", err)
	}
}

func TestDesignCacheInsertionPreservesStudioAndAcceptedRoutes(t *testing.T) {
	data, err := os.ReadFile("tests/integration/testdata/data-ai-cache-insertion.isotopo.json")
	if err != nil {
		t.Fatal(err)
	}
	project, err := iso.ParseDesignProject(data)
	if err != nil {
		t.Fatal(err)
	}
	doc, _ := iso.ParseYAML([]byte(project.Source))
	first, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &project.State})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Scene.Routes) != 26 || first.Report.Readability.Crossings > 1 || first.Report.Readability.Occlusions+first.Report.Readability.BodyOcclusions+first.Report.Readability.Tunnels+first.Report.Readability.Overlaps != 0 {
		t.Fatal("insertion regressed", first.Report.Readability)
	}
	// The numeric route report does not certify legacy font glyphs. Check the
	// actual emitted label envelopes too: reciprocal prompt/answer pills used
	// to overlap even when route quality passed.
	for i, a := range first.Scene.Routes {
		if a.Drawing == nil || a.Drawing.Label == nil {
			continue
		}
		for _, b := range first.Scene.Routes[i+1:] {
			if b.Drawing == nil || b.Drawing.Label == nil {
				continue
			}
			x, y := a.Drawing.Label.Rect, b.Drawing.Label.Rect
			if x[0] < y[0]+y[2] && y[0] < x[0]+x[2] && x[1] < y[1]+y[3] && y[1] < x[1]+x[3] {
				t.Fatalf("overlapping rendered labels: %q and %q", a.Drawing.Label.Text, b.Drawing.Label.Text)
			}
		}
	}
	if first.Report.Display.Targets[0].MinimumEmPX < 12 {
		t.Fatal("insertion text too small")
	}
	for key, old := range project.State.Positions {
		p := first.State.Positions[key]
		if p.X != old.X || p.Y != old.Y || p.Z != old.Z {
			t.Fatalf("moved existing node %s", key)
		}
	}
	again, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &first.State})
	if err != nil || again.Scene.SVG != first.Scene.SVG {
		t.Fatal("inserted project changed on reopen", err)
	}
}
