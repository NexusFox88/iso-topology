package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

func TestStudioProjectPreviewSaveAndReplay(t *testing.T) {
	const source = "# source stays authored\nnodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: api, shape: rectangle, label: API}\n      - {id: db, shape: cylinder, label: Database}\n    connectors: [{from: api, to: db, routing: orthogonal}]\n"
	doc, _ := iso.ParseYAML([]byte(source))
	first, err := iso.DesignScene(doc, iso.DesignOptions{Purpose: "deployment"})
	if err != nil {
		t.Fatal(err)
	}
	original, _ := json.Marshal(iso.DesignProject{Version: 1, Format: "yaml", Source: source, State: first.State})
	path := filepath.Join(t.TempDir(), "test.isotopo.json")
	if err := os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	handler, err := studioHandler(path)
	if err != nil {
		t.Fatal(err)
	}
	type answer struct {
		Source string           `json:"yaml"`
		SVG    string           `json:"svg"`
		State  iso.LayoutState  `json:"layout_state"`
		Report iso.RenderReport `json:"report"`
		Fields []iso.Field      `json:"fields"`
	}
	post := func(route, src string, state iso.LayoutState, want int) answer {
		t.Helper()
		body, _ := json.Marshal(map[string]any{"source": src, "previous": state})
		req := httptest.NewRequest("POST", route, bytes.NewReader(body))
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s status %d: %s", route, w.Code, w.Body.String())
		}
		var result answer
		if want == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
		}
		return result
	}
	get := func(route string) string {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", route, nil))
		if w.Code != 200 {
			t.Fatalf("GET %s: %d %s", route, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	if html := get("/"); !strings.Contains(html, `id="design-state"`) || !strings.Contains(html, "source stays authored") {
		t.Fatal("project did not bootstrap Studio")
	}
	if get("/topology.svg") != first.Scene.SVG {
		t.Fatal("served SVG differs from project")
	}
	moved := post("/api/move?kind=node&id=api&dwx=-80&dwy=-40", source, first.State, 200)
	if moved.State.Purpose != "deployment" || moved.State.DisplayWidth != 1600 {
		t.Fatal("Studio edit lost purpose")
	}
	if moved.Source != source {
		t.Fatal("drag baked coordinates into source")
	}
	p, old := moved.State.Positions["api"], first.State.Positions["api"]
	if p.X != old.X-80 || p.Y != old.Y-40 || !p.Locked {
		t.Fatal("drag did not use displayed geometry")
	}
	disk, _ := os.ReadFile(path)
	if !bytes.Equal(disk, original) {
		t.Fatal("preview wrote the project file")
	}
	// View switching must not change the composition or overwrite source/state.
	top := post("/api/render?projection=top", source, moved.State, 200)
	if top.Report.PlanRouteCrowding == nil || top.Report.IsoRouteCrowding != nil {
		t.Fatal("top preview retained isometric diagnostics")
	}
	a, _ := json.Marshal(top.State)
	b, _ := json.Marshal(moved.State)
	if !bytes.Equal(a, b) {
		t.Fatal("plan preview recomposed scene")
	}
	fields := post("/api/fields?kind=node&id=api", source, moved.State, 200)
	found := false
	for _, f := range fields.Fields {
		if f.Path == "geom.w" {
			found = f.Value == "" && f.Eff == "128"
		}
	}
	if !found {
		t.Fatal("detail form doesn't show the chosen family geometry")
	}
	post("/api/save", source, moved.State, 200)
	saved, _ := os.ReadFile(path)
	project, err := iso.ParseDesignProject(saved)
	if err != nil {
		t.Fatal(err)
	}
	if project.Source != source || !project.State.Positions["api"].Locked {
		t.Fatal("save dropped source or history")
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0600 {
		t.Fatal("save changed permissions")
	}
	if get("/topology.svg") != moved.SVG {
		t.Fatal("saved project did not reopen identically")
	}
	// Invalid source / state and format changes never replace the last good file.
	post("/api/save", "nodes: [", moved.State, 422)
	bad := iso.LayoutState{Version: 99}
	post("/api/save", source, bad, 422)
	post("/api/save?format=json", source, moved.State, 400)
	after, _ := os.ReadFile(path)
	if !bytes.Equal(saved, after) {
		t.Fatal("rejected save changed file")
	}
	// Broken external source still bootstraps project transport so it can be repaired.
	broken, _ := json.Marshal(iso.DesignProject{Version: 1, Format: "yaml", Source: "nodes: [", State: moved.State})
	if err := os.WriteFile(path, broken, 0600); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(get("/"), `id="design-state"`) {
		t.Fatal("invalid source lost project mode")
	}
	// Undo can be persisted, not just displayed until the next refresh.
	post("/api/save", source, first.State, 200)
	if get("/topology.svg") != first.Scene.SVG {
		t.Fatal("undo save did not restore original design")
	}
}
