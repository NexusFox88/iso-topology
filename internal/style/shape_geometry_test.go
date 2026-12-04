package style_test

import (
	"fmt"
	"github.com/NexusFox88/iso-topology/iso25d"
	"reflect"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/input"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/style"
)

func TestShapeGeometryDefaultsAndEditing(t *testing.T) {
	doc, err := input.ParseYAML([]byte(`
theme:
  use: technical
  roleGeoms: {hero: {w: 220, d: 160, h: 30}}
nodes:
  single: {shape: rack, label: Host}
  scene:
    shape: composite
    parts:
      - {id: service, shape: rectangle, label: Service}
      - {id: store, shape: cylinder, label: Storage}
      - {id: fixed, shape: cylinder, geom: {w: 210, h: 90}}
      - {id: hero, role: hero, shape: rectangle}
      - id: group
        shape: group
        parts: [{id: nested, shape: queue}]
`))
	if err != nil {
		t.Fatal(err)
	}
	ps := doc.Nodes["scene"].Parts
	if ps[0].Geom.W != 168 || ps[0].Geom.H != 18 || ps[1].Geom.H != 64 || doc.Nodes["single"].Geom.H != 132 {
		t.Fatal("node families lost their distinct proportions")
	}
	if ps[2].Geom.W != 210 || ps[2].Geom.H != 90 || ps[2].Geom.D != 0 {
		t.Fatal("authored geometry must be preserved as a whole, including unset dimensions")
	}
	if ps[3].Geom.W != 220 || ps[4].Geom != nil || ps[4].Parts[0].Geom.H != 28 {
		t.Fatal("role precedence or nested/container geometry changed")
	}
	// A newly added node uses the same proportions without copying settings
	// from an existing node; later edits must not mutate the theme's template.
	added := &model.CompositePart{ID: "added", Shape: "cylinder"}
	doc.Nodes["scene"].Parts = append(ps, added)
	style.ApplyRoleDefaults(doc)
	if added.Geom.H != 64 {
		t.Fatal("new node failed to inherit its family's proportions")
	}
	added.Geom.H = 80
	style.ApplyRoleDefaults(doc)
	if added.Geom.H != 80 || ps[1].Geom.H != 64 || doc.Theme.ShapeGeoms["cylinder"].H != 64 {
		t.Fatal("editing one node changed siblings or the design system")
	}
}

func TestShapeGeometryAuthoredOverrideAndNoOptIn(t *testing.T) {
	doc, err := input.ParseJSON([]byte(`{"theme":{"use":"technical","shapeGeoms":{"rectangle":{"w":190,"d":110,"h":26}}},"nodes":{"a":{"shape":"rectangle"},"b":{"shape":"cylinder"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Nodes["a"].Geom.W != 190 || doc.Nodes["b"].Geom.H != 64 {
		t.Fatal("shape overrides should merge by family with the built-in theme")
	}
	plain, err := input.ParseYAML([]byte("nodes:\n  a: {shape: rectangle}\n"))
	if err != nil || plain.Nodes["a"].Geom != nil {
		t.Fatal("documents without shape geometry must keep legacy dimensions")
	}
}

func TestShapeGeometryMeasuresContentBeforeLayout(t *testing.T) {
	for _, shape := range []string{"rectangle", "square", "cylinder", "hexprism"} {
		for _, label := range []string{"InternationalSettlementCoordinator", "Payment authorization and settlement", "订单处理与持久化服务", "Coordinator\nPrimary region\nStandby replica"} {
			t.Run(shape+"/"+label, func(t *testing.T) {
				doc, err := input.ParseJSON([]byte(fmt.Sprintf(`{"theme":{"use":"technical"},"nodes":{"item":{"shape":%q,"label":%q,"icon":"iso://glyph/code"}}}`, shape, label)))
				if err != nil {
					t.Fatal(err)
				}
				node := doc.Nodes["item"]
				_, o := style.Flatten(node, doc.Theme)
				c := iso25d.ShapeContent(shape, o)
				if c.Fit.Status != "estimated-fit" {
					t.Fatalf("content does not fit: %+v", c.Fit)
				}
				for _, item := range c.Fit.Items {
					if item.Kind == "text" && item.FontSize < 15.99 {
						t.Fatalf("default shrank text instead of measuring: %.2f", item.FontSize)
					}
				}
				base := doc.Theme.ShapeGeoms[shape]
				if node.Geom.W < base.W || node.Geom.D < base.D || node.Geom.H != base.H {
					t.Fatal("content broke family proportions/height")
				}
				original := *node.Geom
				style.ApplyRoleDefaults(doc)
				if !reflect.DeepEqual(original, *node.Geom) {
					t.Fatal("reapplying defaults changed geometry")
				}
			})
		}
	}
}

func TestShapeGeometryKeepsAuthoredContentConstraints(t *testing.T) {
	src := `theme: {use: technical}
nodes:
  item:
    shape: rectangle
    label: InternationalSettlementCoordinator
    geom: {w: 80, d: 60, h: 12}
`
	doc, err := input.ParseYAML([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	g := doc.Nodes["item"].Geom
	if g.W != 80 || g.D != 60 || g.H != 12 {
		t.Fatal("authored geometry overwritten to fit content")
	}
	// Renaming through source re-parsing gets a fresh content budget. Runtime
	// defaults are never serialized as new authored width/height constraints.
	short, err := input.ParseYAML([]byte("theme: {use: technical}\nnodes:\n  a: {shape: rectangle, label: API}\n"))
	if err != nil {
		t.Fatal(err)
	}
	long, err := input.ParseYAML([]byte("theme: {use: technical}\nnodes:\n  a: {shape: rectangle, label: internationalsettlementcoordinator}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if short.Nodes["a"].Geom.W != 168 || long.Nodes["a"].Geom.W <= short.Nodes["a"].Geom.W {
		t.Fatal("rename did not remeasure inherited dimensions")
	}
}
