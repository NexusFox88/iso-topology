package routing

import (
	"math"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/iso25d"
)

// AnchorResolver resolves a connector endpoint reference ("partID" or
// "partID.anchor") to world / screen coordinates, exit normals and fan-out
// keys. It was lifted verbatim out of injectCompositeConnectors — a family of
// read-only closures over the parts index — so the anchor subsystem is a named,
// independently testable unit instead of ~200 lines inline in an 800-line
// function. All methods are pure reads of byID / tx / ty.
type AnchorResolver struct {
	servicePorts bool
	ByID         map[string]scene.PartInfo
	Tx, Ty       float64           // parts→screen origin translation (for screen())
	ParentOf     map[string]string // nested part ID → scene-level container ID (Fix 2)
}

func NewAnchorResolver(infos []scene.PartInfo, tx, ty float64) *AnchorResolver {
	byID := make(map[string]scene.PartInfo, len(infos))
	for _, p := range infos {
		if p.Id != "" {
			byID[p.Id] = p
		}
	}
	return &AnchorResolver{ByID: byID, Tx: tx, Ty: ty, ParentOf: nil}
}

// Parse splits "partID.anchor" into (id, anchor). Bare "partID" defaults to
// "top-mid".
func (ar *AnchorResolver) Parse(ref string) (id, anchor string) {
	var explicit bool
	id, anchor, explicit = model.SplitConnectorRef(ref)
	if !explicit {
		anchor = "top-mid"
	}
	return
}

// routingCoordinate removes rounding noise from inverse projection before
// an equal-cost path is selected. Keep three extra digits beyond the projected
// grid precision. Never round the submitted outline or physical model hit.
func routingCoordinate(v float64) float64 {
	return math.Round(v*1e9) / 1e9
}

// World returns the iso-world anchor coords for ref = "partID" or
// "partID.anchor". Anchors default to the top-face centre.
func (ar *AnchorResolver) World(ref string) (wx, wy, wz float64, ok bool) {
	id, anchor := ar.Parse(ref)
	p, found := ar.ByID[id]
	if !found {
		return 0, 0, 0, false
	}
	if side, fraction, fixed := relativePort(anchor); fixed {
		wx, wy, wz, ok = contourPortAt(p, side, fraction)
		// Inverse projection can leave architecture-dependent rounding noise.
		// Keep equal-cost service corridors stable without moving legacy
		// routes or snapping a hit on a model's physical surface.
		if ok && ar.servicePorts && (p.Body == nil || len(p.Body.SurfaceTriangles) == 0) {
			wx, wy = routingCoordinate(wx), routingCoordinate(wy)
		}
		return wx, wy, wz, ok
	}
	if p.Body != nil && len(p.Body.SurfaceTriangles) > 0 {
		switch anchor {
		case "left", "left-mid":
			return contourPort(p, "left")
		case "right", "right-mid":
			return contourPort(p, "right")
		case "front", "front-mid":
			return contourPort(p, "front")
		case "back", "back-mid":
			return contourPort(p, "back")
		}
	}
	wx, wy, wz = p.OffWX+p.W/2, p.OffWY+p.D/2, p.OffWZ+p.H
	switch anchor {
	// 2.5D ground routing: side anchors sit at the face's BOTTOM edge (z=offWZ)
	// so connectors run along the ground plane and read as physical links rather
	// than bridges flying over the tops. Horizontal position stays the face mid.
	case "left-mid", "left":
		wx, wy, wz = p.OffWX, p.OffWY+p.D/2, p.OffWZ
	case "right-mid", "right":
		wx, wy, wz = p.OffWX+p.W, p.OffWY+p.D/2, p.OffWZ
	case "back-mid", "back":
		wx, wy, wz = p.OffWX+p.W/2, p.OffWY, p.OffWZ
	case "front-mid", "front":
		wx, wy, wz = p.OffWX+p.W/2, p.OffWY+p.D, p.OffWZ
	case "top-mid", "top", "center":
		if p.Body != nil && p.Body.TopAnchor != nil {
			a := *p.Body.TopAnchor
			wx, wy, wz = p.OffWX+a[0], p.OffWY+a[1], p.OffWZ+a[2]
		}
	case "bottom-mid", "bottom":
		wz = p.OffWZ
	}
	return wx, wy, wz, true
}

