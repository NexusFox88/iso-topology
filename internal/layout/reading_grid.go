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
	cells    []gridCell
	lanes    []gridLane
	links    []gridLink
	score    float64
	adaptive bool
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
	return readingGrids(ctx, n, false)
}

// AutomaticGrids uses the same solver with additional lane shapes for
// unconstrained groups. Only the shortlist is submitted for rendering.
func AutomaticGrids(ctx context.Context, n *model.Node) []ReadingGrid {
	return readingGrids(ctx, n, true)
}

func readingGrids(ctx context.Context, n *model.Node, adaptive bool) []ReadingGrid {
	var g ReadingGrid
	g.adaptive = adaptive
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
	if adaptive && ctx.Err() == nil {
		if ring := g.radialBanks(); len(ring) > 0 {
			return ring
		}
	}
	if adaptive && LargeFlat(n) {
		return sweepGrids(ctx, g)
	}
	// Normalize away translations before running the expensive SVG pass.
	seen := map[[64][4]int]bool{}
	runs := 44
	if adaptive {
		runs = 112
		if len(n.Connectors) >= 10 && len(g.cells) > len(g.lanes) {
			runs = 216
		}
	}
	for run := 0; run < runs; run++ {
		if ctx.Err() != nil {
			return nil
		}
		rng := rand.New(rand.NewPCG(uint64(1+run), 72))
		current := g.clone()
		if adaptive {
			current.lanes = append([]gridLane(nil), g.lanes...)
			y := 0
			for i, l := range current.lanes {
				p := n.Parts[i]
				if (p.Layout == nil || p.Layout.Mode == "auto" || p.Layout.Mode == "") && l.count == 2 && p.Parts[0].Geom != nil && p.Parts[0].Geom.W > 1.4*p.Parts[0].Geom.D {
					l.cols, l.rows, l.strip = 1, 2, false
					current.lanes[i] = l
				}
				if (p.Layout == nil || p.Layout.Mode == "auto" || p.Layout.Mode == "") && l.count >= 4 && (run%3 != 0 || g.branched(l)) {
					l.cols = int(math.Ceil(math.Sqrt(float64(l.count) + 1)))
					if !g.branched(l) && (run+i)%4 == 0 {
						l.cols = int(math.Ceil(math.Sqrt(float64(l.count))))
					}
					l.rows = (l.count + l.cols - 1) / l.cols
					l.strip = false
					current.lanes[i] = l
				}
				current.cells[l.start] = gridCell{0, float64(y)}
				for j := 0; j < l.count; j++ {
					row := j / l.cols
					count := min(l.cols, l.count-row*l.cols)
					offset := (l.cols - count) / 2
					if (p.Layout == nil || p.Layout.Mode == "auto") && l.rows > 1 && count < l.cols {
						switch run % 5 {
						case 0:
							offset = 0
						case 1:
							offset = l.cols - count
						}
					}
					if run%4 >= 2 && l.rows > 1 && l.count%l.cols != 0 && (p.Layout == nil || p.Layout.Mode == "" || p.Layout.Mode == "auto") {
						row = l.rows - 1 - row
					}
					current.cells[l.start+1+j] = gridCell{float64(j%l.cols + offset), float64(y + row)}
				}
				y += l.rows
			}
		}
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
			key := best.Footprint()
			if !seen[key] {
				out = append(out, best)
				seen[key] = true
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].score < out[j].score })

	return out
}

