package render

import (
	"github.com/NexusFox88/iso-topology/internal/geometry"
	layoutpkg "github.com/NexusFox88/iso-topology/internal/layout"
	modelpkg "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/routing"
	scenepkg "github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/style"
	"github.com/NexusFox88/iso-topology/iso25d"
	"github.com/NexusFox88/iso-topology/textmetrics"
)

// PartModel describes one source part after layout resolution. Boxes and
// anchors use world units; SelectionRegions use projected world coordinates.
type PartModel struct {
	ID        string        `json:"id"`
	ParentID  string        `json:"parentId,omitempty"`
	Container bool          `json:"container"`
	X         float64       `json:"x"`
	Y         float64       `json:"y"`
	Z         float64       `json:"z,omitempty"`
	W         float64       `json:"w"`
	D         float64       `json:"d"`
	H         float64       `json:"h,omitempty"`
	Anchors   []AnchorPoint `json:"anchors,omitempty"`
	// Ports use the renderer's fixed contour-port contract. Anchors above are
	// retained for older consumers; Studio uses Ports, including instance IDs.
	Ports []routing.ConnectionPort `json:"ports"`
	// SelectionRegions are projected world polygons before canvas translation.
	// They include body and content across stack instances; never convexify the
	// union or substitute its AABB for the narrow-phase marquee hit test.
	SelectionRegions     [][][2]float64 `json:"selectionRegions"`
	SelectionApproximate bool           `json:"selectionApproximate,omitempty"`
}

// AnchorPoint is one named connection point on a part's surface.
// Name matches the anchor suffix used in connector from/to (e.g. "top",
// "left", "right", "bottom"). WX/WY/WZ are world coordinates — the full
// triple is needed so the client can apply the renderer's iso projection,
// including height. The legacy box anchors do not describe every shape's
// actual surface or the renderer's resolved connector ports.
type AnchorPoint struct {
	Name string  `json:"name"`
	WX   float64 `json:"wx"`
	WY   float64 `json:"wy"`
	WZ   float64 `json:"wz"`
}

// BuildInteractionModel returns the world-space geometry for every part in the
// document's composite scene, after layout resolution. Returns nil when the
// document has no composite scene.
//
// The caller should embed the result in the render-response JSON under the
// key "model" so Studio can read it without a separate round-trip.
func BuildInteractionModel(doc *modelpkg.Document) []PartModel {
	return BuildInteractionModelResolved(doc, nil)
}