// Exit returns the unit outward-normal of an anchor in the iso world's (x, y)
// ground plane. top/bottom/center have no horizontal normal — caller falls
// back to the x-axis.
func (ar *AnchorResolver) Exit(ref string) (dx, dy float64) {
	_, anchor := ar.Parse(ref)
	if side, fixed := FixedPortSide(anchor); fixed {
		return PortDirection(side)
	}
	switch anchor {
	case "left-mid", "left":
		return -1, 0
	case "right-mid", "right":
		return 1, 0
	case "back-mid", "back":
		return 0, -1
	case "front-mid", "front":
		return 0, 1
	}
	return 1, 0
}

// BaseZ returns the part's ground level (world z of its bottom face) — the
// height the ground-plane router walks so connectors hug the floor and read as
// links lying on the ground, occluded by the bodies they pass behind.
func (ar *AnchorResolver) BaseZ(ref string) float64 {
	id, _ := ar.Parse(ref)
	p, found := ar.ByID[id]
	if !found {
		return 0
	}
	return p.OffWZ
}

// RefineSilhouette docks cardinal ports on the actual projected body. The
// inverse keeps the routing height fixed; this is a screen docking contract,
// not a general physical surface-port solver. Top/centre intent is retained.
func (ar *AnchorResolver) RefineSilhouette(ref string, wx, wy, z float64) (float64, float64) {
	if IsFixedPortRef(ref) {
		return wx, wy
	}
	id, anchor := ar.Parse(ref)
	p, found := ar.ByID[id]
	if !found {
		return wx, wy
	}
	// The rendered curved bodies are not their world bounding boxes. Resolve
	// cardinal ports against the actual projected union, then invert at the
	// requested routing height. Keep top/centre anchors at the author's point.
	if anchor == "left" || anchor == "left-mid" || anchor == "right" || anchor == "right-mid" ||
		anchor == "front" || anchor == "front-mid" || anchor == "back" || anchor == "back-mid" {
		switch p.Shape {
		case "circle", "cylinder", "stored_data", "queue", "person", "custom_path", "cloud":
			if x, y, ok := projectedBodyAnchor(p, wx, wy, z); ok {
				return x, y
			}
		}
	}
	// v3.2.1 — prism family: bbox face-midpoints sit OUTSIDE the inscribed
	// polygon (hexagon's left-mid is in empty canvas) or on a vertex, piling
	// arrowheads and detaching exits. Re-anchor on the base polygon along the
	// bbox-anchor direction.
	if sides := scene.PrismSidesFor(p.Shape, p.Sides); sides >= 3 && (p.Shape == "triprism" || p.Shape == "hexprism" || p.Shape == "octprism") {
		dx, dy := wx-(p.OffWX+p.W/2), wy-(p.OffWY+p.D/2)
		ax, ay := iso25d.PrismGroundAnchor(p.W, p.D, sides, dx, dy)
		return p.OffWX + ax, p.OffWY + ay
	}

	return wx, wy
}

func (ar *AnchorResolver) Screen(ref string) (float64, float64, bool) {
	wx, wy, wz, ok := ar.World(ref)
	if !ok {
		return 0, 0, false
	}
	x, y := geometry.ProjectIso(wx, wy, wz)
	return x + ar.Tx, y + ar.Ty, true
}

// SideKey normalises "id.left-mid" and "id.left" to one key so multiple
// connectors touching the same side cluster together in the fan-out accounting.
func (ar *AnchorResolver) SideKey(ref string) string {
	id, anchor := ar.Parse(ref)
	switch anchor {
	case "left", "left-mid":
		anchor = "left"
	case "right", "right-mid":
		anchor = "right"
	case "back", "back-mid":
		anchor = "back"
	case "front", "front-mid":
		anchor = "front"
	case "top", "top-mid", "center":
		anchor = "top"
	case "bottom", "bottom-mid":
		anchor = "bottom"
	}
	return id + "/" + anchor
}

