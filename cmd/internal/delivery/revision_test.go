package delivery

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

func TestAllPublicationFailuresKeepPreviousPointer(t *testing.T) {
	dir := t.TempDir()
	files := map[string][]byte{"report.json": {1}, "topology.svg": {2}, "layout-state.json": {3}, "read.html": {6}, "source.yaml": {4}, "project.isotopo.json": {5}}
	begin := func() *Transaction {
		tx, e := Begin(dir)
		if e != nil {
			t.Fatal(e)
		}
		return tx
	}
	stale := begin()
	if _, e := begin().publish(t.Context(), files, Snapshot{}); e != nil {
		t.Fatal(e)
	}
	old, _ := readCurrent(dir)
	for limit := 1; limit <= len(files)+2; limit++ {
		tx := begin()
		writes := 0
		tx.write = func(name string, b []byte, m os.FileMode) error {
			writes++
			if writes == limit {
				return errors.New("disk full")
			}
			return os.WriteFile(name, b, m)
		}
		if _, e := tx.publish(t.Context(), files, Snapshot{}); e == nil {
			t.Fatal("accepted interrupted write", limit)
		}
		now, _ := readCurrent(dir)
		if !bytes.Equal(old, now) {
			t.Fatal("corrupt pointer")
		}
	}
	if _, e := stale.publish(t.Context(), files, Snapshot{}); e == nil {
		t.Fatal("stale write")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, e := begin().publish(ctx, files, Snapshot{}); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	entries, e := os.ReadDir(dir)
	if e != nil || len(entries) != 2 {
		t.Fatal(entries, e)
	}
}
func TestGraphChecks(t *testing.T) {
	doc, e := iso.ParseYAML([]byte(`nodes:
  scene:
    shape: composite
    parts:
    - {id: zone, shape: group, parts: [{id: app, shape: rectangle}]}
    - {id: out, shape: cylinder}
    connectors:
    - {from: app.left, to: out, label: read}
    - {from: app.left, to: out, label: write}
    - {from: out, to: zone}
`))
	if e != nil {
		t.Fatal(e)
	}
	graph := Inventory(doc)
	expected, _ := json.Marshal(graph)
	if e = CheckInput(doc, expected); e != nil {
		t.Fatal(e)
	}
	for _, change := range []func(*Graph){
		func(g *Graph) { g.Edges[1] = g.Edges[0] },
		func(g *Graph) { g.Edges[1].From = "zone" },
		func(g *Graph) { g.Edges[0].From = "app.right" },
		func(g *Graph) { g.Edges[2].To, g.Edges[2].From = g.Edges[2].From, g.Edges[2].To },
		func(g *Graph) { g.Nodes[1].Parent = "" },
	} {
		want := Inventory(doc)
		change(&want)
		b, _ := json.Marshal(want)
		if e = CheckInput(doc, b); e == nil || !strings.Contains(e.Error(), "missing expected") {
			t.Fatal("accepted changed graph", e)
		}
	}
}
func TestFeedbackListsAllInvalidParts(t *testing.T) {
	doc, e := iso.ParseYAML([]byte(`nodes:
  scene:
    shape: composite
    parts:
    - {id: rack, shape: composite, parts: [{id: nested, shape: rectangle}]}
    - {id: first, shape: cuboid, icon: "iso://glyph/no-such-1"}
    - {id: second, shape: box, icon: "iso://glyph/no-such-2"}
    connectors:
    - {from: rack.nested, to: missing}
`))
	if e != nil {
		t.Fatal(e)
	}
	e = CheckInput(doc, nil)
	if e == nil {
		t.Fatal("bad input accepted")
	}
	for _, s := range []string{"missing", "bare child ID", "group", "no-such-1", "no-such-2", "rectangle"} {
		if !strings.Contains(e.Error(), s) {
			t.Errorf("missing %s in %v", s, e)
		}
	}
}
