package integration_test

import (
	"encoding/json"
	"fmt"
	iso "github.com/NexusFox88/iso-topology"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDesignContentHoldouts(t *testing.T) {
	for _, name := range []string{"services", "table", "mixed", "cjk", "grouped", "long"} {
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile("tests/integration/testdata/design/content-" + name + ".yaml")
			if err != nil {
				t.Fatal(err)
			}
			doc, err := iso.ParseYAML(src)
			if err != nil {
				t.Fatal(err)
			}
			before, _ := json.Marshal(doc)
			result, err := iso.DesignScene(doc, iso.DesignOptions{})
			if err != nil {
				t.Fatal(err)
			}
			after, _ := json.Marshal(doc)
			if string(before) != string(after) {
				t.Fatal("design mutated architecture")
			}
			if len(result.Scene.Routes) != len(doc.Scene().Connectors) {
				t.Fatal("lost an edge")
			}
			for _, d := range result.Report.Defects {
				if d.Kind == "group-caption-route" {
					t.Errorf("route crosses group caption: %+v", d)
				}
			}
			r := result.Report.Readability
			if r.Occlusions+r.BodyOcclusions+r.Tunnels+r.Overlaps != 0 {
				t.Errorf("critical defect: %+v", r)
			}
			for _, o := range result.Report.ContentFits {
				if o.Fit.Status == "estimated-overflow" {
					t.Errorf("overflow: %+v", o)
				}
				if c := o.Composition; c != nil && (c.Layout != "label" && c.ExtraLines != 0 || c.MissingLines != 0 || c.WordBreaks > 0) {
					t.Errorf("fragmented or missing content: %+v", c)
				}
			}
			dir := filepath.Join("tmp/content-design/holdouts", name)
			os.MkdirAll(dir, 0755)
			os.WriteFile(filepath.Join(dir, "topology.svg"), []byte(result.Scene.SVG), 0644)
			report, _ := json.MarshalIndent(result.Report, "", "  ")
			os.WriteFile(filepath.Join(dir, "report.json"), report, 0644)
			reopened, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &result.State})
			if err != nil || reopened.Scene.SVG != result.Scene.SVG {
				t.Fatal("reopen changed result", err)
			}
			t.Logf("%s candidates=%d display=%+v defects=%+v", result.Candidate, result.Candidates, result.Report.Display, result.Report.Defects)
		})
	}
}

func TestDesignPurposeRoundTripAndAuthoredContent(t *testing.T) {
	src, _ := os.ReadFile("tests/integration/testdata/design/content-services.yaml")
	for _, purpose := range []string{"overview", "explanation", "deployment"} {
		doc, _ := iso.ParseYAML(src)
		result, err := iso.DesignScene(doc, iso.DesignOptions{Purpose: purpose})
		if err != nil {
			t.Fatal(err)
		}
		encoded, _ := json.Marshal(iso.DesignProject{Version: 1, Format: "yaml", Source: string(src), State: result.State})
		p, err := iso.ParseDesignProject(encoded)
		if err != nil {
			t.Fatal(err)
		}
		reopened, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &p.State})
		if err != nil {
			t.Fatal(err)
		}
		if reopened.State.Purpose != purpose || reopened.State.DisplayWidth != result.State.DisplayWidth || reopened.Scene.SVG != result.Scene.SVG {
			t.Fatal("purpose or drawing lost on reopen")
		}
	}
	doc, _ := iso.ParseYAML(src)
	if _, err := iso.DesignScene(doc, iso.DesignOptions{Purpose: "invented"}); err == nil {
		t.Fatal("unknown purpose accepted")
	}
	for _, p := range doc.Scene().Parts {
		p.Content.Layout = "faces"
	}
	result, err := iso.DesignScene(doc, iso.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(result.Scene.SVG, "top-panel") {
		t.Fatal("authored face layout replaced")
	}
	found := false
	for _, d := range result.Report.Defects {
		if d.Kind == "content-fragmentation" || d.Kind == "content-tower" {
			found = true
		}
	}
	if !found {
		t.Fatal("legacy tower fixture was not diagnosed")
	}
}

func TestDesignContentEditSequence(t *testing.T) {
	src, _ := os.ReadFile("tests/integration/testdata/design/content-services.yaml")
	doc, _ := iso.ParseYAML(src)
	first, err := iso.DesignScene(doc, iso.DesignOptions{Purpose: "explanation"})
	if err != nil {
		t.Fatal(err)
	}
	previous := first.State
	for step := 0; step < 4; step++ {
		switch step {
		case 0:
			doc.Scene().Parts = append(doc.Scene().Parts, &iso.CompositePart{ID: "cache", Shape: "cylinder", Label: "Reservation cache"})
			doc.Scene().Connectors = append(doc.Scene().Connectors, &iso.Connector{From: "orders", To: "cache", Routing: "orthogonal"})
		case 1:
			doc.Scene().Parts[0].Content.Header = "Regional order processing service"
		case 2:
			doc.Scene().Parts[0].Content.Rows = append(doc.Scene().Parts[0].Content.Rows, "Handles duplicate request identifiers")
		case 3:
			doc.Scene().Parts = doc.Scene().Parts[:2]
			doc.Scene().Connectors = doc.Scene().Connectors[:1]
		}
		result, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &previous})
		if err != nil {
			t.Fatal(err)
		}
		stable := previous.Positions["fulfillment"]
		got := result.State.Positions["fulfillment"]
		if stable.X != got.X || stable.Y != got.Y || stable.Z != got.Z {
			t.Errorf("step %d moved unrelated service", step)
		}
		r := result.Report.Readability
		if r.Occlusions+r.BodyOcclusions+r.Tunnels+r.Overlaps != 0 {
			t.Errorf("step %d: %+v", step, r)
		}
		for _, o := range result.Report.ContentFits {
			if o.Fit.Status == "estimated-overflow" || o.Composition != nil && o.Composition.MissingLines > 0 {
				t.Errorf("step %d lost content: %+v", step, o)
			}
		}
		if result.State.Purpose != "explanation" || result.State.DisplayWidth != 1280 {
			t.Fatal("edit lost purpose")
		}
		reopened, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &result.State})
		if err != nil || reopened.Scene.SVG != result.Scene.SVG {
			t.Fatal("edit cannot replay", err)
		}
		dir := "tmp/content-design/edits"
		os.MkdirAll(dir, 0755)
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("step-%d.svg", step)), []byte(result.Scene.SVG), 0644)
		previous = result.State
	}
}
