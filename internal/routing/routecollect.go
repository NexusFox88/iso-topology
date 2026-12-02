package routing

// ConnectorRoute records the editable pre-clip route and the final submitted
// drawing of one composite connector in the same render pass.
//
// World holds the route's ground-plane corners (wx, wy) in the same world
// frame as the plan footprints, source→target, PRE-clip — for orthogonal
// routes these are exactly the corners serialized into the data-route
// attribute. Straight connectors record their two anchor points; bezier
// connectors record a fixed-step polyline sampled along the drawn quadratic
// (inverse-projected back to world), so the evaluator finally scores the
// curve that is actually painted.
//
// Screen holds the matching pre-clip screen-user coordinates, parallel to
// World (same length, same order).
type ConnectorRoute struct {
	Index   int          `json:"index"`   // Index into the scene's Connectors (== data-connector)
	From    string       `json:"from"`    // resolved source part id (== data-from)
	To      string       `json:"to"`      // resolved target part id (== data-to)
	Routing string       `json:"routing"` // effective kind: orthogonal | orthogonal2 | bezier | straight
	World   [][2]float64 `json:"world"`   // World (wx, wy) route, source→target, pre-clip
	Screen  [][2]float64 `json:"screen"`  // screen-user route, parallel to World
	// World3D is parallel to the pre-clip tracks above. Quadratics retain the
	// existing linear-height lifting convention; it is not a solved 3-D cable.
	World3D [][3]float64 `json:"world3d"`
	// Drawing is the submitted SVG geometry AFTER trimming, clipping and
	// coincident-path reuse, at the emitter's precision. It must not be used as
	// A replacement for the authored/editable pre-clip World track.
	Drawing *ConnectorDrawing `json:"drawing"`
}
