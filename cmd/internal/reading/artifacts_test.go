package reading

import (
	iso "github.com/NexusFox88/iso-topology"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadingArtifactsRetainIncompleteCoverage(t *testing.T) {
	dir := t.TempDir()
	b := iso.ReadingBundle{Version: 1, Width: 960, Complete: false, UncoveredNodes: []string{"absent"}, UncoveredEdges: []int{4}, Views: []iso.ReadingView{{ID: "detail-a", Nodes: []string{"visible"}, SVG: "<svg/>"}}}
	paths, err := Write(dir, b, nil)
	if err != nil || len(paths) != 3 {
		t.Fatal(paths, err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "reading", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"false", "absent", "[4]", "../project.isotopo.json", "../topology.svg"} {
		if !strings.Contains(string(data), want) {
			t.Fatal("missing handoff fact", want)
		}
	}
}

func TestOutlineIndependentOfReadingCoverage(t *testing.T) {
	d, err := iso.ParseYAML([]byte(`nodes:
  scene:
    shape: composite
    parts:
      - id: entry
        shape: group
        parts: [{id: a, shape: rectangle, label: "<bad>"}]
      - {id: b, shape: rectangle}
    connectors:
      - {from: a, to: b, label: first}
      - {from: b, to: a}
      - {from: a, to: b, label: last}
`))
	if err != nil {
		t.Fatal(err)
	}
	o := outline(d, "hash")
	if len(o.Nodes) != 3 || o.Nodes[1].Parent != "entry" || len(o.Edges) != 3 || o.Edges[1].From != "b" || o.Edges[2].Index != 2 {
		t.Fatal(o)
	}
	p, err := o.page()
	if err != nil || !strings.Contains(string(p), "&lt;bad&gt;") || strings.Contains(string(p), "<bad>") {
		t.Fatal(err, string(p))
	}
}

func TestReadingPageExposesBothDirectionsAndIsolatedNodes(t *testing.T) {
	o := outlineData{Version: 1, Nodes: []outlineNode{{"a", "Public", ""}, {"b", "API", ""}, {"z", "Isolated", ""}}, Edges: []outlineEdge{{0, "a", "b", "HTTPS", "triangle"}, {1, "b", "a", "", "none"}}}
	page, err := o.page()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`data-node="z"`, `data-edge="0"`, `data-edge="1"`, "a to b", "b — a", "HTTPS", "Isolated"} {
		if !strings.Contains(string(page), want) {
			t.Errorf("missing %q", want)
		}
	}
}
