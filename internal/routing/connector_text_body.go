package routing

import (
	"math"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/iso25d"
)

// An upper envelope of submitted bodies and measured content, in root SVG
// coordinates. Faces remain separate; neither notches nor disconnected lobes
// are replaced by a convex hull. Swept borders include round strokes, curve
// approximation error and decimal projection error.
type ConnectorTextBodies struct {
	Interiors        geometry.ScreenRegion
	Borders          []ConnectorTextStroke
	DeferredCaptions bool
}

type ConnectorTextBodySource func() (ConnectorTextBodies, bool)

// This optional refinement spends at most this many support-line/segment
// root operations per scene. Exhaustion preserves the settled arrangement;
// it is not a proof of infeasibility. Full/global layout belongs off the
// synchronous render path. This is a work estimate, not a wall-clock SLA.
const connectorTextBodySearchBudget = 1024

func ConnectorTextInteriorHits(box geometry.ScreenRect, interiors geometry.ScreenRegion) bool {
	x, y := box.Cx(), box.Cy()
	// Submitted polygons use SVG's nonzero fill rule. An even/odd ray test
	// would erase a multiply-wound custom face and accept text inside it.
	for _, poly := range interiors {
		winding := 0
		for i, a := range poly {
			b := poly[(i+1)%len(poly)]
			cross := (b[0]-a[0])*(y-a[1]) - (b[1]-a[1])*(x-a[0])
			if a[1] <= y && b[1] > y && cross > 0 {
				winding++
			} else if a[1] > y && b[1] <= y && cross < 0 {
				winding--
			}
		}
		if winding != 0 {
			return true
		}
	}
	return false
}

func ConnectorTextBodyRegions(parts []iso25d.CompositePart, infos []scene.PartInfo) (ConnectorTextBodies, bool) {
	return connectorTextBodyRegions(parts, infos, false)
}

// ModelSceneTextBodyRegions permits model scenes whose captions are placed
// after connectors and avoid their final pills and stroke envelopes. Legacy
// callers retain the conservative contract for independently placed captions.
func ModelSceneTextBodyRegions(parts []iso25d.CompositePart, infos []scene.PartInfo) (ConnectorTextBodies, bool) {
	modelScene := false
	for _, p := range parts {
		modelScene = modelScene || p.Shape == "model"
	}
	return connectorTextBodyRegions(parts, infos, modelScene)
}

func connectorTextBodyRegions(parts []iso25d.CompositePart, infos []scene.PartInfo, deferred bool) (ConnectorTextBodies, bool) {
	out := ConnectorTextBodies{DeferredCaptions: deferred}
	if len(parts) != len(infos) {
		return out, false
	}
	tx, ty := scene.PartsScreenOrigin(infos)
	for i, p := range parts {
		o := p.Opts
		// Later screen-label placement is not part of this transaction. Unknown
		// ink/effects have no upper envelope; retain the entire prior layout.
		if (!deferred && infos[i].ScreenLabel != "") || len(o.Rows) > 0 || o.Header != "" || len(o.Cells) > 0 || o.Blur > 0 || len(o.FaceSurfaces) > 0 || o.ShadowColor != "" || o.BackglowColor != "" || o.Background != "" || o.GrainIntensity > 0 || o.PatternKind != "" {
			return ConnectorTextBodies{}, false
		}
		switch strings.ToLower(strings.TrimSpace(p.Shape)) {
		case "iso_text", "title":
			if !deferred {
				return ConnectorTextBodies{}, false
			}
		case "model", "", "box", "rectangle", "square", "cylinder", "stored_data", "queue", "circle", "person", "triprism", "hexprism", "octprism", "wedge", "custom_path", "cloud":
		default:
			return ConnectorTextBodies{}, false
		}
		body := iso25d.ShapeBody(p.Shape, o)
		content := iso25d.ShapeContent(p.Shape, o)
		if body.Envelope || content.EstimatedText {
			return ConnectorTextBodies{}, false
		}
		ox, oy := geometry.ProjectIso(p.OffWX, p.OffWY, p.OffWZ)
		add := func(points [][2]float64, radius float64, filled bool) bool {
			if len(points) < 3 || len(out.Borders)+len(points) > 16384 || math.IsNaN(radius) || math.IsInf(radius, 0) {
				return false
			}
			poly := make([][2]float64, len(points))
			for j, point := range points {
				x, y := point[0]+ox+tx, point[1]+oy+ty
				if math.IsNaN(x+y) || math.IsInf(x, 0) || math.IsInf(y, 0) {
					return false
				}
				poly[j] = [2]float64{x, y}
			}
			if filled {
				out.Interiors = append(out.Interiors, poly)
			}
			for j, a := range poly {
				out.Borders = append(out.Borders, ConnectorTextStroke{Owner: -1, A: a, B: poly[(j+1)%len(poly)], Radius: radius})
			}
			return true
		}
		stroke := math.Max(1.5, math.Max(o.StrokeWidth, math.Max(o.TopStroke.Width, math.Max(o.LeftStroke.Width, o.RightStroke.Width))))
		stroke = math.Max(stroke, o.OutlineWidth)
		if p.Shape == "model" {
			stroke = math.Max(stroke, 2)
		}
		if !infos[i].IsSubstrate {
			for _, poly := range body.Polygons {
				if !add(poly, stroke/2+body.MaxError+.03, true) {
					return ConnectorTextBodies{}, false
				}
			}
			// The custom-path renderer accents its convex silhouette, which
			// can bridge concave notches. Protect that actual ring as strokes,
			// without filling the space enclosed by the accent.
			if strings.EqualFold(strings.TrimSpace(p.Shape), "custom_path") && o.OutlineColor != "" && o.OutlineWidth > 0 {
				w, d, h := iso25d.ShapeDimensions(p.Shape, o)
				ring := (iso25d.CustomPathShapeProvider{}).Silhouette(w, d, h, o.Params)
				for j := range ring {
					ring[j][0] -= d * geometry.Cos30
					ring[j][1] -= h
				}
				if !add(ring, o.OutlineWidth/2+.03, false) {
					return ConnectorTextBodies{}, false
				}
			}
		}
		// Image viewports bound all their pixels. Bound text quads describe
		// shaped ink, including overhangs and content outside the body itself.
		for _, element := range content.Elements {
			radius := .03
			if element.Kind == "text" {
				if element.FontSize <= 0 || math.IsNaN(element.FontSize) || math.IsInf(element.FontSize, 0) {
					return ConnectorTextBodies{}, false
				}
				// ShapeContent measures the requested size; SVG emits two
				// decimals. A long line magnifies even a .005 size difference.
				// Bound that scale change about the emitted text anchor instead
				// of assuming a constant coordinate-rounding allowance suffices.
				scaleError := math.Abs(geometry.SvgCoord(element.FontSize)-element.FontSize) / element.FontSize
				extent := 0.
				for _, p := range element.Quad {
					extent = math.Max(extent, math.Max(math.Abs(p[0]-element.Anchor[0]), math.Abs(p[1]-element.Anchor[1])))
				}
				radius += scaleError * extent
			}
			if !add(element.Quad[:], radius, true) {
				return ConnectorTextBodies{}, false
			}
		}
	}
	return out, true
}

