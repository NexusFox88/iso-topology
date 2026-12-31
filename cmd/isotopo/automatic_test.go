package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

func TestAutomaticProjectRoundTrip(t *testing.T) {
	src := []byte(`# preserve this source
theme: {use: clean-light}
nodes:
  scene:
    shape: composite
    parts:
      - {id: source, shape: rectangle, label: Input}
      - {id: plan, shape: rectangle, label: Coordinator}
      - {id: store, shape: cylinder, label: Records}
      - {id: run, shape: rectangle, label: Executor}
    connectors:
      - {from: source, to: plan, label: submit}
      - {from: plan, to: store, label: write}
      - {from: plan, to: run, label: start}
      - {from: run, to: plan, label: done}
`)
	dir := t.TempDir()
	in, out := filepath.Join(dir, "draft.yaml"), filepath.Join(dir, "out")
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	read := func(path string) []byte { t.Helper(); b, e := os.ReadFile(path); must(e); return b }
	must(os.WriteFile(in, src, 0600))
	must(designCommand([]string{"--deliver", in, out}))
	ptr := filepath.Join(out, "current.json")
	var receipt struct{ Revision string }
	seal := read(ptr)
	must(json.Unmarshal(seal, &receipt))
	rev := filepath.Join(out, receipt.Revision)
	var state iso.LayoutState
	must(json.Unmarshal(read(filepath.Join(rev, "layout-state.json")), &state))
	if state.Presentation != "reading-v3" {
		t.Fatal(state)
	}
	opt := iso.DesignOptions{Previous: &iso.LayoutState{Version: 1}}
	studio, err := designStudioState("yaml", src, opt)
	must(err)
	if !reflect.DeepEqual(studio.Positions, state.Positions) || studio.Presentation != state.Presentation || studio.DisplayWidth != state.DisplayWidth {
		t.Fatal("Studio and CLI disagree")
	}
	doc, err := iso.ParseYAML(src)
	must(err)
	legacy, err := iso.DesignScene(doc, iso.DesignOptions{})
	must(err)
	if legacy.State.Presentation == state.Presentation {
		t.Fatal("implicit application default leaked into Go API")
	}
	project := filepath.Join(rev, "project.isotopo.json")
	next := filepath.Join(dir, "extracted.yaml")
	args := []string{"--extract-source", project, next}
	must(designCommand(args))
	if designCommand(args) == nil || !bytes.Equal(read(next), src) {
		t.Fatal("extraction must preserve existing files and comments")
	}
	for i, entry := range [][]string{{project}, {"--state", project, next}} {
		dest := filepath.Join(dir, []string{"open", "continued"}[i])
		must(designCommand(append(entry, dest)))
		if !bytes.Equal(read(filepath.Join(rev, "topology.svg")), read(filepath.Join(dest, "topology.svg"))) {
			t.Fatal("changed drawing on reopen", i)
		}
	}
	must(os.WriteFile(next, []byte("nodes: ["), 0600))
	if designCommand([]string{"--deliver", "--state", project, next, out}) == nil || !bytes.Equal(seal, read(ptr)) {
		t.Fatal("failed revision replaced checked delivery")
	}
}

// Cloud and person resolve to a physical footprint that differs from the
// initial card. Stroke and label sizing must use the reopened footprint.
func TestAutomaticShapeFootprintsReopen(t *testing.T) {
	src := []byte(`theme: {use: handdrawn-paper}
nodes:
  scene:
    shape: composite
    parts:
      - {id: reader, shape: person, label: Reader}
      - {id: hub, shape: hexagon, label: Task Manager}
      - {id: bucket, shape: cylinder, label: Storage}
      - {id: remote, shape: cloud, label: CDN}
      - {id: job, shape: rectangle, label: Executor}
      - {id: report, shape: document, label: Run summary}
    connectors:
      - {from: reader, to: hub, label: start}
      - {from: hub, to: bucket, label: load}
      - {from: hub, to: remote, label: request}
      - {from: hub, to: job, label: run}
      - {from: job, to: hub, label: return}
      - {from: hub, to: report, label: publish}
`)
	dir := t.TempDir()
	in := filepath.Join(dir, "input.yaml")
	if err := os.WriteFile(in, src, 0600); err != nil {
		t.Fatal(err)
	}
	if err := designCommand([]string{"--deliver", in, filepath.Join(dir, "out")}); err != nil {
		t.Fatal(err)
	}
}

func TestAutomaticBranchInsertRetainsSiblings(t *testing.T) {
	root := t.TempDir()
	const before = `theme: {use: clean-light}
nodes:
  scene:
    shape: composite
    parts:
      - {id: entry, shape: rectangle, label: Station}
      - id: plant
        shape: group
        label: Assembly
        parts:
          - {id: pickup, shape: rectangle, label: Pickup}
          - {id: hub, shape: rectangle, label: Dispatch}
          - {id: bay, shape: rectangle, label: Loading}
          - {id: archive, shape: rectangle, label: Log}
    connectors:
      - {from: entry, to: pickup}
      - {from: pickup, to: hub}
      - {from: hub, to: bay}
      - {from: hub, to: archive}
`
	run := func(name, src, prev string) (iso.LayoutState, string) {
		t.Helper()
		in, out := filepath.Join(root, name+".yaml"), filepath.Join(root, name)
		if err := os.WriteFile(in, []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
		args := []string{"--deliver"}
		if prev != "" {
			args = append(args, "--state", prev)
		}
		if err := designCommand(append(args, in, out)); err != nil {
			t.Fatal(err)
		}
		read := func(path string, dst any) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(data, dst); err != nil {
				t.Fatal(err)
			}
		}
		var ptr struct{ Revision string }
		read(filepath.Join(out, "current.json"), &ptr)
		folder := filepath.Join(out, ptr.Revision)
		var state iso.LayoutState
		read(filepath.Join(folder, "layout-state.json"), &state)
		return state, filepath.Join(folder, "project.isotopo.json")
	}
	a, project := run("before", before, "")
	next := strings.Replace(before, "    connectors:", "          - {id: dock, shape: rectangle, label: Dock}\n    connectors:", 1) + "      - {from: bay, to: dock, label: ship}\n"
	b, updated := run("after", next, project)
	if len(a.Routes) != 4 || len(b.Routes) != 5 || len(b.Positions) != len(a.Positions)+1 {
		t.Fatal("incomplete route or position inventory")
	}
	for key, pos := range a.Positions {
		if got := b.Positions[key]; got != pos {
			t.Errorf("moved or resized %q: %+v to %+v", key, pos, got)
		}
	}
	for key, path := range a.Routes {
		if !reflect.DeepEqual(b.Routes[key], path) {
			t.Errorf("changed unaffected connection %s -> %s", path.From, path.To)
		}
	}
	c, _ := run("reopen", next, updated)
	if !reflect.DeepEqual(b, c) {
		t.Fatal("layout changed after reopening the saved revision")
	}
}
