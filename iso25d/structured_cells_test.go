package iso25d

import (
	"math"
	"strings"
	"testing"
)

func TestStructuredCellsMatchSubmittedText(t *testing.T) {
	for _, radius := range []float64{0, 6, 24} {
		o := ConvertOpts{Width: 260, Depth: 220, Height: 64, CornerRadius: radius, Header: "Order table", Label: "obsolete", Rows: []string{"Primary replica"}, Cells: [][]string{{"Column", "Type"}, {"order_id", "uuid"}, {"status"}}, CellColors: [][]string{{"#eee", "#eee"}}, FontSize: 16, FontFamily: "Source Sans Pro", FontWeight: "600"}
		svg := Convert2DTo25D("rectangle", o)
		actual := svgContent(t, svg)
		observed := ShapeContent("rectangle", o)
		if len(actual) != len(observed.Elements) {
			t.Fatalf("lost cells: %d vs %d", len(actual), len(observed.Elements))
		}
		ox, oy := PartOriginOffset("rectangle", o)
		for i, p := range actual {
			q := observed.Elements[i]
			if p.Text != q.Text || math.Hypot(p.Anchor[0]-q.Anchor[0]-ox, p.Anchor[1]-q.Anchor[1]-oy) > .04 || p.FontSize != q.FontSize {
				t.Fatalf("drawing differs from observation: %+v / %+v", p, q)
			}
		}
		if strings.Contains(svg, ">obsolete<") {
			t.Fatal("header ignored")
		}
		for _, fit := range observed.SideFits {
			if fit.Status != "empty" && fit.Status != "estimated-fit" {
				t.Fatalf("bad fit: %+v", fit)
			}
			for _, item := range fit.Items {
				if item.Element >= len(observed.Elements) || observed.Elements[item.Element].Text != item.Text {
					t.Fatal("fit index does not point at observed content")
				}
			}
		}
	}
}

func TestStructuredCellsEmptyAndTiny(t *testing.T) {
	for _, cells := range [][][]string{nil, {{}}, {{}, {"identifier_with_a_long_suffix"}}} {
		o := ConvertOpts{Width: 30, Depth: 20, Height: 10, Cells: cells, Header: "Header", FontSize: 16, FontFamily: "Source Sans Pro"}
		_ = svgContent(t, Convert2DTo25D("rectangle", o))
		for _, e := range ShapeContent("rectangle", o).Elements {
			if math.IsNaN(e.Anchor[0] + e.Anchor[1]) {
				t.Fatal("nonfinite empty-cell layout")
			}
		}
	}
}