func BuildInteractionModelResolved(doc *modelpkg.Document, plan *resolvedPlanScene) []PartModel {
	if doc == nil {
		return nil
	}
	scene := doc.Scene()
	if scene == nil {
		return nil
	}
	// Reuse resolved world geometry without routing every edge merely to
	// display handles. The resolver owns its layout copy and includes grid
	// positions, parent elevation and the slab children stand on.
	var resolved *modelpkg.Node
	var rects []geometry.PlanRect
	if plan != nil {
		resolved, rects = plan.node, plan.Rects
	} else {
		resolved, rects = layoutpkg.ResolvedPlanGeometry(scene, doc.Theme, doc.Canvas)
	}
	parents := map[string]string{}
	portBodies := map[string]bool{}
	var visit func([]*modelpkg.CompositePart, string)
	visit = func(parts []*modelpkg.CompositePart, parent string) {
		for _, p := range parts {
			if p == nil {
				continue
			}
			owner := parent
			if p.ID != "" {
				parents[p.ID] = parent
				portBodies[p.ID] = routing.HasPortBody(p.Shape)
				owner = p.ID
			}
			visit(p.Parts, owner)
		}
	}
	visit(resolved.Parts, "")
	if len(rects) == 0 {
		return nil
	}
	out := make([]PartModel, 0, len(rects))
	byID := make(map[string]int, len(rects))
	top := doc.Canvas != nil && doc.Canvas.Projection == "top"
	for _, r := range rects {
		if r.Id == "" {
			continue
		}
		pm := PartModel{
			ID:        r.Id,
			ParentID:  parents[r.Id],
			Container: r.Container,
			X:         r.X, Y: r.Y, Z: r.Z,
			W: r.W, D: r.D, H: r.H,
			Anchors:          FaceAnchors(r),
			SelectionRegions: make([][][2]float64, 0),
			Ports:            make([]routing.ConnectionPort, 0),
		}
		if top {
			// Plan nodes are rectangular footprints. Their small rounded
			// corners remain an explicitly approximate selection envelope.
			pm.SelectionRegions = [][][2]float64{{{r.X, r.Y}, {r.X + r.W, r.Y}, {r.X + r.W, r.Y + r.D}, {r.X, r.Y + r.D}}}
			pm.SelectionApproximate = true
			if eligible, known := portBodies[r.Id]; eligible || !known && routing.HasPortBody(resolved.Shape) {
				for _, name := range routing.FixedPortNames {
					port, _ := routing.PlanPort(r, name)
					pm.Ports = append(pm.Ports, port)
				}
			}
		}
		byID[r.Id] = len(out)
		out = append(out, pm)
	}
	if top {
		needsTitles := false
		for _, r := range rects {
			needsTitles = needsTitles || r.Label != "" && textmetrics.ResolveBuiltin(r.Family, r.Weight) != nil
		}
		if !needsTitles {
			return out
		}
		if plan == nil {
			plan = resolvePlanSceneGeometry(resolved, rects, doc.Canvas, true, false)
		}
		ox, oy := plan.ox, plan.oy
		content := plan.LayoutContent()
		for _, p := range content.Texts {
			i, ok := byID[p.Record.PartID]
			if !ok {
				continue
			}
			for _, r := range p.InkRects() {
				r.X0 -= ox
				r.X1 -= ox
				r.Y0 -= oy
				r.Y1 -= oy
				// SVG anchors round after canvas translation. Enclose that
				// subpixel difference in world-space selection geometry.
				r = r.Inflate(.01)
				out[i].SelectionRegions = append(out[i].SelectionRegions, [][2]float64{{r.X0, r.Y0}, {r.X1, r.Y0}, {r.X1, r.Y1}, {r.X0, r.Y1}})
			}
		}
		return out
	}
	for _, p := range scenepkg.LowerCompositeParts(resolved.Parts, 0, 0, 0, resolved.GridStep) {
		i, ok := byID[scenepkg.StackBase(p.ID)]
		if !ok {
			continue
		}
		shape, opts := style.Flatten(&modelpkg.Node{Shape: p.Shape, Appearance: p.Appearance, Geom: p.Geom, Style: p.Style, Preset: p.Preset, Role: p.Role, Label: p.Label, Icon: p.Icon, Content: p.Content}, doc.Theme)
		body := iso25d.ShapeBody(shape, opts)
		w, d, h := iso25d.ShapeDimensions(shape, opts)
		info := scenepkg.PartInfo{Id: p.ID, Shape: shape, Body: &body, W: w, D: d, H: h}
		if p.Offset != nil {
			info.OffWX, info.OffWY, info.OffWZ = p.Offset.WX, p.Offset.WY, p.Offset.WZ
		}
		out[i].SelectionRegions = append(out[i].SelectionRegions, routing.PartBodyRegion(info, 0, 0)...)
		out[i].Ports = append(out[i].Ports, routing.InstancePorts(info)...)
		text := scenepkg.PartContentRegions(p, doc.Theme, "text")
		out[i].SelectionRegions = append(out[i].SelectionRegions, text...)
		if doc.Canvas != nil && iso25d.ServiceIconOverlay(shape, doc.Canvas.IconMode) && p.Icon != "" && p.Appearance == nil {
			x, y, size := iso25d.ServiceIconBox(shape, opts, doc.Canvas.IconMode)
			dx, dy := geometry.ProjectIso(info.OffWX, info.OffWY, info.OffWZ)
			x, y = x+dx, y+dy
			region := [][2]float64{{x, y}, {x + size, y}, {x + size, y + size}, {x, y + size}}
			if doc.Canvas.IconMode == "face" {
				for k, point := range region {
					u, v := geometry.ProjectIso(point[0]-x, point[1]-y, 0)
					region[k] = [2]float64{x + size/2 + u, y + v}
				}
			}
			out[i].SelectionRegions = append(out[i].SelectionRegions, region)
		} else {
			out[i].SelectionRegions = append(out[i].SelectionRegions, scenepkg.PartContentRegions(p, doc.Theme, "icon")...)
		}
		out[i].SelectionApproximate = out[i].SelectionApproximate || body.Envelope || len(text) > 0
	}
	return out
}

