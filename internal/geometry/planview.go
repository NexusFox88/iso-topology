package geometry

type PlanRect struct {
	// ServiceIcon retains the authored reference. Resolve the bytes only when painting.
	ServiceIcon string
	Id          string
	Label       string
	X, Y        float64 // absolute world corner
	W, D        float64
	Z, H        float64 // world z-floor + height — kept only so the evaluator can
	// tell same-floor obstacles from things stacked above/below
	Fill           string
	Stroke         string
	TextColor      string
	Container      bool
	Boundary       bool // dashed outline-only container
	Family, Weight string
	FontSize       float64
	Parent         int // planCollect index; -1 for roots
}

// PlanMid returns the midpoint of a route's middle (cross) segment in world
// coords — where a connector label sits.
func PlanMid(pts [][2]float64) (x, y float64) {
	if len(pts) < 2 {
		return 0, 0
	}
	i := len(pts) / 2
	return (pts[i-1][0] + pts[i][0]) / 2, (pts[i-1][1] + pts[i][1]) / 2
}
