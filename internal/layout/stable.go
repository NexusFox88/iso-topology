package layout

import (
	"math"
	"net/url"
	"sort"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/iso25d"
)

// LayoutState is explicitly persisted beside source by the new design workflow.
// Positions are parent-local world coordinates, keyed by escaped stable ID path.
// It is neither hidden process state nor a serialization of authored geometry.
type LayoutState struct {
	Routes       map[string]model.RoutePreference `json:"routes,omitempty"`
	Presentation string                           `json:"presentation,omitempty"`
	Purpose      string                           `json:"purpose,omitempty"`
	DisplayWidth float64                          `json:"display_width,omitempty"`
	Version      int                              `json:"version"`
	Positions    map[string]LayoutPosition        `json:"positions"`
}
type LayoutPosition struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Z      float64 `json:"z"`
	W      float64 `json:"w"`
	D      float64 `json:"d"`
	H      float64 `json:"h"`
	Locked bool    `json:"locked,omitempty"`
}

func CaptureLayoutState(n *model.Node) LayoutState {
	state := LayoutState{Version: 1, Positions: map[string]LayoutPosition{}}
	var walk func([]*model.CompositePart, string)
	walk = func(parts []*model.CompositePart, parent string) {
		for _, p := range parts {
			if p == nil || p.ID == "" {
				continue
			}
			key := layoutStateKey(parent, p.ID)
			x, y, z := scene.PartLocalOffset(p, n.GridStep)
			w, d, h := scene.PartDimensions(p)
			state.Positions[key] = LayoutPosition{X: x, Y: y, Z: z, W: w, D: d, H: h}
			walk(p.Parts, key)
		}
	}
	walk(n.Parts, "")
	return state
}
func layoutStateKey(parent, id string) string {
	if parent == "" {
		return url.PathEscape(id)
	}
	return parent + "/" + url.PathEscape(id)
}

