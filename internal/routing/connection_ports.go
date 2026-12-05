package routing

import (
	"math"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// Fixed contour ports are distinct from legacy world-face anchors. A port is
// an explicit visible attachment: fan-out and endpoint clipping must not move
// it. Its world position is the inverse projection at the instance's base Z;
// this does not assert a physical point on a 3D face. Imported model bodies
// supply surface triangles and resolve the actual foremost surface instead.
var FixedPortNames = []string{"port-left", "port-back", "port-right", "port-front"}

func HasPortBody(shape string) bool {
	switch strings.ToLower(strings.TrimSpace(shape)) {
	case "iso_text", "title", "composite":
		return false
	}
	return true
}

func FixedPortSide(name string) (string, bool) {
	if !strings.HasPrefix(name, "port-") {
		return "", false
	}
	side := strings.TrimPrefix(name, "port-")
	switch side {
	case "left", "right", "front", "back":
		return side, true
	}
	return "", false
}

func IsFixedPortRef(ref string) bool {
	_, anchor, _ := model.SplitConnectorRef(ref)
	_, ok := FixedPortSide(anchor)
	return ok
}

func PortDirection(side string) (float64, float64) {
	switch side {
	case "left":
		return -1, 0
	case "back":
		return 0, -1
	case "front":
		return 0, 1
	}
	return 1, 0
}

// contourPort intersects a line through the body reference centre with the
// polygon union, taking the furthest boundary in the requested exit direction.
// The centre may be in a concave gap. When the line misses every lobe, the
// furthest support vertex is still on the body and has a clear outward ray.
func contourPort(p scene.PartInfo, side string) (wx, wy, wz float64, ok bool) {
	// Keep mesh boundary intersection in model-local coordinates. Adding a large
	// instance translation and subtracting it again loses the bits needed by
	// narrow triangles at the silhouette.
	modelSurface := p.Body != nil && len(p.Body.SurfaceTriangles) > 0
	offset := [3]float64{p.OffWX, p.OffWY, p.OffWZ}
	if modelSurface {
		p.OffWX, p.OffWY, p.OffWZ = 0, 0, 0
	}
	r := PartBodyRegion(p, 0, 0)
	if len(r) == 0 {
		return 0, 0, 0, false
	}
	cx, cy := geometry.ProjectIso(p.OffWX+p.W/2, p.OffWY+p.D/2, p.OffWZ+p.H/2)
	dx, dy := PortDirection(side)
	sx, sy := geometry.ProjectIso(dx, dy, 0)
	best := math.Inf(-1)
	var x, y float64
	for _, poly := range r {
		for i, a := range poly {
			b := poly[(i+1)%len(poly)]
			ex, ey := b[0]-a[0], b[1]-a[1]
			den := sx*ey - sy*ex
			if math.Abs(den) < 1e-12 {
				continue
			}
			u := ((a[0]-cx)*sy - (a[1]-cy)*sx) / den
			t := ((a[0]-cx)*ey - (a[1]-cy)*ex) / den
			if u >= -1e-9 && u <= 1+1e-9 && t > best {
				best = t
				x, y = cx+t*sx, cy+t*sy
				if modelSurface {
					u = math.Max(0, math.Min(1, u))
					x, y = a[0]+u*ex, a[1]+u*ey
				}
			}
		}
	}
	if math.IsInf(best, -1) {
		for _, poly := range r {
			for _, a := range poly {
				if t := a[0]*sx + a[1]*sy; t > best {
					best = t
					x, y = a[0], a[1]
				}
			}
		}
	}
	if math.IsInf(best, -1) {
		return 0, 0, 0, false
	}
	if p.Body != nil && len(p.Body.SurfaceTriangles) > 0 {
		ox, oy := geometry.ProjectIso(p.OffWX, p.OffWY, p.OffWZ)
		point, hit := p.Body.SurfacePoint(x-ox, y-oy)
		if !hit {
			return 0, 0, 0, false
		}
		return point[0] + offset[0], point[1] + offset[1], point[2] + offset[2], true
	}
	wz = p.OffWZ
	wx, wy = geometry.IsoUnproject(x, y, wz)
	return wx, wy, wz, true
}

// ConnectionPort identifies the displayed instance, separately from its
// source part. Approximate marks a semantic envelope rather than a true body.
type ConnectionPort struct {
	Name        string  `json:"name"`
	InstanceID  string  `json:"instanceId"`
	WX          float64 `json:"wx"`
	WY          float64 `json:"wy"`
	WZ          float64 `json:"wz"`
	Approximate bool    `json:"approximate,omitempty"`
}

func InstancePorts(p scene.PartInfo) []ConnectionPort {
	out := make([]ConnectionPort, 0, 4)
	for _, name := range FixedPortNames {
		side, _ := FixedPortSide(name)
		if x, y, z, ok := contourPort(p, side); ok {
			out = append(out, ConnectionPort{Name: name, InstanceID: p.Id, WX: x, WY: y, WZ: z, Approximate: p.Body != nil && p.Body.Envelope})
		}
	}
	return out
}

func PlanPort(r geometry.PlanRect, name string) (ConnectionPort, bool) {
	side, ok := FixedPortSide(name)
	if !ok {
		return ConnectionPort{}, false
	}
	x, y := r.X+r.W/2, r.Y+r.D/2
	switch side {
	case "left":
		x = r.X
	case "right":
		x = r.X + r.W
	case "back":
		y = r.Y
	case "front":
		y = r.Y + r.D
	}
	return ConnectionPort{Name: name, InstanceID: r.Id, WX: x, WY: y}, true
}

func PlanConnectionPort(r, other geometry.PlanRect, ref string) ConnectionPort {
	if _, anchor, _ := model.SplitConnectorRef(ref); anchor != "" {
		if p, ok := PlanPort(r, anchor); ok {
			return p
		}
	}
	dx, dy := other.X+other.W/2-r.X-r.W/2, other.Y+other.D/2-r.Y-r.D/2
	name := "port-right"
	if math.Abs(dx) >= math.Abs(dy) {
		if dx < 0 {
			name = "port-left"
		}
	} else {
		name = "port-front"
		if dy < 0 {
			name = "port-back"
		}
	}
	p, _ := PlanPort(r, name)
	return p
}

// Plan ports are footprint-side midpoints. Route only the interior between
// outward leads, keeping the selected endpoints stable. Reuse the bounded
// router with the endpoint footprints also acting as interior obstacles.
func PlanFixedPortRoute(fr, to geometry.PlanRect, c *model.Connector, nodes []geometry.PlanRect, placed [][][2]float64) [][2]float64 {
	a, b := PlanConnectionPort(fr, to, c.From), PlanConnectionPort(to, fr, c.To)
	start, end := [2]float64{a.WX, a.WY}, [2]float64{b.WX, b.WY}
	if c.Routing == "straight" {
		return [][2]float64{start, end}
	}
	as, _ := FixedPortSide(a.Name)
	bs, _ := FixedPortSide(b.Name)
	ax, ay := PortDirection(as)
	bx, by := PortDirection(bs)
	s, t := [2]float64{a.WX + 24*ax, a.WY + 24*ay}, [2]float64{b.WX + 24*bx, b.WY + 24*by}
	var obstacles []geometry.PlanRect
	for _, r := range nodes {
		r.Z = 0
		obstacles = append(obstacles, r)
	}
	for i, r := range []geometry.PlanRect{fr, to} {
		r.Id = []string{"\x00port-source", "\x00port-target"}[i]
		r.Z = 0
		r.H = 100
		obstacles = append(obstacles, r)
	}
	middle := Route(RouterAnchor{ID: fr.Id, X: s[0], Y: s[1], DX: ax, DY: ay}, RouterAnchor{ID: to.Id, X: t[0], Y: t[1], DX: bx, DY: by}, obstacles, placed)
	if len(middle) < 2 {
		// Degenerate/budget fallback retains both leads; it may still report a
		// conflict, but must not change an explicit endpoint to improve a score.
		candidates := [][][2]float64{{s, {t[0], s[1]}, t}, {s, {s[0], t[1]}, t}}
		best := math.Inf(1)
		for _, m := range candidates {
			p := append([][2]float64{start}, m...)
			p = append(p, end)
			cost := RouteCost(p, fr, to, nodes, placed)
			if cost < best {
				best = cost
				middle = m
			}
		}
	}
	out := append([][2]float64{start}, middle...)
	return append(out, end)
}
