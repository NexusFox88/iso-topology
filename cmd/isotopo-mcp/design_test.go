package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

func TestDesignToolParityAndStateHandoff(t *testing.T) {
	source := "# preserve\nnodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: api, shape: rectangle, label: API}\n      - {id: db, shape: cylinder, label: Database}\n    connectors: [{from: api, to: db, routing: orthogonal}]\n"
	doc, _ := iso.ParseYAML([]byte(source))
	direct, err := iso.DesignScene(doc, iso.DesignOptions{Purpose: "explanation"})
	if err != nil {
		t.Fatal(err)
	}
	var previous *iso.LayoutState
	for i := 0; i < 2; i++ {
		out := t.TempDir()
		args, _ := json.Marshal(map[string]any{"dsl": source, "output_dir": out, "previous": previous, "purpose": "explanation"})
		text, failed := callTool("iso_design", args)
		if failed {
			t.Fatal(text)
		}
		var result struct {
			State    iso.LayoutState `json:"layout_state"`
			Movement float64         `json:"movement"`
		}
		if err := json.Unmarshal([]byte(text), &result); err != nil {
			t.Fatal(err)
		}
		if result.State.Purpose != "explanation" || result.State.DisplayWidth != 1280 {
			t.Fatal("MCP lost purpose")
		}
		if result.Movement != 0 || len(result.State.Positions) != 2 {
			t.Fatal("MCP lost stable state")
		}
		bundle, e := os.ReadFile(filepath.Join(out, "project.isotopo.json"))
		if e != nil {
			t.Fatal(e)
		}
		project, e := iso.ParseDesignProject(bundle)
		if e != nil || project.Source != source {
			t.Fatal("missing portable source/state pair", e)
		}
		previous = &result.State
		svg, err := os.ReadFile(filepath.Join(out, "topology.svg"))
		if err != nil || string(svg) != direct.Scene.SVG {
			t.Fatal("MCP differs from Go or saved state", err)
		}
		copy, err := os.ReadFile(filepath.Join(out, "source.yaml"))
		if err != nil || string(copy) != source {
			t.Fatal("MCP rewrote source", err)
		}
	}
	args, _ := json.Marshal(map[string]any{"dsl": source, "previous": map[string]any{"version": 99}})
	if _, failed := callTool("iso_design", args); !failed {
		t.Fatal("MCP accepted unknown state version")
	}
}

