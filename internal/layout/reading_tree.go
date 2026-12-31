package layout

import (
	model "github.com/NexusFox88/iso-topology/internal/model"
	"math"
)

// ReadingTree packs each compound from the leaves outward. Padding is
// local to a parent. The lowerer applies the world offsets exactly once.
func ReadingTree(n *model.Node, pitch float64, choice int) {
	var pack func([]*model.CompositePart, *model.Layout) (float64, float64)
	pack = func(parts []*model.CompositePart, lay *model.Layout) (float64, float64) {
		cols := []int{len(parts), 1, int(math.Ceil(math.Sqrt(float64(len(parts)))))}[choice]
		if lay != nil {
			switch lay.Mode {
			case "row":
				cols = len(parts)
			case "column":
				cols = 1
			case "grid":
				cols = min(len(parts), max(1, lay.Cols))
			}
		}
		ws, ds := make([]float64, cols), make([]float64, (len(parts)+cols-1)/cols)
		for i, p := range parts {
			if len(p.Parts) > 0 {
				w, d := pack(p.Parts, p.Layout)
				p.Layout = nil
				p.Geom = &model.Geom{W: w, D: d, H: 12}
			}
			ws[i%cols] = max(ws[i%cols], p.Geom.W)
			ds[i/cols] = max(ds[i/cols], p.Geom.D)
		}
		gap := pitch * .34
		x, y := 48., 40.
		w := x
		for i, p := range parts {
			col, row := i%cols, i/cols
			if col == 0 && row > 0 {
				x = 48
				y += ds[row-1] + gap
			}
			p.Offset = &model.WorldPoint{WX: x + (ws[col]-p.Geom.W)/2, WY: y + (ds[row]-p.Geom.D)/2}
			x += ws[col]
			w = max(w, x)
			x += gap
		}
		return w + 48, y + ds[len(ds)-1] + 88
	}
	pack(n.Parts, n.Layout)
	n.Layout = nil
}
