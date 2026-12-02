package routing

import (
	"github.com/MarkovWangRR/iso-topology/internal/geometry"
)

// ConnectorTextPlacement retains the complete baseline arrangement before
// any refinement. A previously clear label keeps its exact anchor; an improved
// blocked label must clear every other label's current position, including
// later and still-blocked labels. No improvement borrows another label's slot.
type ConnectorTextPlacement struct {
	X, Y  float64
	Clear bool
	Box   geometry.ScreenRect
}

func ConnectorTextBox(req ConnectorTextRequest, x, y float64) geometry.ScreenRect {
	left, top := geometry.SvgCoord(x-req.Block.Width/2), geometry.SvgCoord(y-req.Block.Height/2)
	return geometry.ScreenRect{X0: left, Y0: top, X1: left + geometry.SvgCoord(req.Block.Width), Y1: top + geometry.SvgCoord(req.Block.Height)}
}

func ResolveConnectorText(requests []ConnectorTextRequest, bodies, legacyPills []geometry.ScreenRect, legacyObstacles []ConnectorTextObstacle, strokes []ConnectorTextStroke) []ConnectorTextPlacement {
	if len(requests) == 0 {
		return nil
	}
	positions := make([]ConnectorTextPlacement, len(requests))
	static := append(append([]geometry.ScreenRect(nil), bodies...), legacyPills...)
	placed := append([]geometry.ScreenRect(nil), static...)
	// Reproduce the previous AABB arrangement first, including its midpoint
	// fallback. This makes the compatibility baseline a whole-scene state.
	for i, req := range requests {
		obs := append([]geometry.ScreenRect(nil), placed...)
		for _, o := range legacyObstacles {
			if o.Owner != req.Index {
				obs = append(obs, o.Rect)
			}
		}
		x, y, clear := ConnectorTextPosition(req.Points, req.Curved, req.Block.Width, req.Block.Height, obs)
		box := ConnectorTextBox(req, x, y)
		positions[i] = ConnectorTextPlacement{x, y, clear, box}
		placed = append(placed, box)
	}
	for i := range positions {
		for j := range positions {
			if i != j && geometry.Collides(positions[i].Box, []geometry.ScreenRect{positions[j].Box}) {
				positions[i].Clear = false
			}
		}
	}
	// Arrows keep their conservative box. The route-stroke boxes are replaced
	// only by envelopes that include real width, caps, joins and curve error.
	for _, o := range legacyObstacles {
		if o.Owner < 0 {
			static = append(static, o.Rect)
		}
	}
	for i, req := range requests {
		if positions[i].Clear {
			continue
		}
		obs := append([]geometry.ScreenRect(nil), static...)
		for j, p := range positions {
			if i != j {
				obs = append(obs, p.Box)
			}
		}
		var other []ConnectorTextStroke
		for _, stroke := range strokes {
			if stroke.Owner != req.Index {
				other = append(other, stroke)
			}
		}
		x, y, clear := ConnectorTextPosition(req.Points, req.Curved, req.Block.Width, req.Block.Height, obs, other...)
		if clear {
			positions[i] = ConnectorTextPlacement{x, y, true, ConnectorTextBox(req, x, y)}
		}
	}
	// Report final geometry, including formerly conservative failures that
	// were already clear at the retained midpoint. Never keep a stale claim.
	for i, req := range requests {
		// Routes do not change during this pass. Retain either the exact
		// curve-AABB baseline proof or a successful envelope-search proof.
		// A chord's error square may extend outside the true curve AABB;
		// that extra conservatism must not revoke an existing certificate.
		routeClear := positions[i].Clear
		obs := append([]geometry.ScreenRect(nil), static...)
		for j, p := range positions {
			if i != j {
				obs = append(obs, p.Box)
			}
		}
		positions[i].Clear = !geometry.Collides(positions[i].Box, obs)
		if routeClear {
			continue
		}
		for _, stroke := range strokes {
			if stroke.Owner != req.Index && ConnectorTextStrokeHits(positions[i].Box, []ConnectorTextStroke{stroke}) {
				positions[i].Clear = false
				break
			}
		}
	}
	return positions
}

// The legacy obstacles preserve clean accepted positions and their safety
// certificates. Refined placements use the tighter swept stroke envelopes.
func ConnectorTextStrokeObstacles(owner int, pts [][2]float64, curved bool, width float64) []ConnectorTextObstacle {
	var out []ConnectorTextObstacle
	add := func(p [][2]float64, q bool) {
		b := ConnectorStrokeBounds(p, q, width)
		out = append(out, ConnectorTextObstacle{owner, geometry.ScreenRect{X0: b.MinX, Y0: b.MinY, X1: b.MaxX, Y1: b.MaxY}})
	}
	if curved {
		add(pts, true)
	} else {
		for i := 1; i < len(pts); i++ {
			add(pts[i-1:i+1], false)
		}
	}
	return out
}
