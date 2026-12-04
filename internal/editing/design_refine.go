package editing

import (
	"math"
	"net/url"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// After geometric insertion, route the scene before accepting a new object.
// A free rectangle can still cover an existing route or force a bad detour.
// Search only changed root objects; unchanged objects retain their positions.
func refineDesignInsertions(best *designCandidate, source *model.Document, previous *layout.LayoutState, width float64, evaluate func(*model.Document) (render.SceneResult, diagnostics.RenderReport)) (*designCandidate, int) {
	if previous == nil {
		return best, 0
	}
	r := best.report.Readability
	limit := 24
	if r.Occlusions+r.BodyOcclusions+r.Tunnels+r.Overlaps+r.Crossings > 0 {
		limit = 64
	}
	authored := map[string]*model.CompositePart{}
	for _, p := range source.Scene().Parts {
		if p != nil {
			authored[p.ID] = p
		}
	}
	tried := 0
	for index, p := range best.doc.Scene().Parts {
		if p == nil || p.ID == "" {
			continue
		}
		src := authored[p.ID]
		if src == nil || src.Offset != nil || src.Position != nil || src.Place != nil {
			continue
		}
		state := layout.CaptureLayoutState(best.doc.Scene())
		old, exists := previous.Positions[url.PathEscape(p.ID)]
		current := state.Positions[url.PathEscape(p.ID)]
		if exists && (old.Locked || math.Abs(current.W-old.W)+math.Abs(current.D-old.D)+math.Abs(current.H-old.H) < .01) {
			continue
		}
		origin := *p.Offset
		for _, radius := range []float64{1, 2, 3, 4, 6, 8} {
			for _, direction := range [][2]float64{{1, 0}, {0, 1}, {-1, 0}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
				if tried >= limit {
					return best, tried
				}
				trial := scene.CloneDocParts(best.doc)
				at := trial.Scene().Parts[index]
				at.Offset = &model.WorldPoint{WX: origin.WX + radius*40*direction[0], WY: origin.WY + radius*40*direction[1], WZ: origin.WZ}
				if !layout.StablePlacementClear(trial.Scene().Parts, index) {
					continue
				}
				drawn, report := evaluate(trial)
				tried++
				report.Display = diagnostics.ObserveDisplayReadability(drawn.SVG, width)
				rr := report.Readability
				before := best.report.Readability
				if rr.Occlusions > before.Occlusions || rr.BodyOcclusions > before.BodyOcclusions || rr.Tunnels > before.Tunnels || rr.Overlaps > before.Overlaps || rr.Crossings > before.Crossings {
					continue
				}
				defects := diagnostics.SceneVisualDefects(trial.Scene(), trial.Theme, trial.Canvas)
				if !defects.NoWorseThan(best.defects) {
					continue
				}
				state := layout.CaptureLayoutState(trial.Scene())
				candidate := &designCandidate{name: "stable-refined", doc: trial, scene: drawn, report: report, defects: defects, state: state, movement: layout.LayoutMovement(state, *previous)}
				if designBetter(candidate, best, width) {
					best = candidate
				}
			}
		}
	}
	return best, tried
}