func TestDesignCacheFollowupKeepsStudioOffset(t *testing.T) {
	// A real onboarding handoff: the human renamed and moved a node, then an
	// agent added reciprocal cache traffic. The force fallback must keep the edit.
	source := `nodes:
  scene:
    shape: composite
    parts:
      - {id: documents, shape: rectangle, label: Knowledge documents, offset: {wx: 24}}
      - {id: chunks, shape: rectangle, label: Chunk}
      - {id: index, shape: cylinder, label: Vector index}
      - {id: user, shape: person, label: User}
      - {id: retrieve, shape: rectangle, label: Retrieve}
      - {id: model, shape: rectangle, label: Model}
      - {id: answer, shape: rectangle, label: Answer}
    connectors:
      - {from: documents, to: chunks}
      - {from: chunks, to: index}
      - {from: user, to: retrieve}
      - {from: index, to: retrieve}
      - {from: retrieve, to: model}
      - {from: model, to: answer}
`
	doc, err := iso.ParseYAML([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	before, err := iso.DesignScene(doc, iso.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	revised := strings.Replace(source, "      - {id: retrieve", "      - {id: cache, shape: cylinder, label: Answer cache}\n      - {id: retrieve", 1)
	revised = strings.Replace(revised, "{from: user, to: retrieve}", "{from: user, to: cache}", 1) + "      - {from: cache, to: answer}\n      - {from: answer, to: cache}\n      - {from: cache, to: retrieve}\n"
	out := t.TempDir()
	args, _ := json.Marshal(map[string]any{"dsl": revised, "previous": before.State, "output_dir": out})
	text, failed := callTool("iso_design", args)
	if failed {
		t.Fatal(text)
	}
	var result struct {
		State iso.LayoutState `json:"layout_state"`
	}
	if err := json.Unmarshal([]byte(text), &result); err != nil {
		t.Fatal(err)
	}
	got := result.State.Positions["documents"]
	if got.X != 24 || got.Y != 0 || got.Z != 0 {
		t.Fatalf("cache follow-up moved the Studio edit: %+v", got)
	}
	bundle, _ := os.ReadFile(filepath.Join(out, "project.isotopo.json"))
	project, err := iso.ParseDesignProject(bundle)
	if err != nil || project.Source != revised {
		t.Fatal("source/state handoff materialized layout or lost authored edits", err)
	}
}

func TestCloudNamedComponent(t *testing.T) {
	src := "canvas: {iconMode: face}\nnodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: app, shape: rectangle, label: API}\n"
	c := json.RawMessage(`{"version":1,"group":{"id":"region","label":"West","shape":"group","parts":[{"id":"app","shape":"rectangle","label":"Worker"}]}}`)
	out := t.TempDir()
	args, _ := json.Marshal(map[string]any{"format": "yaml", "dsl": src, "component_label": "East", "insert_component": c, "output_dir": out})
	text, failed := callTool("iso_design", args)
	if failed {
		t.Fatal(text)
	}
	var res struct {
		IDs map[string]string `json:"component_ids"`
	}
	if err := json.Unmarshal([]byte(text), &res); err != nil || res.IDs["region"] != "region-1" || res.IDs["app"] != "app-1" {
		t.Fatalf("mapping %v %v", res.IDs, err)
	}
	saved, err := os.ReadFile(filepath.Join(out, "project.isotopo.json"))
	if err != nil {
		t.Fatal(err)
	}
	project, err := iso.ParseDesignProject(saved)
	if err != nil || !strings.Contains(project.Source, "label: East") || strings.Contains(project.Source, "label: West") {
		t.Fatalf("label not applied %v %s", err, project.Source)
	}
	args, _ = json.Marshal(map[string]any{"dsl": src, "format": "yaml", "component_label": "North"})
	if text, failed := callTool("iso_design", args); !failed || !strings.Contains(text, "insert_component") {
		t.Fatal(text)
	}
}

func TestCloudTemplateAgentHandoff(t *testing.T) {
	source := "# preserve\nnodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: alb, shape: rectangle, label: Existing, offset: {wx: 800}}\n"
	out := t.TempDir()
	request := map[string]any{"format": "yaml", "dsl": source, "insert_template": "aws-dual-az", "output_dir": out}
	args, _ := json.Marshal(request)
	text, failed := callTool("iso_design", args)
	if failed {
		t.Fatal(text)
	}
	var result struct {
		IDs map[string]string `json:"template_ids"`
	}
	if err := json.Unmarshal([]byte(text), &result); err != nil || result.IDs["alb"] != "alb-1" || result.IDs["pool"] != "pool-1" {
		t.Fatalf("invalid template mapping %v %v", result.IDs, err)
	}
	saved, err := os.ReadFile(filepath.Join(out, "project.isotopo.json"))
	if err != nil {
		t.Fatal(err)
	}
	project, err := iso.ParseDesignProject(saved)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"# preserve", "label: Existing", "alb-1.port-right-24", "web_a-1", "serviceAssets:"} {
		if !strings.Contains(project.Source, expected) {
			t.Errorf("lost %s", expected)
		}
	}
	for _, key := range []string{"clone", "export_component", "insert_component"} {
		request[key] = map[string]any{"clone": []string{"alb"}, "export_component": "alb", "insert_component": map[string]any{}}[key]
		args, _ = json.Marshal(request)
		if msg, failed := callTool("iso_design", args); !failed || !strings.Contains(msg, "insert_template") {
			t.Fatalf("combined %s: %s", key, msg)
		}
		delete(request, key)
	}
}

func TestDesignDeliverWithIndependentGraph(t *testing.T) {
	dir := t.TempDir()
	const source = "nodes:\n  scene:\n    shape: composite\n    parts: [{id: web, shape: rectangle, label: Web}, {id: data, shape: cylinder, label: Store}]\n    connectors: [{from: web, to: data, arrow: triangle}]\n"
	want := json.RawMessage(`{"nodes":[{"id":"web","label":"Web","shape":"rectangle"},{"id":"data","shape":"cylinder","label":"Store"}],"edges":[{"from":"web","to":"data","arrow":"triangle"}]}`)
	call := func(s string) (string, bool) {
		args, _ := json.Marshal(map[string]any{"dsl": s, "output_dir": dir, "readable": true, "deliver": true, "expected_graph": want})
		return callDesign(args)
	}
	text, bad := call(source)
	if bad || !strings.Contains(text, "expected-to-source-to-scene") || !strings.Contains(text, "read.html") {
		t.Fatal(text)
	}
	if text, bad = call(strings.Replace(source, "from: web, to: data", "from: data, to: web", 1)); !bad || !strings.Contains(text, "missing expected edge") {
		t.Fatal(text)
	}
}

func TestDesignToolChecksOriginalRequirements(t *testing.T) {
	dir := t.TempDir()
	input := map[string]any{
		"dsl":        "nodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: a, label: Inlet, shape: rectangle}\n      - {id: b, label: Outlet, shape: rectangle}\n    connectors: [] # reserved\n",
		"output_dir": dir, "deliver": true,
		"requirements": map[string]any{"brief": "Inlet → Outlet", "nodes": []map[string]string{{"id": "a", "label": "Inlet"}, {"id": "b", "label": "Outlet"}}},
	}
	call := func() (string, bool) { b, _ := json.Marshal(input); return callDesign(b) }
	if msg, bad := call(); !bad || !strings.Contains(msg, "missing_edge") {
		t.Fatal("accepted missing edge", msg)
	}
	ptr := filepath.Join(dir, "current.json")
	if _, err := os.Stat(ptr); !os.IsNotExist(err) {
		t.Fatal("published incomplete graph")
	}
	input["repair_missing"] = true
	if msg, bad := call(); bad || !strings.Contains(msg, "requirements.json") {
		t.Fatalf("failed repair: %.400s", msg)
	}
	var rev struct{ Revision string }
	data, e := os.ReadFile(ptr)
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(data, &rev); e != nil {
		t.Fatal(e)
	}
	project, e := os.ReadFile(filepath.Join(dir, rev.Revision, "project.isotopo.json"))
	if e != nil {
		t.Fatal(e)
	}
	p, e := iso.ParseDesignProject(project)
	if e != nil || !strings.Contains(p.Source, "# reserved") {
		t.Fatal(e, p.Source)
	}
	delete(input, "requirements")
	delete(input, "repair_missing")
	input["previous_project"] = string(project)
	if msg, bad := call(); !bad || !strings.Contains(msg, "missing_edge") {
		t.Fatal("lost inherited requirement", msg)
	}
	if now, _ := os.ReadFile(ptr); string(now) != string(data) {
		t.Fatal("failed edit moved current")
	}
}
