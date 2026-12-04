package iso25d

import (
	"math"
	"strings"
	"testing"
)

func TestStructuredRowsMatchSubmittedText(t *testing.T) {
	for _, rounded := range []bool{false, true} {
		o := ConvertOpts{Width: 168, Depth: 180, Height: 110, Label: "ignored", Header: "Order service", Rows: []string{"POST /orders", "Publishes: OrderCreated", ""}, FontFamily: "Source Sans Pro", FontSize: 16, FontWeight: "600"}
		if rounded {
			o.CornerRadius = 6
			o.FaceSplit = true
		}
		svg := Convert2DTo25D("rectangle", o)
		actual := svgContent(t, svg)
		observed := ShapeContent("rectangle", o)
		if len(observed.SideFits) != 1 || observed.SideFits[0].Face != "right" || observed.SideFits[0].Status != "estimated-fit" {
			t.Fatalf("invalid side observation: %+v", observed.SideFits)
		}
		if len(actual) != len(observed.Elements) {
			t.Fatalf("lost row text: %d vs %d", len(actual), len(observed.Elements))
		}
		ox, oy := PartOriginOffset("rectangle", o)
		for i, p := range actual {
			q := observed.Elements[i]
			if p.Text != q.Text || math.Hypot(p.Anchor[0]-q.Anchor[0]-ox, p.Anchor[1]-q.Anchor[1]-oy) > .03 || p.FontSize != q.FontSize {
				t.Fatalf("text observation drift: %+v / %+v", p, q)
			}
		}
		if !strings.Contains(svg, "Order service") || strings.Contains(svg, ">ignored<") || !strings.Contains(svg, "right-content") {
			t.Fatal("header or body rows not rendered")
		}
		o.Height = 18
		small := ShapeContent("rectangle", o)
		if small.SideFits[0].Status != "estimated-overflow" {
			t.Fatal("short body must report overflow")
		}
		_, o.Height = StructuredContentSize(o)
		if ShapeContent("rectangle", o).SideFits[0].Status != "estimated-fit" {
			t.Fatal("measured body height does not match drawing")
		}
	}
}

func TestStructuredRowsEmptyAndTransparent(t *testing.T) {
	for _, color := range []string{"#123", "none"} {
		o := ConvertOpts{Rows: []string{"", "\n", "Text"}, FontColor: color, Width: 140, Depth: 140, Height: 100}
		c := ShapeContent("rectangle", o)
		if len(c.SideFits) != 1 {
			t.Fatal("missing side fit")
		}
		if color == "none" && c.SideFits[0].Status != "empty" {
			t.Fatal("invisible text produced a content warning")
		}
		_ = Convert2DTo25D("rectangle", o)
	}
}