// Refine only still-blocked labels after the complete old arrangement has
// settled. Every peer retains its slot. Existing clear anchors and their
// certificates are never reinterpreted using this richer obstacle model.
func RefineConnectorTextBodies(positions []ConnectorTextPlacement, requests []ConnectorTextRequest, legacyPills []geometry.ScreenRect, obstacles []ConnectorTextObstacle, strokes []ConnectorTextStroke, source ConnectorTextBodySource) []bool {
	changed := make([]bool, len(positions))
	if source == nil || len(legacyPills) != 0 {
		return changed
	}
	needed := false
	for _, p := range positions {
		needed = needed || !p.Clear
	}
	if !needed {
		return changed
	}
	var bodies ConnectorTextBodies
	loaded := false
	remaining := connectorTextBodySearchBudget
	spend := func(req ConnectorTextRequest, boxes, strokes int) bool {
		segments := len(req.Points) - 1
		if req.Curved {
			segments = 1
		}
		// Each rectangle has four supports and each swept border at most
		// eight. Division avoids overflow for very long authored paths.
		work := 4*boxes + 8*strokes
		if segments < 1 || work > 0 && segments > remaining/work {
			return false
		}
		remaining -= work * segments
		return true
	}
	var arrows []geometry.ScreenRect
	for _, o := range obstacles {
		if o.Owner < 0 {
			arrows = append(arrows, o.Rect)
		}
	}
	for i, req := range requests {
		if positions[i].Clear {
			continue
		}
		boxes := append([]geometry.ScreenRect(nil), arrows...)
		for j, p := range positions {
			if j != i {
				boxes = append(boxes, p.Box)
			}
		}
		var other []ConnectorTextStroke
		for _, stroke := range strokes {
			if stroke.Owner != req.Index {
				other = append(other, stroke)
			}
		}
		// Body refinement cannot resolve a route/pill-only blockage. Screen
		// that cheaper problem before constructing and searching all faces.
		if !spend(req, len(boxes), len(other)) {
			return changed
		}
		x, y, clear := ConnectorTextPosition(req.Points, req.Curved, req.Block.Width, req.Block.Height, boxes, other...)
		if !clear {
			continue
		}
		if !loaded {
			var ok bool
			bodies, ok = source()
			if !ok {
				return changed
			}
			loaded = true
		}
		candidate := ConnectorTextBox(req, x, y)
		if ConnectorTextStrokeHits(candidate, bodies.Borders) || ConnectorTextInteriorHits(candidate, bodies.Interiors) {
			if !spend(req, len(boxes), len(other)+len(bodies.Borders)) {
				return changed
			}
			other = append(other, bodies.Borders...)
			x, y, clear = ConnectorTextPositionWithInteriors(req.Points, req.Curved, req.Block.Width, req.Block.Height, boxes, other, bodies.Interiors)
		}
		if clear {
			positions[i] = ConnectorTextPlacement{x, y, true, ConnectorTextBox(req, x, y)}
			changed[i] = true
		}
	}
	return changed
}
