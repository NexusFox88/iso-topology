package style_test

import (
	"encoding/json"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/style"
	"testing"
)

func TestPartialDesignThemeKeepsOrdinaryPresentation(t *testing.T) {
	const source = `nodes:
  scene:
    shape: composite
    parts:
      - id: group
        shape: group
        label: Services
        parts:
          - {id: api, shape: rectangle, label: API}
          - {id: db, shape: cylinder, label: Database}
`
	base, _ := input.ParseYAML([]byte(source))
	style.ApplyDesignProfile(base)
	doc, err := input.ParseYAML([]byte("theme: {text: {size: 28, orient: screen}}\n" + source))
	if err != nil {
		t.Fatal(err)
	}
	authored, _ := json.Marshal(doc.Theme)
	theme := doc.Theme
	style.ApplyDesignProfile(doc)
	if doc.Theme.Text.Color != base.Theme.Text.Color || doc.Theme.Text.Family != base.Theme.Text.Family || *doc.Theme.Text.Size != 28 || doc.Theme.Text.Orient != "screen" {
		t.Fatalf("partial text override lost presentation: %+v", doc.Theme.Text)
	}
	for i, p := range doc.Scene().Parts[0].Parts {
		b := base.Scene().Parts[0].Parts[i]
		got := style.ResolveStyleWithRole(doc.Theme, p.Shape, p.Role, p.Preset, p.Style)
		want := style.ResolveStyleWithRole(base.Theme, b.Shape, b.Role, b.Preset, b.Style)
		g, _ := json.Marshal(got.Palette)
		w, _ := json.Marshal(want.Palette)
		if string(g) != string(w) || p.Geom.H != b.Geom.H {
			t.Fatal("typography replaced ordinary node palette/height", p.ID)
		}
	}
	if doc.Scene().Parts[0].Role != "tray" {
		t.Fatal("parse-time caption style suppressed default tray")
	}
	after, _ := json.Marshal(theme)
	if string(after) != string(authored) {
		t.Fatal("mutated authored theme")
	}
}
