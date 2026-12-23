package editing_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/provider"
	"github.com/NexusFox88/iso-topology/internal/render"
	scenepkg "github.com/NexusFox88/iso-topology/internal/scene"
)

func TestCloudGroupGeometry(t *testing.T) {
	s, _ := provider.Template("azure-recovery")
	src := []byte(strings.Replace(s, "label: Secondary", "label: Secondary # preserve this", 1))
	operation := func(action, scale string) editing.EditOp {
		return editing.EditOp{Kind: "arrange", ID: "recovery", IDs: []string{"recovery"}, Fields: map[string]string{"action": action, "scale": scale}}
	}
	for _, scale := range []string{"0", "NaN", "10", "0.001"} {
		if out, err := editing.ApplyOpText("yaml", src, operation("scale", scale)); err == nil || !bytes.Equal(out, src) {
			t.Fatal("unsafe scale accepted", scale)
		}
	}
	out, err := editing.ApplyOpText("yaml", src, operation("scale", "1.25"))
	if err != nil {
		t.Fatal(err)
	}
	a, _ := input.ParseYAML(src)
	b, err := input.ParseYAML(out)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(out, []byte("# preserve this")) {
		t.Fatal("lost comment")
	}
	for _, id := range []string{"backup", "replica", "web", "db"} {
		before, after := scenepkg.FindPart(a, id), scenepkg.FindPart(b, id)
		factor := 1.
		if id == "backup" || id == "replica" {
			factor = 1.25
		}
		if before.Geom.W*factor != after.Geom.W || before.Geom.D*factor != after.Geom.D || before.Geom.H != after.Geom.H || before.Icon != after.Icon || before.Offset.WX*factor != after.Offset.WX || before.Offset.WY*factor != after.Offset.WY {
			t.Errorf("changed wrong dimensions at %s (%v, %v)", id, *after.Geom, *after.Offset)
		}
	}
	for i, edge := range a.Scene().Connectors {
		other := b.Scene().Connectors[i]
		if edge.From != other.From || edge.To != other.To {
			t.Fatal("ports changed")
		}
	}
	if _, err := editing.ApplyOpText("yaml", src, operation("raise", "")); err == nil {
		t.Error("already topmost")
	}
	lowered, err := editing.ApplyOpText("yaml", src, operation("lower", ""))
	if err != nil {
		t.Fatal(err)
	}
	reordered, err := input.ParseYAML(lowered)
	if err != nil {
		t.Fatal(err)
	}
	for _, view := range []string{"iso", "top"} {
		reordered.Canvas.Projection = view
		svg := render.RenderScene(reordered).SVG
		first, second := strings.Index(svg, `data-part-id="recovery"`), strings.Index(svg, `data-part-id="primary"`)
		if first < 0 || second <= first {
			t.Errorf("bad %s order %d %d", view, first, second)
		}
	}
	restored, err := editing.ApplyOpText("yaml", lowered, operation("raise", ""))
	if err != nil || !bytes.Equal(restored, src) {
		t.Errorf("order did not round trip: %v", err)
	}
}
