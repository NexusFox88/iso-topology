package isotopo

// AnchorNames is the connector/annotation anchor vocabulary the resolver
// understands (see (*anchorResolver).world / .parse). Every side has a bare
// and a "-mid" spelling; "center" is an alias for the top-face centre. This is
// the single source for both validation (reject typos) and the capability
// contract (let the agent discover the set instead of guessing).
var AnchorNames = []string{
	"top", "top-mid", "center",
	"bottom", "bottom-mid",
	"left", "left-mid", "right", "right-mid",
	"back", "back-mid", "front", "front-mid",
	"port-left", "port-back", "port-right", "port-front",
}

// LayoutEngines is the discrete vocabulary for layout.engine — the
// single source for validation, did-you-mean suggestions and the
// capability contract (same pattern as layoutModes).
var LayoutEngines = []string{"elk", "dagre"}

// MaxPrismSides caps polygon sides at the render boundary so a fat-fingered or
// hostile geom.sides (e.g. 1e9) can't exhaust CPU/memory building a useless
// near-circle. 512 sides is already visually a smooth circle.
const MaxPrismSides = 512