// StabilizeLayout restores unchanged siblings and places only new/resized
// objects around them. The caller supplies an already resolved clone. Explicit
// source placements and explicit row/column/grid rules remain authoritative.
// The finite geometric search is subsequently checked by final routing/text QA.
func StabilizeLayout(resolved, source *model.Node, previous LayoutState) {
	if previous.Version != 1 {
		return
	}
	var walk func([]*model.CompositePart, []*model.CompositePart, *model.Layout, string)
	walk = func(parts, authored []*model.CompositePart, rule *model.Layout, parent string) {
		sourceByID := map[string]*model.CompositePart{}
		for _, p := range authored {
			if p != nil {
				sourceByID[p.ID] = p
			}
		}
		for _, p := range parts {
			if p != nil {
				if src := sourceByID[p.ID]; src != nil {
					walk(p.Parts, src.Parts, src.Layout, layoutStateKey(parent, p.ID))
					if model.IsContainerShape(p.Shape) && len(p.Parts) > 0 {
						maxX, maxY := 0.0, 0.0
						for _, child := range p.Parts {
							if child != nil {
								x, y, _ := scene.PartLocalOffset(child, source.GridStep)
								w, d := scene.PartFootprint(child)
								maxX, maxY = math.Max(maxX, x+w), math.Max(maxY, y+d)
							}
						}
						w, d := LabelReservedFootprint(p, maxX+24, maxY+24, 24)
						if old, ok := previous.Positions[layoutStateKey(parent, p.ID)]; ok && finiteLayoutPosition(old) {
							w, d = math.Max(w, old.W), math.Max(d, old.D)
						}
						if p.Geom == nil {
							p.Geom = &model.Geom{}
						}
						if src.Geom == nil || src.Geom.W <= 0 {
							p.Geom.W = w
						}
						if src.Geom == nil || src.Geom.D <= 0 {
							p.Geom.D = d
						}
					}
				}
			}
		}
		if rule != nil && rule.Mode != "auto" {
			return
		}
		type item struct {
			p                        *model.CompositePart
			key                      string
			old                      LayoutPosition
			exists, fixed, unchanged bool
			hull                     [][2]float64
		}
		items := make([]item, 0, len(parts))
		for _, p := range parts {
			if p == nil || p.ID == "" {
				continue
			}
			key := layoutStateKey(parent, p.ID)
			old, exists := previous.Positions[key]
			if !finiteLayoutPosition(old) {
				exists = false
			}
			src := sourceByID[p.ID]
			fixed := src == nil || src.Offset != nil || src.Position != nil || src.Place != nil
			w, d, h := scene.PartDimensions(p)
			unchanged := exists && math.Abs(w-old.W)+math.Abs(d-old.D)+math.Abs(h-old.H) < .01
			if exists && !fixed {
				p.Offset = &model.WorldPoint{WX: old.X, WY: old.Y, WZ: old.Z}
				p.Position = nil
			}
			items = append(items, item{p, key, old, exists, fixed || exists && old.Locked, unchanged, stablePartHull(p)})
		}
		sort.SliceStable(items, func(i, j int) bool {
			rank := func(v item) int {
				if v.fixed {
					return 0
				}
				if v.unchanged {
					return 1
				}
				if v.exists {
					return 2
				}
				return 3
			}
			return rank(items[i]) < rank(items[j])
		})
		var placed []item
		for _, it := range items {
			if it.p.Offset == nil {
				it.p.Offset = &model.WorldPoint{}
			}
			pref := *it.p.Offset
			// A cold layout can put new children far outside the accepted group.
			// Start their incremental search at the existing content, not there.
			if !it.exists && !it.fixed && len(placed) > 0 {
				pref.WX, pref.WY = 0, 0
				for _, other := range placed {
					pref.WX += other.p.Offset.WX
					pref.WY += other.p.Offset.WY
				}
				pref.WX /= float64(len(placed))
				pref.WY /= float64(len(placed))
				*it.p.Offset = pref
			}
			fits := func(x, y float64) bool {
				if parent != "" && (x < 12 || y < 12) {
					return false
				}
				a := stableTranslate(it.hull, x, y, pref.WZ)
				for _, other := range placed {
					o := other.p.Offset
					if o == nil {
						continue
					}
					// Container boundaries are meaningful even where their projected
					// translucent slabs do not obscure a child. Keep both ground
					// territories and painted envelopes disjoint.
					if model.IsContainerShape(it.p.Shape) || model.IsContainerShape(other.p.Shape) {
						w, d, _ := scene.PartDimensions(it.p)
						ow, od, _ := scene.PartDimensions(other.p)
						if x < o.WX+ow+12 && x+w+12 > o.WX && y < o.WY+od+12 && y+d+12 > o.WY {
							return false
						}
					}
					if stableHullsOverlap(a, stableTranslate(other.hull, o.WX, o.WY, o.WZ), 12) {
						return false
					}
				}
				return true
			}
			// The previous accepted drawing may use a smaller gap than the new
			// insertion preference. Do not retroactively move unchanged nodes;
			// only new/resized objects must find clearance around them. The final
			// quality gate still rejects actual collisions and hidden content.
			if !it.fixed && !it.unchanged && !fits(pref.WX, pref.WY) {
				type point struct{ x, y float64 }
				candidates := []point{}
				w, d, h := scene.PartDimensions(it.p)
				gap := math.Max(32, h*.3)
				for _, other := range placed {
					o := other.p.Offset
					if o == nil {
						continue
					}
					ow, od, oh := scene.PartDimensions(other.p)
					space := math.Max(gap, oh*.3)
					candidates = append(candidates, point{o.WX + ow + space, o.WY}, point{o.WX - w - space, o.WY}, point{o.WX, o.WY + od + space}, point{o.WX, o.WY - d - space})
				}
				for radius := 1; radius <= 12; radius++ {
					step := float64(radius) * math.Max(40, (w+d)/8)
					for _, delta := range [][2]float64{{1, 0}, {0, 1}, {-1, 0}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
						candidates = append(candidates, point{pref.WX + delta[0]*step, pref.WY + delta[1]*step})
					}
				}
				best := math.Inf(1)
				for _, c := range candidates {
					distance := math.Hypot(c.x-pref.WX, c.y-pref.WY)
					if distance >= best || !fits(c.x, c.y) {
						continue
					}
					best = distance
					it.p.Offset.WX, it.p.Offset.WY = c.x, c.y
				}
			}
			placed = append(placed, it)
		}
	}
	walk(resolved.Parts, source.Parts, source.Layout, "")
}

