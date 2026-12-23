package editing_test

import (
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/render"
	scenepkg "github.com/NexusFox88/iso-topology/internal/scene"
)

func TestCloudArrange(t *testing.T) {
	src := []byte(`nodes:
  scene:
    shape: composite
    parts:
      - {id: a, shape: rectangle, offset: {wx: 20, wy: 60}}
      - {id: b, shape: rectangle, offset: {wx: 240, wy: 30}}
      - {id: c, shape: rectangle, offset: {wx: 620, wy: 80}}
    connectors:
      - {from: a, to: b} # keep this
`)
	step := func(action string, ids ...string) {
		out, err := editing.ApplyOpText("yaml", src, editing.EditOp{Kind: "arrange", ID: "pool", IDs: ids, Fields: map[string]string{"action": action}})
		if err != nil {
			t.Fatalf("%s: %v", action, err)
		}
		if !strings.Contains(string(out), "# keep this") {
			t.Fatal("lost source comment")
		}
		src = out
	}
	step("align-y", "a", "b", "c")
	step("distribute-x", "a", "b", "c")
	d, err := input.ParseYAML(src)
	if err != nil {
		t.Fatal(err)
	}
	p := scenepkg.FindPart(d, "b")
	if p.Offset == nil || p.Offset.WX != 320 || p.Offset.WY != 60 {
		t.Fatal(string(src))
	}
	step("group", "a", "b")
	d, _ = input.ParseYAML(src)
	if scenepkg.ParentOf(d, "a") != "pool" || scenepkg.ParentOf(d, "b") != "pool" {
		t.Fatal(string(src))
	}
	step("ungroup", "pool")
	d, _ = input.ParseYAML(src)
	if len(d.Scene().Parts) != 3 || scenepkg.ParentOf(d, "a") != "" {
		t.Fatal(string(src))
	}
}

func TestCloudPlanBendIsIndependent(t *testing.T) {
	src := []byte(`canvas: {iconMode: face}
nodes:
  scene:
    shape: composite
    parts:
      - {id: a, shape: rectangle}
      - {id: b, shape: rectangle, offset: {wx: 460, wy: 210}}
    connectors:
      - {from: a.port-right-25, to: b.port-left, routing: orthogonal2} # stable
`)
	before, _ := input.ParseYAML(src)
	out, err := editing.ApplyOpText("yaml", src, editing.EditOp{Kind: "move-segment", CI: 0, Segment: 0, DWY: 35, Fields: map[string]string{"projection": "top"}})
	if err != nil {
		t.Fatal(err)
	}
	after, err := input.ParseYAML(out)
	if err != nil || !strings.Contains(string(out), "planWaypoints") || !strings.Contains(string(out), "# stable") {
		t.Fatal(string(out), err)
	}
	if render.RenderScene(before).SVG != render.RenderScene(after).SVG {
		t.Fatal("plan edit changed iso routing")
	}
	before.Canvas.Projection = "top"
	after.Canvas.Projection = "top"
	if render.RenderScene(before).SVG == render.RenderScene(after).SVG {
		t.Fatal("plan edit ignored")
	}
}