// A hub with three local neighbours needs two axes. A single row
// forces a route around another card and leaves no adjacent insertion site.
func (g ReadingGrid) branched(l gridLane) bool {
	for j := l.start + 1; j <= l.start+l.count; j++ {
		count := 0
		for _, e := range g.links {
			if (e.a == j || e.b == j) && min(e.a, e.b) > l.start && max(e.a, e.b) <= l.start+l.count {
				count++
			}
		}
		if count >= 3 {
			return true
		}
	}
	return false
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
		if !l.strip || g.adaptive {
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
		if g.adaptive {
			if d == 1 {
				cost -= 4
			}
			if x*y != 0 {
				cost += 2
			}
		}
		for _, lane := range g.lanes {
			if !g.adaptive && lane.count == 0 && lane.start == e.a && len(g.lanes) < len(g.cells) {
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
					if g.adaptive {
						cost += 14
					}
				}
			}
		}
		for _, f := range g.links[:i] {
			c, d := g.cells[f.a], g.cells[f.b]
			if (x*(c.y-a.y)-y*(c.x-a.x))*(x*(d.y-a.y)-y*(d.x-a.x)) < 0 &&
				((d.x-c.x)*(a.y-c.y)-(d.y-c.y)*(a.x-c.x))*((d.x-c.x)*(b.y-c.y)-(d.y-c.y)*(b.x-c.x)) < 0 {
				cost += 8
				if g.adaptive {
					cost += 22
				}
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
			if g.adaptive && a.x == left && p.Geom.W > pitch*.65 {
				for j, other := range g.lanes {
					b := g.cells[other.start]
					if i != j && other.count > 0 && b.x == a.x+1 && a.y >= b.y && a.y < b.y+float64(other.rows) {
						x -= max(0, 80-(pitch-p.Geom.W)/2)
						break
					}
				}
			}
			if g.adaptive && a.y == top {
				// A large entry tile on the outer rim can borrow free space
				// outside the grid without displacing the first lane.
				for j, other := range g.lanes {
					b := g.cells[other.start]
					if j != i && other.count > 0 && b.y == a.y+1 && a.x >= b.x && a.x < b.x+float64(other.cols) {
						y -= max(0, 96-(pitch-p.Geom.D)/2)
						break
					}
				}
			}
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
	return ResumeReadingGridWithSizes(n, old, pitch, choice, nil)
}

// ResumeReadingGridWithSizes also tracks cards that supplied their own paint
// but left sizing to the presentation. A change in degree may otherwise
// promote an existing card and shift its ports even though its origin is fixed.
func ResumeReadingGridWithSizes(n *model.Node, old *LayoutState, pitch float64, choice int, autoSize map[*model.CompositePart]bool) error {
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
			restoreSize := *model.CompositePartInferredCard(p) || old.Presentation == AutomaticPresentation && autoSize[p]
			if ModernReading(old.Presentation) && len(p.Parts) == 0 && restoreSize && prev.W > 0 && prev.D > 0 {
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
				if ModernReading(old.Presentation) {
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
						if old.Presentation == AutomaticPresentation {
							for _, prev := range sites {
								if math.Abs(prev.X-s.X) < .01 && math.Abs(prev.Y-s.Y) < .01 {
									valid = false
									break
								}
							}
						}
						if !valid {
							continue
						}
						sites = append(sites, s)
					}
				}
			}
			if len(sites) == 0 {
				return fmt.Errorf("no local space for %q without moving a neighbour", p.ID)
			}
			if old.Presentation == AutomaticPresentation && parent != "" {
				// Fill internal holes first, then grow along the longer side.
				slab := old.Positions[parent]
				growth := func(s LayoutPosition) float64 {
					return max(0, (s.X+s.W+24)/max(1, slab.W)-1) + max(0, (s.Y+s.D+54)/max(1, slab.D)-1)
				}
				sort.SliceStable(sites, func(i, j int) bool { return growth(sites[i]) < growth(sites[j]) })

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
const AutomaticPresentation = "reading-v3"

func ModernReading(s string) bool { return s == ReadingPresentation || s == AutomaticPresentation }

// V1 remains replayable with its original spacing, paint and saved positions.
func IsReadingPresentation(s string) bool { return ModernReading(s) || s == "reading-v1" }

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
	return checkReadingInput(n, false)
}

func CheckAutomaticInput(n *model.Node) (bool, error) {
	return checkReadingInput(n, true)
}

func checkReadingInput(n *model.Node, automatic bool) (bool, error) {
	if automatic && LargeFlat(n) {
		if n.Shape != "composite" || len(n.Parts) > 64 || len(n.Connectors) > 96 {
			return false, fmt.Errorf("automatic flat layout supports up to 64 parts and 96 links")
		}
	} else if n.Shape != "composite" || len(n.Parts) == 0 || ReadingPartCount(n) > 32 || len(n.Connectors) > 48 {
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

// LocalRepairs explores a single swap or translation of a rigid lane.
// Include unused cells on partly occupied rows, without adding any nodes.
func (g ReadingGrid) LocalRepairs() []ReadingGrid {
	var out []ReadingGrid
	for _, lane := range g.lanes {
		a := g.cells[lane.start]
		for j := lane.start + 1; j <= lane.start+lane.count; j++ {
			for k := 0; k < min(64, lane.cols*lane.rows); k++ {
				pt := gridCell{a.x + float64(k%lane.cols), a.y + float64(k/lane.cols)}
				peer := 0
				for m := lane.start + 1; m <= lane.start+lane.count; m++ {
					if pt == g.cells[m] {
						peer = m
						break
					}
				}
				if peer != 0 && peer <= j {
					continue
				}
				trial := g.clone()
				if peer != 0 {
					trial.cells[peer] = g.cells[j]
				}
				trial.cells[j] = pt
				out = append(out, trial)
			}
		}
		for _, dir := range []gridCell{{0, 1}, {0, -1}, {1, 0}, {-1, 0}} {
			trial := g.clone()
			for k := lane.start; k <= lane.start+lane.count; k++ {
				trial.cells[k].x += dir.x
				trial.cells[k].y += dir.y
			}
			if trial.cost() < 1000 {
				out = append(out, trial)
			}
		}
	}
	return out
}

// Footprint identifies layouts up to translation. The grid input bound
// is shared with CheckReadingInput. Include the dimensions of partial rows.
func (g ReadingGrid) Footprint() [64][4]int {
	var key [64][4]int
	for j, v := range g.cells {
		key[j] = [4]int{int(v.x - g.cells[0].x), int(v.y - g.cells[0].y)}
	}
	for _, l := range g.lanes {
		key[l.start][2], key[l.start][3] = l.cols, l.rows
	}
	return key
}

// radialBanks reserves four independent port banks for a large flat star.
// All leaves lie on the perimeter. Keeping the inside clear avoids routing
// behind a nearer destination on the way to a more distant leaf.
func (g ReadingGrid) radialBanks() []ReadingGrid {
	n := len(g.cells)
	// Three to five docks per bank fit the available face span.
	if n < 10 || n > 21 || n != len(g.lanes) || len(g.links) != n-1 {
		return nil
	}
	degree := make([]int, n)
	for _, e := range g.links {
		degree[e.a]++
		degree[e.b]++
	}
	hub := -1
	for i, d := range degree {
		if d == n-1 {
			hub = i
		} else if d != 1 {
			return nil
		}
	}
	if hub < 0 {
		return nil
	}
	var grids []ReadingGrid
	for _, pad := range []float64{0, .5} {
		for turn := 0; turn < 2; turn++ {
			trial := g.clone()
			trial.cells[hub] = gridCell{}
			for i, k := range g.links {
				slot := k.b
				if slot == hub {
					slot = k.a
				}
				m := (len(g.links) + 3 - i%4) / 4
				x := float64((len(g.links)+3)/4+1)/2 + pad
				y := float64(i/4) - float64(m-1)/2
				for j := 0; j < (i+turn)%4; j++ {
					x, y = -y, x
				}
				trial.cells[slot] = gridCell{x, y}
			}
			grids = append(grids, trial)
		}
	}
	return grids
}