// Auto resolves a bare ref (no ".anchor") to the side face FACING the other
// endpoint. v3.0 — bare refs used to pin to top-mid with a hard-coded +x exit
// normal: a target sitting to the LEFT still made the route walk +x for the
// 24-unit stub and double back, and every spoke into a hub converged on one
// point.
func (ar *AnchorResolver) Auto(ref, otherRef string) string {
	id, _, explicit := model.SplitConnectorRef(ref)
	if explicit {
		return ref
	}
	p, ok := ar.ByID[id]
	if !ok {
		return ref
	}
	oid, _ := ar.Parse(otherRef)
	o, ok2 := ar.ByID[oid]
	if !ok2 {
		return ref
	}
	dx := (o.OffWX + o.W/2) - (p.OffWX + p.W/2)
	dy := (o.OffWY + o.D/2) - (p.OffWY + p.D/2)
	if math.Abs(dx) >= math.Abs(dy) {
		if dx >= 0 {
			return ref + ".right"
		}
		return ref + ".left"
	}
	if dy >= 0 {
		return ref + ".front"
	}
	return ref + ".back"
}

// PromoteToContainer promotes a bare ref to its scene-level container ID when
// the other endpoint (otherID) is outside the same container. This is used for
// the source side of a connector to ensure the route exits the boundary cleanly
// rather than starting at the nested part's interior position and crossing
// sibling parts. Only the source is promoted, not the destination.
func (ar *AnchorResolver) PromoteToContainer(ref, otherRef string) string {
	_, _, explicit := model.SplitConnectorRef(ref)
	if ar.ParentOf == nil || explicit {
		return ref
	}
	id, _ := ar.Parse(ref)
	parentID, nested := ar.ParentOf[id]
	if !nested {
		return ref
	}
	oid, _ := ar.Parse(otherRef)
	otherParent := ar.ParentOf[oid]
	// Only promote when the other endpoint is outside the same container.
	if otherParent == parentID || oid == parentID {
		return ref
	}
	// Return parentID with the correct facing anchor.
	p, ok := ar.ByID[parentID]
	if !ok {
		return ref
	}
	o, ok2 := ar.ByID[oid]
	if !ok2 {
		return model.ConnectorRef(parentID, "")
	}
	dx := (o.OffWX + o.W/2) - (p.OffWX + p.W/2)
	dy := (o.OffWY + o.D/2) - (p.OffWY + p.D/2)
	if math.Abs(dx) >= math.Abs(dy) {
		if dx >= 0 {
			return model.ConnectorRef(parentID, "right")
		}
		return model.ConnectorRef(parentID, "left")
	}
	if dy >= 0 {
		return model.ConnectorRef(parentID, "front")
	}
	return model.ConnectorRef(parentID, "back")
}

// RiserClearance returns a lead-out long enough for the entire vertical
// transition to clear its own body in projection. The swept convex polygons
// are conservative only for choosing a stub; attachment clipping still uses
// the actual body region, including concavities.
func (ar *AnchorResolver) RiserClearance(ref string, wx, wy, dx, dy, z, floor, minimum float64) float64 {
	if z <= floor {
		return minimum
	}
	id, _ := ar.Parse(ref)
	p, ok := ar.ByID[id]
	if !ok {
		return minimum
	}
	x, y := geometry.ProjectIso(wx, wy, z)
	vx, vy := geometry.ProjectIso(dx, dy, 0)
	clearance := minimum
	for _, poly := range PartBodyRegion(p, 0, 0) {
		var swept [][2]float64
		for _, q := range poly {
			swept = append(swept, q, [2]float64{q[0], q[1] - (z - floor)})
		}
		hull := geometry.ConvexHull(swept)
		for i, a := range hull {
			b := hull[(i+1)%len(hull)]
			ex, ey := b[0]-a[0], b[1]-a[1]
			den := vx*ey - vy*ex
			if math.Abs(den) < 1e-10 {
				continue
			}
			t := ((a[0]-x)*ey - (a[1]-y)*ex) / den
			u := ((a[0]-x)*vy - (a[1]-y)*vx) / den
			if t >= 0 && u >= 0 && u <= 1 {
				clearance = math.Max(clearance, t+6)
			}
		}
	}
	return clearance
}
