package diagnostics_test

import (
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/input"
)

func TestStructuredContentOcclusionWithoutLabel(t *testing.T) {
	doc, err := input.ParseYAML([]byte(`theme: {use: technical}
nodes:
  scene:
    shape: composite
    parts:
      - id: hidden
        shape: rectangle
        geom: {w: 168, d: 160, h: 80}
        content: {header: Orders, rows: [POST /orders]}
      - id: front
        shape: rectangle
        geom: {w: 180, d: 180, h: 180}
        offset: {wx: 15, wy: 15}
        label: Foreground
`))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, issue := range diagnostics.LabelOcclusionIssues(doc) {
		if strings.Contains(issue.Message, "Orders") && strings.Contains(issue.Message, "hidden") {
			found = true
		}
	}
	if !found {
		t.Fatal("structured content was omitted because label was empty")
	}
}
