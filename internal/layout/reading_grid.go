package layout

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"sort"

	model "github.com/NexusFox88/iso-topology/internal/model"
)

// ReadingGrid is a coarse arrangement of rigid lanes. Projected text and
// actual connectors are evaluated separately on a shortlist of these grids.
type ReadingGrid struct {
	cells []gridCell
	lanes []gridLane
	links []gridLink
	score float64
}
type gridCell struct{ x, y float64 }
type gridLane struct {
	start, count, cols, rows int
	strip                    bool
}
type gridLink struct{ a, b int }

func (g ReadingGrid) clone() ReadingGrid {
	g.cells = append([]gridCell(nil), g.cells...)
	return g
}

func ReadingGrids(ctx context.Context, n *model.Node) []ReadingGrid {
	var g ReadingGrid
	ids := map[string]int{}
	for i, p := range n.Parts {
		ids[p.ID] = len(g.cells)
		l := gridLane{len(g.cells), len(p.Parts), 1, 1, false}
		if l.count > 0 {
			l.cols = l.count
			if p.Layout != nil && p.Layout.Mode == "column" {
				l.cols = 1
			}
			if p.Layout != nil && p.Layout.Mode == "grid" {
				l.cols = max(1, p.Layout.Cols)
			}
			l.rows = (l.count + l.cols - 1) / l.cols
			l.strip = l.cols == l.count
		}
		g.lanes = append(g.lanes, l)
		g.cells = append(g.cells, gridCell{0, float64(i)})
		for j, q := range p.Parts {
			ids[q.ID] = len(g.cells)
			g.cells = append(g.cells, gridCell{float64(j % l.cols), float64(i + j/l.cols)})
		}
	}
	for _, c := range n.Connectors {
		a, ok := ids[model.ConnectorTarget(c.From)]
		b, ok2 := ids[model.ConnectorTarget(c.To)]
		if ok && ok2 && a != b {
			g.links = append(g.links, gridLink{a, b})
		}
	}
	var out []ReadingGrid
	// Normalize away translations before running the expensive SVG pass.
	seen := map[[32]gridCell]bool{}
	for run := 0; run < 44; run++ {
		if ctx.Err() != nil {
			return nil
		}
		rng := rand.New(rand.NewPCG(uint64(1+run), 72))
		current := g.clone()
		current.score = current.cost()
		best := current.clone()
		// Fixed search budget. All indexing is by authored order, never by name.
		for t := 0; t < 1350; t++ {
			if t%64 == 0 && ctx.Err() != nil {
				return nil
			}
			l := g.lanes[rng.IntN(len(g.lanes))]
			next := current.clone()
			if l.count > 1 && rng.IntN(3) == 0 {
				a, b := l.start+1+rng.IntN(l.count), l.start+1+rng.IntN(l.count)
				next.cells[a], next.cells[b] = next.cells[b], next.cells[a]
			} else {
				dx, dy := float64(rng.IntN(3)-1), float64(rng.IntN(3)-1)
				if rng.IntN(4) == 0 {
					dx *= 2
					dy *= 2
				}
				for j := l.start; j <= l.start+l.count; j++ {
					next.cells[j].x += dx
					next.cells[j].y += dy
				}
			}
			next.score = next.cost()
			temperature := 12 * math.Pow(.006, float64(t)/1350)
			if next.score < current.score || rng.Float64() < math.Exp((current.score-next.score)/temperature) {
				current = next
				if next.score < best.score {
					best = next.clone()
				}
			}
		}
		if best.score < 1000 {
			var key [32]gridCell
			for j, v := range best.cells {
				key[j] = gridCell{v.x - best.cells[0].x, v.y - best.cells[0].y}
			}
			if !seen[key] {
				out = append(out, best)
				seen[key] = true
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].score < out[j].score })
	return out
}

