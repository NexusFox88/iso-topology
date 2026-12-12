package integration_test

import (
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"strings"
	"testing"
)

func TestFaceDetailConstraintsSourceRoundTrip(t *testing.T) {
	src := []byte(`nodes:
  item:
    shape: rectangle
    geom: {w: 160, d: 100, h: 40}
    style:
      faces:
        right:
          details:
            - {kind: slots, x: 0.1, y: 0.1, w: 0.8, h: 0.8, count: 8, radius: 0.5, radiusLimit: 2, minSpacing: 4, fill: '#123456'}
`)
	doc, err := iso.ParseYAML(src)
	if err != nil {
		t.Fatal(err)
	}
	before := iso.Render(doc.Scene(), doc.Theme)
	if n := strings.Count(before, `data-detail="slots"`); n != 4 {
		t.Fatalf("expected 4 spaced slots, got %d", n)
	}
	if !strings.Contains(before, `rx="2.00"`) {
		t.Fatal("fixed radius was lost during style lowering")
	}
	data, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	var reopened iso.Document
	if err = json.Unmarshal(data, &reopened); err != nil {
		t.Fatal(err)
	}
	if got := iso.Render(reopened.Scene(), reopened.Theme); got != before {
		t.Fatal("saved constraints did not replay")
	}
	// Editing geometry rebuilds decorative spacing without altering source constraints.
	reopened.Scene().Geom.H = 16
	after := iso.Render(reopened.Scene(), reopened.Theme)
	if n := strings.Count(after, `data-detail="slots"`); n != 2 {
		t.Fatalf("resize did not resolve spacing: %d", n)
	}
	if iso.Render(doc.Scene(), doc.Theme) != before {
		t.Fatal("editing mutated previous state")
	}
}
