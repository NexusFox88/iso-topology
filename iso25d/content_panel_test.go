package iso25d

import (
	"strings"
	"testing"
)

func TestStructuredPanelKeepsContentAndUsesOneMeasuredPlane(t *testing.T) {
	o := ConvertOpts{Width: 128, Depth: 80, Height: 16, ContentLayout: "panel", Header: "Order service", FontSize: 22, FontFamily: "Source Sans Pro", FontWeight: "600", Rows: []string{"POST /orders", "Publishes OrderCreated", "Owner: Commerce"}, RowColors: []string{"#edf3ef"}, Cells: [][]string{{"id", "Delivery state"}, {"17", "Ready to ship"}}, CellColors: [][]string{{"#eeeeee"}}}
	o.Width, o.Depth = ContentPanelSize(o)
	c := ShapeContent("rectangle", o)
	if c.Fit.Status != "estimated-fit" || len(c.SideFits) != 0 {
		t.Fatalf("panel fit: %+v", c)
	}
	composition := ObserveContentComposition("rectangle", o)
	if composition.ExtraLines != 0 || composition.MissingLines != 0 {
		t.Fatalf("fragmented table/panel: %+v", composition)
	}
	svg := Convert2DTo25D("rectangle", o)
	for _, line := range []string{"Order service", "POST /orders", "Publishes OrderCreated", "Owner: Commerce", "Delivery state", "Ready to ship"} {
		if strings.Count(svg, ">"+line+"</text>") != 1 {
			t.Errorf("lost/duplicated text %q", line)
		}
	}
	if strings.Contains(svg, "right-content") || !strings.Contains(svg, "top-panel") {
		t.Fatal("body used a different plane")
	}
	for _, color := range []string{"#edf3ef", "#eeeeee"} {
		if !strings.Contains(svg, color) {
			t.Error("lost authored color", color)
		}
	}
	for _, e := range c.Elements {
		if e.Kind == "text" && e.FontSize < 22*.85-.01 {
			t.Errorf("silently shrunk text: %+v", e)
		}
	}
}

func TestStructuredPanelPreservesAuthoredBreaksAndReportsSmallGeometry(t *testing.T) {
	o := ConvertOpts{Width: 80, Depth: 40, Height: 16, ContentLayout: "panel", Header: "A deliberately long service heading", Rows: []string{"First explicit line\nSecond explicit line"}, FontFamily: "Source Sans Pro", FontSize: 22}
	if c := ShapeContent("rectangle", o); c.Fit.Status != "estimated-overflow" {
		t.Fatalf("small authored panel was falsely accepted: %+v", c.Fit)
	}
	o.Width, o.Depth = ContentPanelSize(o)
	if c := ShapeContent("rectangle", o); c.Fit.Status != "estimated-fit" {
		t.Fatalf("grown panel: %+v", c.Fit)
	}
	c := ObserveContentComposition("rectangle", o)
	if c.AuthoredLines != 3 || c.ExtraLines != 0 {
		t.Fatalf("explicit line breaks counted as fragmentation: %+v", c)
	}
}

func TestStructuredUnsupportedContentCannotLookCompact(t *testing.T) {
	c := ObserveContentComposition("cylinder", ConvertOpts{Width: 100, Depth: 100, Height: 52, Header: "DB", Rows: []string{"Primary", "Synchronous replication"}, FontSize: 20})
	if c == nil || c.MissingLines < 2 {
		t.Fatalf("missing body accepted: %+v", c)
	}
}
