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
	paths, err := Write(dir, b)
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
