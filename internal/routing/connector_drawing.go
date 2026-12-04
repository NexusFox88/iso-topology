package routing

import (
	"math"
	"slices"
	"sort"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// ConnectorDrawing records what the SVG emitter submitted, in root SVG user
// coordinates. A quadratic has [start, control, end]; a polyline has vertices.
// These points are not all visible: Coverage describes only later opaque BODY
// FILLS at the centreline, not stroke width, dashes, text, effects, overlay
// labels, or true 3-D visibility. Paint order is observed, not certified correct.
type ConnectorDrawing struct {
	Kind             string                      `json:"kind"`
	Points           [][2]float64                `json:"points"`
	SourceRef        string                      `json:"source_ref"`
	TargetRef        string                      `json:"target_ref"`
	ResolvedSource   string                      `json:"resolved_source"`
	ResolvedTarget   string                      `json:"resolved_target"`
	ProjectionOrigin [2]float64                  `json:"projection_origin"`
	PaintBeforePart  int                         `json:"paint_before_part"`
	StrokeWidth      float64                     `json:"stroke_width"`
	Arrow            [][2]float64                `json:"arrow,omitempty"` // actual overlay polygon
	Label            *ConnectorLabel             `json:"label,omitempty"`
	Coverage         ConnectorBodyCoverage       `json:"body_coverage"`
	Editable         []ConnectorEditSpan         `json:"editable,omitempty"`
	Provenance       *ConnectorProvenance        `json:"provenance,omitempty"`
	Attachments      *ConnectorAttachments       `json:"attachments,omitempty"`
	Spatial          *ConnectorSpatialVisibility `json:"spatial,omitempty"`
}

// ConnectorLabel is the actual rounded pill rectangle and text anchor. Its
// Rect is the pill envelope, not glyph ink. Optional Typography supplies the
// measured lines for a fully bound font. Arrow/label paint in the connector
// overlay, independently of the route's PaintBeforePart.
type ConnectorLabel struct {
	Text       string               `json:"text"`
	Rect       [4]float64           `json:"rect"` // x, y, width, height
	Anchor     [2]float64           `json:"anchor"`
	Typography *ConnectorTypography `json:"typography,omitempty"`
}

// ConnectorBodyCoverage partitions every emitted segment into ordered,
// disjoint [T0,T1] spans. Empty OpaqueParts means no KNOWN opaque body fill,
// not proven pixel visibility. UnresolvedParts identifies potentially relevant
// bodies for which coverage could not be established. BoundaryError is the
// declared polygonal curve approximation plus SVG coordinate rounding.
type ConnectorBodyCoverage struct {
	Scope           string               `json:"scope"`
	BoundaryError   float64              `json:"boundary_error"`
	Spans           []ConnectorCoverSpan `json:"spans"`
	UnresolvedParts []string             `json:"unresolved_parts,omitempty"`
}

type ConnectorCoverSpan struct {
	Segment     int      `json:"segment"`
	T0          float64  `json:"t0"`
	T1          float64  `json:"t1"`
	OpaqueParts []string `json:"opaque_parts"` // actual painter order, no double counting
}

type ConnectorPaintPart struct {
	Id        string
	Region    geometry.ScreenRegion
	Uncertain bool
	Error     float64
}

func SvgPoints(pts [][2]float64) [][2]float64 {
	out := make([][2]float64, len(pts))
	for i, p := range pts {
		out[i] = [2]float64{geometry.SvgCoord(p[0]), geometry.SvgCoord(p[1])}
	}
	return out
}

// ConnectorPaintLayer is also used by SVG insertion, preventing the observer
// from maintaining a second approximation of the renderer's layer policy.
func ConnectorPaintLayer(from, to string, indexes map[string]int, substrates int, depthSort bool, infos []scene.PartInfo) int {
	fi, okF := indexes[model.ConnectorTarget(from)]
	ti, okT := indexes[model.ConnectorTarget(to)]
	if !okF || !okT {
		return substrates
	}
	if depthSort {
		return max(substrates, min(fi, ti))
	}
	layer := substrates
	if fi >= len(infos) || ti >= len(infos) {
		return layer
	}
	fr, target := infos[fi], infos[ti]
	rect := func(p scene.PartInfo) geometry.PlanRect {
		return geometry.PlanRect{X: p.OffWX, Y: p.OffWY, Z: p.OffWZ, W: p.W, D: p.D, H: p.H}
	}
	// A shared support plate lies BELOW the connector's plane, even when
	// authored as a rectangle rather than a group. Lift only the route above
	// those supports; retain the author's body order and foreground occlusion.
	for i := substrates; i < min(fi, ti); i++ {
		p := infos[i]
		if p.Shape == "rectangle" && p.OffWZ+p.H <= math.Min(fr.OffWZ, target.OffWZ)+.01 && geometry.EnclosesBoth(rect(p), rect(fr), rect(target)) {
			layer = i + 1
		}
	}
	return layer
}

func drawingSegments(d *ConnectorDrawing) []geometry.Quadratic {
	if d.Kind == "quadratic" && len(d.Points) == 3 {
		return []geometry.Quadratic{{d.Points[0], d.Points[1], d.Points[2]}}
	}
	var out []geometry.Quadratic
	for i := 1; i < len(d.Points); i++ {
		a, b := d.Points[i-1], d.Points[i]
		out = append(out, geometry.Quadratic{a, {(a[0] + b[0]) / 2, (a[1] + b[1]) / 2}, b})
	}
	return out
}

func curveBounds(q geometry.Quadratic) geometry.ScreenRect {
	r := geometry.ScreenRect{X0: q[0][0], Y0: q[0][1], X1: q[0][0], Y1: q[0][1]}
	for _, p := range q[1:] {
		r.X0, r.Y0 = math.Min(r.X0, p[0]), math.Min(r.Y0, p[1])
		r.X1, r.Y1 = math.Max(r.X1, p[0]), math.Max(r.Y1, p[1])
	}
	return r // conservative control hull for broad phase only
}

// coverageParameters intersects the actual quadratic with every polygon
// boundary. Collinear overlaps need the edge endpoints as cuts too; a tangent
// alone contributes no interval of coverage.
func coverageParameters(q geometry.Quadratic, poly [][2]float64) []float64 {
	var out []float64
	for i, a := range poly {
		b := poly[(i+1)%len(poly)]
		dx, dy := b[0]-a[0], b[1]-a[1]
		den := dx*dx + dy*dy
		if den < 1e-20 {
			continue
		}
		cross := func(x, y float64) float64 { return x*dy - y*dx }
		aa := cross(q[0][0]-2*q[1][0]+q[2][0], q[0][1]-2*q[1][1]+q[2][1])
		bb := 2 * cross(q[1][0]-q[0][0], q[1][1]-q[0][1])
		cc := cross(q[0][0]-a[0], q[0][1]-a[1])
		roots := geometry.QuadraticRoots(aa, bb, cc)
		if aa == 0 && bb == 0 && cc == 0 {
			axis := 0
			if math.Abs(dy) > math.Abs(dx) {
				axis = 1
			}
			for _, p := range [][2]float64{a, b} {
				roots = append(roots, geometry.QuadraticRoots(q[0][axis]-2*q[1][axis]+q[2][axis], 2*(q[1][axis]-q[0][axis]), q[0][axis]-p[axis])...)
			}
		}
		for _, t := range roots {
			if t <= 0 || t >= 1 {
				continue
			}
			p := q.At(t)
			u := ((p[0]-a[0])*dx + (p[1]-a[1])*dy) / den
			if u >= -1e-10 && u <= 1+1e-10 {
				out = append(out, t)
			}
		}
	}
	return out
}

// Coverage prepares polygon bounds once per observation. Bounds only reject
// impossible queries; the existing polygon predicate remains authoritative.
type coverageFace struct {
	poly   [][2]float64
	bounds geometry.OccRect
}
type coveragePart struct {
	part  ConnectorPaintPart
	faces []coverageFace
}

func (p coveragePart) contains(point [2]float64) bool {
	const epsilon = 1e-8 // Match PolygonContains boundary tolerance.
	for _, f := range p.faces {
		b := f.bounds
		if point[0] < b.X0-epsilon || point[0] > b.X1+epsilon || point[1] < b.Y0-epsilon || point[1] > b.Y1+epsilon {
			continue
		}
		if geometry.PolygonContains(point, f.poly) {
			return true
		}
	}
	return false
}

// prepareCoverage reuses immutable face bounds across candidate paths. The
// polygons and part ordering stay authoritative; no occupancy is approximated.
func prepareCoverage(parts []ConnectorPaintPart) []coveragePart {
	prepared := make([]coveragePart, len(parts))
	for i, p := range parts {
		prepared[i].part = p
		for _, poly := range p.Region {
			// Preserve Contains semantics even for degenerate caller-supplied faces.
			if len(poly) == 0 {
				continue
			}
			prepared[i].faces = append(prepared[i].faces, coverageFace{poly, geometry.RegionBounds(geometry.ScreenRegion{poly})})
		}
	}
	return prepared
}

func ObserveConnectorCoverage(d *ConnectorDrawing, parts []ConnectorPaintPart) ConnectorBodyCoverage {
	return observePreparedCoverage(d, prepareCoverage(parts))
}

func observePreparedCoverage(d *ConnectorDrawing, prepared []coveragePart) ConnectorBodyCoverage {
	out := ConnectorBodyCoverage{Scope: "opaque-body-fill-centerline", BoundaryError: .03, Spans: []ConnectorCoverSpan{}}
	prepared = prepared[min(d.PaintBeforePart, len(prepared)):]
	for _, p := range prepared {
		out.BoundaryError = math.Max(out.BoundaryError, p.part.Error+.03)
	}
	// Move the query into the unshifted projected frame used by paint regions.
	for segment, original := range drawingSegments(d) {
		q := original
		for i := range q {
			q[i][0] -= d.ProjectionOrigin[0]
			q[i][1] -= d.ProjectionOrigin[1]
		}
		ts := []float64{0, 1}
		var relevant []coveragePart
		bounds := curveBounds(q)
		for _, preparedPart := range prepared {
			p := preparedPart.part
			// Unresolved geometry currently lacks a trustworthy outer coverage
			// bound. Keep its identity, even if that conservatively overreports.
			if p.Uncertain && !slices.Contains(out.UnresolvedParts, p.Id) {
				out.UnresolvedParts = append(out.UnresolvedParts, p.Id)
			}
			hit := false
			for _, face := range preparedPart.faces {
				poly := face.poly
				if len(poly) < 3 {
					continue
				}
				pb := face.bounds
				if pb.X1 < bounds.X0 || pb.X0 > bounds.X1 || pb.Y1 < bounds.Y0 || pb.Y0 > bounds.Y1 {
					continue
				}
				hit = true
				ts = append(ts, coverageParameters(q, poly)...)
			}
			if hit {
				relevant = append(relevant, preparedPart)
			}
		}
		sort.Float64s(ts)
		for i := 1; i < len(ts); i++ {
			lo, hi := ts[i-1], ts[i]
			if hi-lo < 1e-12 {
				continue
			}
			ids := []string{}
			for _, p := range relevant {
				if p.contains(q.At((lo+hi)/2)) && !slices.Contains(ids, p.part.Id) {
					ids = append(ids, p.part.Id)
				}
			}
			n := len(out.Spans)
			if n > 0 && out.Spans[n-1].Segment == segment && slices.Equal(out.Spans[n-1].OpaqueParts, ids) {
				out.Spans[n-1].T1 = hi
			} else {
				out.Spans = append(out.Spans, ConnectorCoverSpan{segment, lo, hi, ids})
			}
		}
	}
	return out
}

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