// FaceAnchors returns the four cardinal face-centre anchor points for a part.
// These are the same logical positions Studio's showHandles() was computing
// from SVG polygon vertices — now computed once in world space so the browser
// doesn't need to touch the DOM at all for anchor display.
//
// Convention (matches iso projection orientation):
//
//	top    — centre of the top (roof) face: (cx, y,   z+h)   world
//	right  — centre of the right face:       (x+w, cy, z+h/2)
//	bottom — nadir (lowest visible point):   (cx, y+d, z)
//	left   — centre of the left face:         (x, cy,  z+h/2)
//
// The z term is what puts each dot on the right face: the roof handle rides
// the top at z+h, the side handles sit at mid-height, the nadir is on the
// ground at z. projectIso subtracts z, so omitting it (as the old model did)
// dropped every handle by a full node height.
func FaceAnchors(r geometry.PlanRect) []AnchorPoint {
	cx := r.X + r.W/2
	cy := r.Y + r.D/2
	return []AnchorPoint{
		{Name: "top", WX: cx, WY: r.Y, WZ: r.Z + r.H},
		{Name: "right", WX: r.X + r.W, WY: cy, WZ: r.Z + r.H/2},
		{Name: "bottom", WX: cx, WY: r.Y + r.D, WZ: r.Z},
		{Name: "left", WX: r.X, WY: cy, WZ: r.Z + r.H/2},
	}
}

// WorldDropTarget returns the id of the container that a dragged node (dragID)
// should be reparented into when dropped, based on world-space footprint
// overlap — or "" if no container qualifies (drop to scene root).
//
// Algorithm: among all containers in the model (excluding dragID and its
// subtree), find the one whose AABB overlaps the dragged node's AABB the
// most (by area). A container must overlap by at least minOverlapFrac of the
// dragged node's area to qualify, preventing accidental re-homes when a node
// merely grazes a container's edge.
//
// This replaces the pixel-based elementsFromPoint hit-test in Studio's
// containerUnder(), which failed whenever the container was smaller than the
// node or visually occluded.
func WorldDropTarget(model []PartModel, dragID string, minOverlapFrac float64) string {
	// Find the dragged node's AABB.
	var drag *PartModel
	for i := range model {
		if model[i].ID == dragID {
			drag = &model[i]
			break
		}
	}
	if drag == nil {
		return ""
	}
	dragArea := drag.W * drag.D
	if dragArea <= 0 {
		return ""
	}

	// Build a quick subtree set so we never drop a container into its own child.
	// (The server applyReparent also guards this, but we should not even try.)
	subtree := map[string]bool{dragID: true}
	for changed := true; changed; {
		changed = false
		for _, pm := range model {
			if pm.ParentID != "" && subtree[pm.ParentID] && !subtree[pm.ID] {
				subtree[pm.ID], changed = true, true
			}
		}
	}

	bestID := ""
	bestArea := 0.0
	for _, pm := range model {
		if !pm.Container || subtree[pm.ID] {
			continue
		}
		ov := OverlapArea(drag.X, drag.Y, drag.W, drag.D, pm.X, pm.Y, pm.W, pm.D)
		if ov/dragArea >= minOverlapFrac && ov > bestArea {
			bestArea = ov
			bestID = pm.ID
		}
	}
	return bestID
}

// OverlapArea returns the area of intersection of two axis-aligned rectangles.
// x,y is the min corner; w,d are the extents (all in world units).
func OverlapArea(ax, ay, aw, ad, bx, by, bw, bd float64) float64 {
	ox := geometry.Min2(ax+aw, bx+bw) - geometry.Max2(ax, bx)
	oy := geometry.Min2(ay+ad, by+bd) - geometry.Max2(ay, by)
	if ox <= 0 || oy <= 0 {
		return 0
	}
	return ox * oy
}
