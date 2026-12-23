package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	isotopo "github.com/NexusFox88/iso-topology"
)

func TestRenderReportUsesCommittedProjection(t *testing.T) {
	oldReport, oldProjection, oldRepair := flagReport, flagProjection, flagRepair
	t.Cleanup(func() { flagReport, flagProjection, flagRepair = oldReport, oldProjection, oldRepair })
	flagReport, flagRepair = true, false
	dir := t.TempDir()
	in := filepath.Join(dir, "scene.yaml")
	data := []byte("nodes:\n  scene:\n    shape: composite\n    parts:\n      - id: node\n        shape: rectangle\n        label: AV office\n        style: {text: {orient: screen, family: Source Sans Pro, size: 18}}\n")
	if err := os.WriteFile(in, data, 0644); err != nil {
		t.Fatal(err)
	}
	for _, projection := range []string{"iso", "top"} {
		t.Run(projection, func(t *testing.T) {
			flagProjection = projection
			out := filepath.Join(dir, projection)
			code, err := renderFile(in, out)
			if err != nil || code != 0 {
				t.Fatalf("%d %v", code, err)
			}
			b, err := os.ReadFile(filepath.Join(out, "report.json"))
			if err != nil {
				t.Fatal(err)
			}
			var report isotopo.RenderReport
			if err = json.Unmarshal(b, &report); err != nil {
				t.Fatal(err)
			}
			svg, _ := os.ReadFile(filepath.Join(out, "topology.svg"))
			if projection == "top" {
				if len(report.ScreenLabels) != 0 || strings.Contains(string(svg), `data-screen-label=`) {
					t.Fatal("top report contains iso labels")
				}
				if len(report.PlanLabels) != 1 || report.PlanLabels[0].FontSize != 18 || !strings.Contains(string(svg), `data-plan-label=`) {
					t.Fatal("top report lost submitted node typography")
				}
			} else {
				if len(report.ScreenLabels) != 1 || !strings.Contains(string(svg), `data-screen-label=`) {
					t.Fatal("iso labels missing from report")
				}
			}
		})
	}
}

func TestCloudProjectExportRetainsManualLayout(t *testing.T) {
	const source = "# keep this comment\ncanvas: {iconMode: face}\nnodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: api, shape: rectangle, label: API}\n      - {id: db, shape: cylinder, label: Database}\n    connectors: [{from: api, to: db, routing: orthogonal}]\n"
	doc, err := isotopo.ParseYAML([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	first, err := isotopo.DesignScene(doc, isotopo.DesignOptions{Width: 1440})
	if err != nil {
		t.Fatal(err)
	}
	pos := first.State.Positions["api"]
	pos.X -= 80
	pos.Locked = true
	first.State.Positions["api"] = pos
	project := isotopo.DesignProject{Version: 1, Format: "yaml", Source: source, State: first.State}
	encoded, err := json.Marshal(project)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	in := filepath.Join(dir, "topology.isotopo.json")
	if err := os.WriteFile(in, encoded, 0600); err != nil {
		t.Fatal(err)
	}
	want, err := isotopo.DesignScene(doc, isotopo.DesignOptions{Previous: &first.State})
	if err != nil {
		t.Fatal(err)
	}
	oldReport, oldProjection, oldRepair := flagReport, flagProjection, flagRepair
	t.Cleanup(func() { flagReport, flagProjection, flagRepair = oldReport, oldProjection, oldRepair })
	flagReport, flagRepair = true, true
	for _, view := range []string{"iso", "top", "iso"} {
		flagProjection = view
		out := filepath.Join(dir, view)
		if code, e := renderFile(in, out); code != 0 || e != nil {
			t.Fatalf("export %s: %d %v", view, code, e)
		}
		read := func(file string) string {
			data, e := os.ReadFile(filepath.Join(out, file))
			if e != nil {
				t.Fatal(e)
			}
			return string(data)
		}
		if read("topology.svg") != want.Preview(view).SVG || read("topology.yaml") != source || read("topology.isotopo.json") != string(encoded) || !strings.Contains(read("topology.html"), `id="design-state"`) {
			t.Fatalf("saved source, state or displayed %s geometry lost", view)
		}
		var report isotopo.RenderReport
		if err := json.Unmarshal([]byte(read("report.json")), &report); err != nil {
			t.Fatal(err)
		}
		if report.Display == nil || len(report.Display.Targets) != 1 || report.Display.Targets[0].Width != 1440 || (report.PlanRouteCrowding != nil) != (view == "top") {
			t.Fatalf("wrong %s report", view)
		}
		in = filepath.Join(out, "topology.isotopo.json")
	}
	if code, e := validateFile(in); code != 0 || e != nil {
		t.Fatalf("validate %d %v", code, e)
	}
	if e := os.WriteFile(in, []byte(`{"version":999}`), 0600); e != nil {
		t.Fatal(e)
	}
	if code, e := validateFile(in); code != 3 || e != nil {
		t.Fatalf("invalid project accepted %d %v", code, e)
	}
}

func TestCloudBlankServiceChain(t *testing.T) {
	for provider, ids := range map[string][]string{"aws": {"apigw", "lambda", "sqs"}, "azure": {"front-door", "web-app", "sql"}, "gcp": {"lb", "gke", "sql"}} {
		t.Run(provider, func(t *testing.T) {
			src := []byte(blankSource)
			apply := func(kind string, fields map[string]string) {
				t.Helper()
				updated, err := isotopo.ApplyOpText("yaml", src, isotopo.EditOp{Kind: kind, Fields: fields})
				if err != nil {
					t.Fatal(err)
				}
				src = updated
			}
			for _, id := range ids {
				apply("service", map[string]string{"ref": "cloud://" + provider + "@1/" + id})
			}
			for i, id := range ids[1:] {
				apply("add-edge", map[string]string{"from": ids[i], "to": id, "routing": "orthogonal"})
			}
			for _, view := range []string{"iso", "top"} {
				doc, err := isotopo.ParseYAML(src)
				if err != nil {
					t.Fatal(err)
				}
				doc.Canvas.Projection = view
				_, report := isotopo.RenderSceneWithReport(doc)
				if len(report.Defects) != 0 {
					t.Errorf("%s: %+v", view, report.Defects)
				}
			}
		})
	}
}
