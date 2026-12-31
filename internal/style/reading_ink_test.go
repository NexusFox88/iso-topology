package style

import (
	"reflect"
	"testing"

	model "github.com/NexusFox88/iso-topology/internal/model"
)

func TestReturnLinkKeepsRoleSurfaces(t *testing.T) {
	render := func(reply bool) []*model.Style {
		n := &model.Node{Shape: "composite", Connectors: []*model.Connector{{From: "front", To: "backend"}}}
		if reply {
			n.Connectors = append(n.Connectors, &model.Connector{From: "backend", To: "front"})
		}
		d := &model.Document{Theme: &model.Theme{Use: "clean-light"}, Canvas: &model.Canvas{}, Nodes: map[string]*model.Node{"scene": n}}
		model.UseReadingGrid(d.Canvas)
		model.UseAutomaticPorts(d.Canvas)
		for _, p := range []*model.CompositePart{{ID: "front", Label: "Browser"}, {ID: "backend", Label: "Model"}} {
			p.Shape, p.Geom, p.Style = "rectangle", &model.Geom{}, &model.Style{Text: &model.Text{}}
			*model.CompositePartInferredCard(p) = true
			n.Parts = append(n.Parts, p)
		}
		StyleReadingRoles(d)
		return []*model.Style{n.Parts[0].Style, n.Parts[1].Style}
	}
	before, after := render(false), render(true)
	if before[0].Palette == nil || before[1].Palette == nil || !reflect.DeepEqual(before, after) {
		t.Fatal("adding the reply changed an existing role surface")
	}
}

func TestReadingInkTracksTopologyWithoutOverwritingStyle(t *testing.T) {
	for _, theme := range []string{"handdrawn-paper", "clean-light", "navy-glass"} {
		st := &model.Stroke{Color: "#567123"}
		c := &model.Connector{From: "b", To: "c", Stroke: st, LabelColor: "#abcdef"}
		n := &model.Node{Shape: "composite", Parts: []*model.CompositePart{{ID: "a"}, {ID: "b"}, {ID: "c", Shape: "cylinder"}},
			Connectors: []*model.Connector{{From: "a", To: "b"}, {From: "a", To: "c"}, c}}
		d := &model.Document{Theme: &model.Theme{Use: theme}, Nodes: map[string]*model.Node{"scene": n}}
		ApplyReadingInk(d)
		if n.Connectors[0].Stroke.Color == n.Connectors[1].Stroke.Color ||
			c.Stroke != st || c.Stroke.Color != "#567123" || c.LabelColor != "#abcdef" || c.LabelBg != "" {
			t.Fatal(theme)
		}
	}
}

func TestReadingMarksAndDiskLabel(t *testing.T) {
	if cardMark("Box") != "" || cardMark("Redis / Memcached") != "" || cardMark("Kafka") != "iso://si/apachekafka" {
		t.Fatal("identity inferred from ambiguous label or missing known component")
	}
	if cardMark("Terminal") == cardMark("Code repository") || cardMark("Pull Request") == cardMark("Code repository") {
		t.Fatal("roles should not share one mark")
	}
	for _, c := range []struct {
		label, expected string
		w               float64
	}{
		{"订单记录", "订单\n记录", 180}, {"订单记录", "订单记录", 440}, {"CJK 文字", "CJK 文字", 180}, {"已\n分行", "已\n分行", 160},
	} {
		if s, _ := BalanceDiskLabel(c.label, c.w, 34); s != c.expected {
			t.Fatalf("got %q want %q", s, c.expected)
		}
	}
}
