package routing

import (
	"math"

	"github.com/MarkovWangRR/iso-topology/internal/geometry"
)

// An arrow is a direction marker on the terminal route's tangent billboard:
// depth varies along the terminal line and is constant across its width. Its
// Owner identifies the attachment; it does NOT exempt any body from occlusion.
// ClipRegion includes a guard and must clip the original polygon once.
type ConnectorArrowVisibility struct {
	DepthConvention string                `json:"depth_convention"`
	OwnerID         string                `json:"owner_id"`
	TerminalSegment int                   `json:"terminal_segment"`
	DepthPlane      geometry.DepthPlane   `json:"depth_plane"` // relative to ProjectionOrigin
	ClipRegion      geometry.ScreenRegion `json:"clip_region"`
	PaintBeforePart *int                  `json:"paint_before_part,omitempty"`
}

func SpatialArrowVisibility(d *ConnectorDrawing, lines []SpatialLine, surfaces []geometry.SpatialPiece) (*ConnectorArrowVisibility, string) {
	if len(d.Arrow) == 0 {
		return nil, ""
	}
	if len(d.Arrow) != 3 || d.Attachments == nil || len(lines) == 0 {
		return nil, "missing triangle attachment"
	}
	a := d.Attachments.Target
	line := lines[len(lines)-1]
	if line.Segment != len(d.Points)-2 || a.RouteSegment != line.Segment || a.RouteT != 1 ||
		a.World.Status != "known" || a.World.Convention != "producer-route-lift" || a.World.Point == nil || a.InstanceID == "" ||
		a.Point != d.Points[len(d.Points)-1] || a.Point != d.Arrow[0] {
		return nil, "unresolved terminal attachment"
	}
	w := *a.World.Point
	if w != d.Provenance.Segments[line.Segment].World[1] {
		return nil, "terminal world attachment mismatch"
	}
	dx, dy := line.B[0]-line.A[0], line.B[1]-line.A[1]
	den := dx*dx + dy*dy
	if den < .02*.02 {
		return nil, "degenerate terminal tangent"
	}
	z := geometry.DepthPlane{(line.Db - line.Da) * dx / den, (line.Db - line.Da) * dy / den, 0}
	z[2] = line.Db - z[0]*line.B[0] - z[1]*line.B[1]
	for _, v := range z {
		if !geometry.ConnectorFinite(v) {
			return nil, "non-finite arrow depth"
		}
	}
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range d.Arrow {
		if !geometry.ConnectorFinite(p[0]) || !geometry.ConnectorFinite(p[1]) {
			return nil, "non-finite arrow polygon"
		}
		x, y := p[0]-d.ProjectionOrigin[0], p[1]-d.ProjectionOrigin[1]
		x0, y0, x1, y1 = math.Min(x0, x), math.Min(y0, y), math.Max(x1, x), math.Max(y1, y)
	}
	// Do not clip on the triangle's own antialiased edge. The final polygon,
	// gradient and alpha remain exactly as submitted, with a single clip.
	const guard = 4.
	box := [][2]float64{{x0 - guard, y0 - guard}, {x1 + guard, y0 - guard}, {x1 + guard, y1 + guard}, {x0 - guard, y1 + guard}}
	region, ok := spatialVisiblePiece(geometry.SpatialPiece{Poly: box, Depth: z}, surfaces, SpatialPieceBudget)
	if !ok {
		return nil, "arrow visibility fragment budget"
	}
	return &ConnectorArrowVisibility{DepthConvention: "terminal-tangent-billboard", OwnerID: a.InstanceID, TerminalSegment: line.Segment, DepthPlane: z, ClipRegion: region}, ""
}
