package editing

import (
	"math"
	"net/url"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// After geometric insertion, route the scene before accepting a new object.
// A free rectangle can still cover an existing route or force a bad detour.
// Search changed objects within their sibling scope; unchanged objects retain
// their positions. Nested trials stay inside the existing measured substrate.
func refineDesignInsertions(best *designCandidate, source *model.Document, previous *layout.LayoutState, width float64, evaluate func(*model.Document) (render.SceneResult, diagnostics.RenderReport)) (*designCandidate, int) {
	if previous == nil {
		return best, 0
	}
	r := best.report.Readability
	limit := 24
	if r.Occlusions+r.BodyOcclusions+r.Tunnels+r.Overlaps+r.Crossings > 0 {
		limit = 96
	}

	type target struct {
		path []int
		key  string
	}
	var targets []target
	var collect func([]*model.CompositePart, []*model.CompositePart, *model.Layout, []int, string)
	collect = func(parts, authored []*model.CompositePart, rule *model.Layout, path []int, parent string) {
		byID := map[string]*model.CompositePart{}
		for _, p := range authored {
			if p != nil {
				byID[p.ID] = p
			}
		}
		state := layout.CaptureLayoutState(best.doc.Scene())
		for index, p := range parts {
			if p == nil || p.ID == "" {
				continue
			}
			src := byID[p.ID]
			if src == nil {
				continue
			}
			at := append(append([]int(nil), path...), index)
			key := url.PathEscape(p.ID)
			if parent != "" {
				key = parent + "/" + key
			}
			collect(p.Parts, src.Parts, src.Layout, at, key)
			if rule != nil && rule.Mode != "auto" {
				continue
			}
			if src.Offset != nil || src.Position != nil || src.Place != nil || p.Offset == nil {
				continue
			}
			old, exists := previous.Positions[key]
			// A drag can change the measured bounds of an ancestor. Moving
			// that existing group as an insertion would displace all siblings
			// and trigger dozens of whole-scene reroutes on a single edit.
			if exists && best.scene.Routing != nil && len(p.Parts) > 0 {
				continue
			}
			current := state.Positions[key]
			if exists && (old.Locked || math.Abs(current.W-old.W)+math.Abs(current.D-old.D)+math.Abs(current.H-old.H) < .01) {
				continue
			}
			targets = append(targets, target{at, key})
		}
	}
	collect(best.doc.Scene().Parts, source.Scene().Parts, source.Scene().Layout, nil, "")
	// Share a bounded budget across the whole edit, not only the first new node.
	limit = min(96, max(limit, 8*len(targets)))
	locate := func(doc *model.Document, path []int) ([]*model.CompositePart, *model.CompositePart) {
		parts := doc.Scene().Parts
		var parent *model.CompositePart
		for _, index := range path[:len(path)-1] {
			parent = parts[index]
			parts = parent.Parts
		}
		return parts, parent
	}
	tried := 0
	for ti, target := range targets {
		parts, _ := locate(best.doc, target.path)
		index := target.path[len(target.path)-1]
		p := parts[index]
		allowance := (limit - tried) / (len(targets) - ti)
		used := 0
		origin := *p.Offset
		proposals := layout.InsertionNeighbors(parts, index, source.Scene().Connectors)
		for _, radius := range []float64{1, 2, 3, 4, 6, 8} {
			for _, direction := range [][2]float64{{1, 0}, {0, 1}, {-1, 0}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
				proposals = append(proposals, [2]float64{origin.WX + radius*40*direction[0], origin.WY + radius*40*direction[1]})
			}
		}
		for _, proposal := range proposals {
			if used >= allowance {
				break
			}
			trial := scene.CloneDocParts(best.doc)
			siblings, parent := locate(trial, target.path)
			at := siblings[index]
			at.Offset = &model.WorldPoint{WX: proposal[0], WY: proposal[1], WZ: origin.WZ}
			if parent != nil {
				w, d := scene.PartFootprint(at)
				pw, pd := scene.PartFootprint(parent)
				if at.Offset.WX < 12 || at.Offset.WY < 12 || at.Offset.WX+w > pw-24 || at.Offset.WY+d > pd-24 {
					continue
				}
			}
			if !layout.StablePlacementClear(siblings, index) {
				continue
			}
			drawn, report := evaluate(trial)
			tried++
			used++
			if len(drawn.Errors) > 0 {
				continue
			}
			space := observeDesignOutput(drawn, &report, width)
			rr := report.Readability
			before := best.report.Readability
			if rr.Occlusions > before.Occlusions || rr.BodyOcclusions > before.BodyOcclusions || rr.Tunnels > before.Tunnels || rr.Overlaps > before.Overlaps || rr.Crossings > before.Crossings {
				continue
			}
			defects := diagnostics.SceneVisualDefectsObserved(trial.Scene(), trial.Theme, trial.Canvas, &drawn)
			acceptable := true
			_, existing := previous.Positions[target.key]
			for key, severity := range defects {
				// The new object's routes have no accepted identity yet. They may
				// trade intersections while their total falls; accepted edge pairs
				// and every covered node/label retain the strict per-object gate.
				incident := func(i int) bool {
					if existing || i < 0 || i >= len(trial.Scene().Connectors) {
						return false
					}
					e := trial.Scene().Connectors[i]
					return e != nil && (strings.Split(e.From, ".")[0] == at.ID || strings.Split(e.To, ".")[0] == at.ID)
				}
				if key.Kind == "crossing" && (incident(key.Edge) || incident(key.Peer)) {
					continue
				}
				if severity > best.defects[key]+1e-9 {
					acceptable = false
					break
				}
			}
			if !acceptable {
				continue
			}
			state := layout.CaptureLayoutState(trial.Scene())
			candidate := &designCandidate{presentation: best.presentation, name: "stable-refined", doc: trial, scene: drawn, report: report, defects: defects, state: state, movement: layout.LayoutMovement(state, *previous), space: space}
			if designBetter(candidate, best, width) {
				best = candidate
			}
		}
	}
	return best, tried
}