func (g ReadingGrid) cost() float64 {
	lo, hi, top, bot := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	var cost float64
	for i, l := range g.lanes {
		a := g.cells[l.start]
		for _, other := range g.lanes[:i] {
			b := g.cells[other.start]
			if b.x < a.x+float64(l.cols) && a.x < b.x+float64(other.cols) && b.y < a.y+float64(l.rows) && a.y < b.y+float64(other.rows) {
				return 10000
			}
		}
		lo = min(lo, a.x-a.y-float64(l.rows))
		hi = max(hi, a.x-a.y+float64(l.cols))
		top = min(top, a.x+a.y)
		bot = max(bot, a.x+a.y+float64(l.cols+l.rows))
	}
	w, h := hi-lo, bot-top
	for _, l := range g.lanes {
		if !l.strip {
			continue
		}
		for j := l.start + 1; j <= l.start+l.count; j++ {
			sink, in := true, false
			for _, e := range g.links {
				if e.a == j {
					sink = false
				}
				if e.b == j && e.a > l.start && e.a <= l.start+l.count {
					in = true
				}
			}
			if sink && in {
				cost += 6 * math.Abs(g.cells[j].x-(g.cells[l.start].x+float64(l.count-1)))
			}
		}
	}
	cost += 4*w + .5*h + 2*math.Abs(h-1.22*w)
	for i, e := range g.links {
		a, b := g.cells[e.a], g.cells[e.b]
		x, y := b.x-a.x, b.y-a.y
		d := math.Abs(x) + math.Abs(y)
		cost += d*2.4 + .7*d*d
		for _, lane := range g.lanes {
			if lane.count == 0 && lane.start == e.a && len(g.lanes) < len(g.cells) {
				if y <= 0 {
					cost += 24
				}
				for _, peer := range g.lanes {
					if peer.strip && e.b > peer.start && e.b <= peer.start+peer.count {
						cost += 26 * math.Abs(a.x-g.cells[peer.start].x-float64(peer.cols)/2)
					}
				}
			}
		}
		if x*y != 0 {
			cost += 1.4
		}
		if y == 0 && x < 0 {
			cost += 6
		}
		if x+y < 0 {
			cost += 1.1
		}
		for _, l := range g.lanes {
			start := l.start
			if l.count > 0 {
				start++
			}
			for j := start; j <= l.start+l.count; j++ {
				if j == e.a || j == e.b {
					continue
				}
				c := g.cells[j]
				dx, dy := c.x-a.x, c.y-a.y
				along := dx*x + dy*y
				if along > 0 && along < x*x+y*y && math.Abs(dx*y-dy*x) < .46*d {
					cost += 5
				}
			}
		}
		for _, f := range g.links[:i] {
			c, d := g.cells[f.a], g.cells[f.b]
			if (x*(c.y-a.y)-y*(c.x-a.x))*(x*(d.y-a.y)-y*(d.x-a.x)) < 0 &&
				((d.x-c.x)*(a.y-c.y)-(d.y-c.y)*(a.x-c.x))*((d.x-c.x)*(b.y-c.y)-(d.y-c.y)*(b.x-c.x)) < 0 {
				cost += 8
			}
		}
	}
	return cost
}

// ReadingSpacing reserves a separate corridor for connections to a
// group boundary. Ungrouped drawings have more room for return channels.
func ReadingSpacing(n *model.Node) (pitch, gap float64) {
	pitch = 386
	for _, part := range n.Parts {
		if len(part.Parts) == 0 {
			continue
		}
		pitch = 322
		for _, edge := range n.Connectors {
			if part.ID == model.ConnectorTarget(edge.From) || part.ID == model.ConnectorTarget(edge.To) {
				return 292, 108
			}
		}
	}
	return pitch, 0
}

// CompactReadingSpacing leaves a full port track between lane edges.
func CompactReadingSpacing(n *model.Node) (pitch, gap float64) {
	pitch, gap = ReadingSpacing(n)
	if gap > 0 {
		return 284, 60
	}
	if pitch == 386 {
		return 332, 0
	}
	return 322, 0
}

// Apply materializes only the selected document copy. Keep child coordinates
// relative to the parent so that reopening a project never applies offsets twice.
func (g ReadingGrid) Apply(n *model.Node, pitch, laneGap float64) {
	n.Layout = nil
	left, top := math.Inf(1), math.Inf(1)
	for _, v := range g.cells {
		left = min(left, v.x)
		top = min(top, v.y)
	}
	for i, l := range g.lanes {
		p := n.Parts[i]
		a := g.cells[l.start]
		x, y := (a.x-left)*pitch, (a.y-top)*(pitch+laneGap)
		if l.count == 0 {
			x += (pitch - p.Geom.W) / 2
			y += (pitch - p.Geom.D) / 2
		} else {
			p.Layout = nil
			p.Geom = &model.Geom{W: float64(l.cols)*pitch - 30, D: float64(l.rows)*pitch - 22, H: 12}
			x += 15
			y += 4
			for j, q := range p.Parts {
				b := g.cells[l.start+1+j]
				q.Offset = &model.WorldPoint{WX: (b.x-a.x)*pitch + (pitch-q.Geom.W)/2 - 15, WY: (b.y-a.y)*pitch + (pitch-q.Geom.D)/2 - 24}
			}
		}
		p.Offset = &model.WorldPoint{WX: x, WY: y}
	}
}