func finiteLayoutPosition(p LayoutPosition) bool {
	for _, v := range []float64{p.X, p.Y, p.Z, p.W, p.D, p.H} {
		if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > model.MaxGeomDim {
			return false
		}
	}
	return true
}
func stablePartHull(p *model.CompositePart) [][2]float64 {
	cp := scene.CloneParts([]*model.CompositePart{p})[0]
	cp.Offset = nil
	cp.Position = nil
	var points [][2]float64
	for _, leaf := range scene.LowerCompositeParts([]*model.CompositePart{cp}, 0, 0, 0) {
		w, d, h := scene.PartDimensions(leaf)
		o := iso25d.ConvertOpts{Width: w, Depth: d, Height: h}
		if leaf.Geom != nil {
			o.Sides, o.Params, o.TopScale = leaf.Geom.Sides, leaf.Geom.Params, leaf.Geom.TopScale
		}
		x, y, z := scene.PartLocalOffset(leaf, 0)
		dx, dy := geometry.ProjectIso(x, y, z)
		for _, poly := range iso25d.ShapeBody(leaf.Shape, o).Polygons {
			for _, q := range poly {
				points = append(points, [2]float64{q[0] + dx, q[1] + dy})
			}
		}
	}
	return geometry.ConvexHull(points)
}
func stableTranslate(hull [][2]float64, x, y, z float64) [][2]float64 {
	dx, dy := geometry.ProjectIso(x, y, z)
	out := make([][2]float64, len(hull))
	for i, p := range hull {
		out[i] = [2]float64{p[0] + dx, p[1] + dy}
	}
	return out
}
func stableHullsOverlap(a, b [][2]float64, gap float64) bool {
	if len(a) < 3 || len(b) < 3 {
		return false
	}
	for _, poly := range [][][2]float64{a, b} {
		for i, p := range poly {
			q := poly[(i+1)%len(poly)]
			nx, ny := p[1]-q[1], q[0]-p[0]
			length := math.Hypot(nx, ny)
			if length < 1e-9 {
				continue
			}
			nx, ny = nx/length, ny/length
			amin, amax := projectTrackHull(a, nx, ny)
			bmin, bmax := projectTrackHull(b, nx, ny)
			if amin >= bmax+gap || bmin >= amax+gap {
				return false
			}
		}
	}
	return true
}

func LayoutMovement(current, previous LayoutState) float64 {
	total := 0.0
	ids := make([]string, 0, len(current.Positions))
	for id := range current.Positions {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		p := current.Positions[id]
		if old, ok := previous.Positions[id]; ok && finiteLayoutPosition(old) {
			total += math.Hypot(p.X-old.X, p.Y-old.Y) + math.Abs(p.Z-old.Z)
		}
	}
	return total
}

// StablePlacementClear applies the same projected clearance used during
// insertion to a proposed local refinement, preventing reopen-time drift.
func StablePlacementClear(parts []*model.CompositePart, index int) bool {
	p := parts[index]
	if p == nil || p.Offset == nil {
		return false
	}
	a := stableTranslate(stablePartHull(p), p.Offset.WX, p.Offset.WY, p.Offset.WZ)
	for i, q := range parts {
		if i == index || q == nil || q.Offset == nil {
			continue
		}
		b := stableTranslate(stablePartHull(q), q.Offset.WX, q.Offset.WY, q.Offset.WZ)
		if stableHullsOverlap(a, b, 12) {
			return false
		}
	}
	return true
}
