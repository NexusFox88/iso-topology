package iso25d

import (
	"math"
	"testing"
)

func TestFreeTextMatchesSubmittedCoordinates(t *testing.T) {
	for _, label := range []string{"AV office Ágj", "Platform\nData services", "中文分组\nStorage"} {
		for _, family := range []string{"Source Sans Pro", "Arial"} {
			o := ConvertOpts{Label: label, FontFamily: family, FontWeight: "600", FontSize: 19}
			svg := Convert2DTo25D("iso_text", o)
			actual := svgContent(t, svg)
			obs := ShapeContent("iso_text", o)
			if len(actual) != len(obs.Elements) {
				t.Fatal("multiline caption lost")
			}
			ox, oy := PartOriginOffset("iso_text", o)
			for i, p := range actual {
				q := obs.Elements[i]
				if p.Text != q.Text || math.Hypot(p.Anchor[0]-q.Anchor[0]-ox, p.Anchor[1]-q.Anchor[1]-oy) > .02 {
					t.Fatalf("caption coordinates drift: %+v / %+v", p, q)
				}
			}
		}
	}
}
