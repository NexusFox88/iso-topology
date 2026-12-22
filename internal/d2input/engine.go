package d2input

// LayoutEngine selects which d2 layout engine to use.
//
//	"dagre" — fast, natural-bend polyline edges (default; what most d2 docs use)
//	"elk"   — Eclipse Layout Kernel, defaults to ORTHOGONAL right-angle edge
//	          routing with obstacle avoidance
type LayoutEngine string

const (
	LayoutDagre LayoutEngine = "dagre"
	LayoutELK   LayoutEngine = "elk"
)