// ResumeReadingGrid proposes insertion sites but never translates an existing
// part, including descendants of a locked group.
func ResumeReadingGrid(n *model.Node, old *LayoutState, pitch float64, choice int) error {
	n.Layout = nil
	var restore func([]*model.CompositePart, string) error
	restore = func(parts []*model.CompositePart, parent string) error {
		var added []*model.CompositePart
		var occupied []LayoutPosition
		for _, p := range parts {
			key := layoutStateKey(parent, p.ID)
			prev, ok := old.Positions[key]
			if !ok {
				if len(p.Parts) > 0 {
					return fmt.Errorf("new lane %q needs a fresh layout preview", p.ID)
				}
				added = append(added, p)
				continue
			}
			p.Offset = &model.WorldPoint{WX: prev.X, WY: prev.Y, WZ: prev.Z}
			// Label-only edits must not silently resize and reroute saved cards.
			if old.Presentation == ReadingPresentation && len(p.Parts) == 0 && *model.CompositePartInferredCard(p) && prev.W > 0 && prev.D > 0 {
				p.Geom = &model.Geom{W: prev.W, D: prev.D, H: prev.H}
			}
			if len(p.Parts) > 0 {
				p.Layout = nil
				p.Geom = &model.Geom{W: prev.W, D: prev.D, H: prev.H}
				if err := restore(p.Parts, key); err != nil {
					return err
				}
				for _, q := range p.Parts {
					if _, exists := old.Positions[layoutStateKey(key, q.ID)]; exists {
						continue
					}
					p.Geom.W = max(p.Geom.W, q.Offset.WX+q.Geom.W+24)
					p.Geom.D = max(p.Geom.D, q.Offset.WY+q.Geom.D+54)
				}
				if prev.Locked && (p.Geom.W > prev.W || p.Geom.D > prev.D) {
					return fmt.Errorf("not enough room in locked lane %q", p.ID)
				}
			}
			occupied = append(occupied, LayoutPosition{X: prev.X, Y: prev.Y, W: p.Geom.W, D: p.Geom.D})
		}
		for _, p := range added {
			var sites []LayoutPosition
			for _, q := range occupied {
				dx, dy := pitch, pitch
				if old.Presentation == ReadingPresentation {
					// A single pitch from the centre can still be inside a wide
					// or deep lane. Keep a routing channel beyond its rim.
					dx = max(dx, (q.W+p.Geom.W)/2+max(16, pitch/4))
					dy = max(dy, (q.D+p.Geom.D)/2+max(16, pitch/4))
				}
				for _, dir := range [][2]float64{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
					s := LayoutPosition{X: q.X + q.W/2 + dx*dir[0] - p.Geom.W/2, Y: q.Y + q.D/2 + dy*dir[1] - p.Geom.D/2, W: p.Geom.W, D: p.Geom.D}
					if parent != "" && (s.X < 10 || s.Y < 10) {
						continue
					}
					valid := true
					for _, o := range occupied {
						if s.X < o.X+o.W+16 && s.X+s.W+16 > o.X && s.Y < o.Y+o.D+16 && s.Y+s.D+16 > o.Y {
							valid = false
							break
						}
					}
					if valid {
						sites = append(sites, s)
					}
				}
			}
			if len(sites) == 0 {
				return fmt.Errorf("no local space for %q without moving a neighbour", p.ID)
			}
			s := sites[choice%len(sites)]
			// Leave space beyond the last occupied column for a caption on the
			// incoming connector. Always try the regular lattice as well.
			if choice >= 4 && parent != "" {
				right := 0.
				for _, o := range occupied {
					right = max(right, o.X+o.W)
				}
				if s.X > right {
					s.X += float64(1+(choice-4)/4) * pitch * .075
				}
			}
			p.Offset = &model.WorldPoint{WX: s.X, WY: s.Y}
			occupied = append(occupied, s)
		}
		return nil
	}
	return restore(n.Parts, "")
}

const ReadingPresentation = "reading-v2"

// V1 remains replayable with its original spacing, paint and saved positions.
func IsReadingPresentation(s string) bool { return s == ReadingPresentation || s == "reading-v1" }

func ReadingPartCount(n *model.Node) int {
	var size func([]*model.CompositePart) int
	size = func(parts []*model.CompositePart) int {
		count := len(parts)
		for _, p := range parts {
			if p != nil {
				count += size(p.Parts)
			}
		}
		return count
	}
	return size(n.Parts)
}

func CheckReadingInput(n *model.Node) (bool, error) {
	if n.Shape != "composite" || len(n.Parts) == 0 || ReadingPartCount(n) > 32 || len(n.Connectors) > 48 {
		return false, fmt.Errorf("reading grid supports automatic composites up to 32 parts and 48 links")
	}
	nested := false
	var walk func([]*model.CompositePart, int) error
	walk = func(parts []*model.CompositePart, depth int) error {
		for _, p := range parts {
			if p == nil {
				return fmt.Errorf("invalid empty part")
			}
			if len(p.Parts) > 0 && !model.IsContainerShape(p.Shape) {
				return fmt.Errorf("part %q: use a group to display children", p.ID)
			}
			if p.Place != nil || p.Position != nil || p.Offset != nil || p.Appearance != nil || p.Stack != nil || p.Content != nil {
				return fmt.Errorf("part %q has manual placement or custom geometry; use ordinary design to preserve it", p.ID)
			}
			if depth >= 2 {
				nested = true
			}
			if err := walk(p.Parts, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	err := walk(n.Parts, 0)
	return nested, err
}
