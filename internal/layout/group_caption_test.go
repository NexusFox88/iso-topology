package layout_test

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/layout"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/textmetrics"
)

func TestGroupCaptionUsesRenderedTypography(t *testing.T) {
	for _, label := range []string{"Customer identity and authorization platform", "Data plane\\n持久化服务"} {
		for _, custom := range []bool{false, true} {
			src := `theme: {use: technical}
nodes:
  scene:
    shape: composite
    layout: {mode: row}
    parts:
      - id: group
        shape: group
        label: "LABEL"
        layout: {mode: row, gap: 0.2, padding: 0.2}
        parts:
          - {id: worker, shape: rectangle, label: Worker}
`
			src = strings.Replace(src, "LABEL", label, 1)
			if custom {
				src = strings.Replace(src, "label: \"", "style: {text: {size: 22, weight: '700'}}\n        label: \"", 1)
			}
			doc, err := input.ParseYAML([]byte(src))
			if err != nil {
				t.Fatal(err)
			}
			before, _ := json.Marshal(doc)
			solved := layout.ResolvedLayout(doc.Nodes["scene"], doc.Canvas)
			group := solved.Parts[0]
			text := scene.GroupCaptionText(group)
			if text.Family != "Source Sans Pro" || (!custom && *text.Size != 14) || (custom && *text.Size != 22) {
				t.Fatalf("theme typography lost: %+v", text)
			}
			block := textmetrics.LayoutFreeText(group.Label, text.Family, text.Weight, *text.Size)
			flat := scene.LowerCompositeParts(solved.Parts, 0, 0, 0)
			found := false
			for _, part := range flat {
				if part.Shape != "iso_text" {
					continue
				}
				found = true
				if part.Style.Text.Family != text.Family || part.Style.Text.Weight != text.Weight {
					t.Fatal("lowering dropped typography")
				}
				x, y := part.Offset.WX, part.Offset.WY
				if group.Offset != nil {
					x -= group.Offset.WX
					y -= group.Offset.WY
				}
				if x+block.MinX < 13.99 || x+block.MaxX > group.Geom.W-13.99 || y+block.MinY < 0 || math.Abs(y+block.MaxY-(group.Geom.D-14)) > .01 {
					t.Fatalf("caption outside substrate: x=%g,y=%g block=%+v geom=%+v", x, y, block, group.Geom)
				}
			}
			if !found {
				t.Fatal("no caption")
			}
			after, _ := json.Marshal(doc)
			if string(before) != string(after) {
				t.Fatal("layout mutated source")
			}
		}
	}
}
