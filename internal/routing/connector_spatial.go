package routing

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/iso25d"
	"github.com/NexusFox88/iso-topology/meshasset"
)

// ConnectorSpatialVisibility reports a physical depth decision separately
// from legacy painter coverage. Compositing draws each original primitive
// once, preserving gradient, dash phase, round joins and identity. ClipRegion
// describes geometric visibility; Compositing reports the actual paint policy.
// Scope covers supported opaque surfaces and solid round face borders, with
// A billboard-width stroke convention. It does not certify body/body order,
// labels, filters or alpha compositing. A fallback retains the old SVG bytes.
type ConnectorSpatialVisibility struct {
	Mode               string                    `json:"mode"` // depth | legacy
	Reason             string                    `json:"reason,omitempty"`
	SurfaceError       float64                   `json:"surface_error,omitempty"` // maximum world-space curve tessellation error
	BoundaryError      float64                   `json:"boundary_error,omitempty"`
	Spans              []ConnectorDepthSpan      `json:"spans,omitempty"`
	ClipRegion         geometry.ScreenRegion     `json:"clip_region,omitempty"`
	Penetrations       []ConnectorPenetration    `json:"penetrations,omitempty"`
	SubmittedCollision *ConnectorCollisionReport `json:"submitted_collision,omitempty"`
	Arrow              *ConnectorArrowVisibility `json:"arrow,omitempty"`
	Compositing        *ConnectorCompositing     `json:"compositing,omitempty"`
}

type ConnectorDepthSpan struct {
	Segment   int      `json:"segment"`
	T0        float64  `json:"t0"`
	T1        float64  `json:"t1"`
	Occluders []string `json:"occluders"`
}

type ConnectorPenetration struct {
	// Historical pre-clip diagnostic. Final-path intervals are separate in
	// SubmittedCollision so trimming cannot silently change this index space.
	RouteSegment int     `json:"route_segment"`
	T0           float64 `json:"t0"`
	T1           float64 `json:"t1"`
	Part         string  `json:"part"`
}

type ConnectorSpatialScene struct {
	SurfaceError float64
	Surfaces     []geometry.SpatialPiece
	Boxes        []geometry.SpatialBox
	Reason       string
}

const SpatialPieceBudget = 8192

func PrepareConnectorSpatial(parts []iso25d.CompositePart) ConnectorSpatialScene {
	out := ConnectorSpatialScene{}
	volumes := map[*meshasset.Mesh]*meshasset.Volume{}
	for i, p := range parts {
		id := p.ID
		if id == "" {
			id = fmt.Sprintf("#part:%d", i)
		}
		b := iso25d.ShapeSpatialBody(p.Shape, p.Opts)
		if b.Reason != "" {
			out.Reason = id + ": " + b.Reason
			return out
		}
		off := [3]float64{p.OffWX, p.OffWY, p.OffWZ}
		box := geometry.SpatialBox{NonSolid: b.Overlay, Id: id, Lo: off, Hi: [3]float64{off[0] + b.Size[0], off[1] + b.Size[1], off[2] + b.Size[2]}}
		if b.Model != nil {
			volume := volumes[b.Model]
			if volume == nil {
				var err error
				volume, err = meshasset.NewVolume(b.Model)
				if err != nil {
					out.Reason = id + ": " + err.Error()
					return out
				}
				volumes[b.Model] = volume
			}
			var err error
			box, err = geometry.WithModelVolume(box, volume, [3]float64(b.Model.Min), [3]float64(b.Model.Size()))
			if err != nil {
				out.Reason = id + ": " + err.Error()
				return out
			}
		}
		if b.PrismFootprint != nil {
			var err error
			box, err = geometry.WithPrismVolume(box, b.PrismFootprint)
			if err != nil {
				out.Reason = id + ": " + err.Error()
				return out
			}
		}
		if b.CylinderRadius > 0 {
			var err error
			box, err = geometry.WithCylinderVolume(box, b.CylinderRadius)
			if err != nil {
				out.Reason = id + ": " + err.Error()
				return out
			}
		}
		out.SurfaceError = math.Max(out.SurfaceError, b.SurfaceError)
		out.Boxes = append(out.Boxes, box)
		for _, face := range b.Faces {
			var points [][2]float64
			var depths []float64
			for _, w := range face.World {
				for k := range w {
					w[k] += off[k]
				}
				sx, sy := geometry.ProjectIso(w[0], w[1], w[2])
				points = append(points, [2]float64{sx, sy})
				depths = append(depths, w[0]+w[1]+w[2])
			}
			// Long sampled outlines contain collinear runs. Projection rounding
			// can make their first three points appear barely non-collinear and
			// produce an unrelated depth plane. Use the best-conditioned triangle.
			best, area := 1, 0.0
			for k := 1; k+1 < len(points); k++ {
				a, b, c := points[0], points[k], points[k+1]
				det := math.Abs((b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0]))
				if det > area {
					best, area = k, det
				}
			}
			plane, ok := geometry.PlaneThrough(points[0], points[best], points[best+1], depths[0], depths[best], depths[best+1])
			if !ok {
				out.Reason = id + ": degenerate projected face"
				return out
			}
			out.Surfaces = append(out.Surfaces, geometry.SpatialPiece{Poly: geometry.SpatialCCW(points), Depth: plane, Owner: id})
			if face.StrokeWidth > 0 {
				for j, a := range points {
					k := (j + 1) % len(points)
					pieces, ok := geometry.SpatialRibbon(a, points[k], depths[j], depths[k], face.StrokeWidth/2)
					if !ok {
						out.Reason = id + ": stroke approximation budget"
						return out
					}
					for _, s := range pieces {
						s.Owner = id
						out.Surfaces = append(out.Surfaces, s)
					}
				}
			}
		}
		for _, stroke := range b.Strokes {
			a, z := stroke.World[0], stroke.World[1]
			for k := range a {
				a[k] += off[k]
				z[k] += off[k]
			}
			ax, ay := geometry.ProjectIso(a[0], a[1], a[2])
			zx, zy := geometry.ProjectIso(z[0], z[1], z[2])
			pieces, ok := geometry.SpatialRibbon([2]float64{ax, ay}, [2]float64{zx, zy}, a[0]+a[1]+a[2], z[0]+z[1]+z[2], stroke.Width/2)
			if !ok {
				out.Reason = id + ": stroke approximation budget"
				return out
			}
			for _, piece := range pieces {
				piece.Owner = id
				out.Surfaces = append(out.Surfaces, piece)
			}
		}

	}
	return out
}

type SpatialLine struct {
	A, B    [2]float64
	Da, Db  float64
	Segment int
	T0, T1  float64
}

// Read the emitter's parameter provenance. Screen overlap cannot identify a
// World leg: distinct heights can have exactly the same projection.
func SpatialLines(r *ConnectorRoute) ([]SpatialLine, string) {
	d := r.Drawing
	segments, why := connectorWorldLines(d)
	if why != "" {
		return nil, why
	}
	var out []SpatialLine
	for si, s := range segments {
		a, b := d.Points[si], d.Points[si+1]
		if math.Hypot(b[0]-a[0], b[1]-a[1]) < .02 {
			continue
		}
		for _, point := range []*[2]float64{&a, &b} {
			point[0] -= d.ProjectionOrigin[0]
			point[1] -= d.ProjectionOrigin[1]
		}
		w, v := s.World[0], s.World[1]
		out = append(out, SpatialLine{a, b, w[0] + w[1] + w[2], v[0] + v[1] + v[2], si, 0, 1})
	}
	if len(out) == 0 {
		return nil, "empty projected route"
	}
	return out, ""
}

func SpatialVisibleRegion(lines []SpatialLine, surfaces []geometry.SpatialPiece, radius float64) (geometry.ScreenRegion, bool) {
	var out geometry.ScreenRegion
	for _, line := range lines {
		pieces, ok := geometry.SpatialRibbon(line.A, line.B, line.Da, line.Db, radius)
		if !ok {
			return nil, false
		}
		for _, piece := range pieces {
			remaining, ok := spatialVisiblePiece(piece, surfaces, SpatialPieceBudget-len(out))
			if !ok {
				return nil, false
			}
			out = append(out, remaining...)
			if len(out) > SpatialPieceBudget {
				return nil, false
			}
		}
	}
	return out, true
}

// The same surface comparison clips round line pieces and direction markers.
// Each consumer supplies its declared billboard depth field and paint guard.
func spatialVisiblePiece(piece geometry.SpatialPiece, surfaces []geometry.SpatialPiece, budget int) (geometry.ScreenRegion, bool) {
	remaining := geometry.ScreenRegion{piece.Poly}
	for _, face := range surfaces {
		if !geometry.SpatialBoundsOverlap(piece.Poly, face.Poly) {
			continue
		}
		// Equal depth remains visible, including deliberate surface contact.
		delta := geometry.DepthPlane{face.Depth[0] - piece.Depth[0], face.Depth[1] - piece.Depth[1], face.Depth[2] - piece.Depth[2] - .0001}
		cut := geometry.SpatialHalfPlane(face.Poly, delta)
		if len(cut) == 0 {
			continue
		}
		var next geometry.ScreenRegion
		for _, poly := range remaining {
			if !geometry.SpatialBoundsOverlap(poly, cut) {
				next = append(next, poly)
			} else {
				next = append(next, geometry.SpatialSubtract(poly, cut)...)
			}
			if len(next) > budget {
				return nil, false
			}
		}
		remaining = next
		if len(remaining) == 0 {
			break
		}
	}
	return remaining, len(remaining) <= budget
}

func SpatialDepthSpans(lines []SpatialLine, surfaces []geometry.SpatialPiece) []ConnectorDepthSpan {
	var out []ConnectorDepthSpan
	for _, line := range lines {
		q := geometry.Quadratic{line.A, {(line.A[0] + line.B[0]) / 2, (line.A[1] + line.B[1]) / 2}, line.B}
		cuts := []float64{0, 1}
		var faces []geometry.SpatialPiece
		for _, f := range surfaces {
			if !geometry.SpatialBoundsOverlap([][2]float64{line.A, line.B}, f.Poly) {
				continue
			}
			faces = append(faces, f)
			cuts = append(cuts, coverageParameters(q, f.Poly)...)
			da, db := f.Depth.At(line.A)-line.Da-.0001, f.Depth.At(line.B)-line.Db-.0001
			if da != db {
				t := da / (da - db)
				if t > 0 && t < 1 {
					cuts = append(cuts, t)
				}
			}
		}
		sort.Float64s(cuts)
		for j := 1; j < len(cuts); j++ {
			lo, hi := cuts[j-1], cuts[j]
			if hi-lo < 1e-9 {
				continue
			}
			t := (lo + hi) / 2
			p := q.At(t)
			dep := line.Da + t*(line.Db-line.Da)
			var ids []string
			for _, f := range faces {
				if f.Depth.At(p) > dep+.0001 && geometry.PolygonContains(p, f.Poly) {
					found := false
					for _, id := range ids {
						found = found || id == f.Owner
					}
					if !found {
						ids = append(ids, f.Owner)
					}
				}
			}
			sort.Strings(ids)
			s := ConnectorDepthSpan{line.Segment, line.T0 + lo*(line.T1-line.T0), line.T0 + hi*(line.T1-line.T0), ids}
			if len(out) > 0 {
				prev := &out[len(out)-1]
				if prev.Segment == s.Segment && math.Abs(prev.T1-s.T0) < 1e-8 && strings.Join(prev.Occluders, "\x00") == strings.Join(ids, "\x00") {
					prev.T1 = s.T1
					continue
				}
			}
			out = append(out, s)
		}
	}
	return out
}

func SpatialPenetrations(route [][3]float64, boxes []geometry.SpatialBox) []ConnectorPenetration {
	out, _ := SpatialPenetrationsChecked(route, boxes)
	return out
}

// SpatialPenetrationsChecked distinguishes a query budget/geometry failure
// from a collision-free result when real model volumes are present.
func SpatialPenetrationsChecked(route [][3]float64, boxes []geometry.SpatialBox) ([]ConnectorPenetration, error) {
	var out []ConnectorPenetration
	for j := 0; j+1 < len(route); j++ {
		a, b := route[j], route[j+1]
		for _, box := range boxes {
			if box.NonSolid {
				continue
			}
			if box.HasExactVolume() {
				ranges, err := box.ExactIntervals(a, b)
				if err != nil {
					return nil, err
				}
				for _, r := range ranges {
					out = append(out, ConnectorPenetration{j, r[0], r[1], box.Id})
				}
				continue
			}
			lo, hi := 0., 1.
			hit := true
			for k := 0; k < 3; k++ {
				d := b[k] - a[k]
				if math.Abs(d) < 1e-10 {
					if a[k] <= box.Lo[k]+1e-6 || a[k] >= box.Hi[k]-1e-6 {
						hit = false
						break
					}
					continue
				}
				u, v := (box.Lo[k]-a[k])/d, (box.Hi[k]-a[k])/d
				if u > v {
					u, v = v, u
				}
				lo = math.Max(lo, u)
				hi = math.Min(hi, v)
			}
			if hit && hi-lo > 1e-8 {
				out = append(out, ConnectorPenetration{j, lo, hi, box.Id})
			}
		}
	}
	return out, nil
}

// A clip must not coincide with the stroke's own antialiased outer edge:
// applying both coverages makes an unobstructed stroke lighter. Leave a guard
// around the subject, then subtract the exact same foreground occluders.
// Four SVG units are verified at scales 0.25, 1 and 4 in this experiment;
// A public compositor needs the display/export pixel footprint in its contract.
func SpatialStrokeClip(lines []SpatialLine, surfaces []geometry.SpatialPiece, width float64) (geometry.ScreenRegion, bool) {
	return SpatialVisibleRegion(lines, surfaces, width/2+4)
}

// Painter compositing avoids multiplying a foreground body's antialias
// coverage by a second, complementary clip. Each original primitive is drawn
// once. A whole-primitive order must satisfy every supported overlap; cycles
// and budget exhaustion retain the existing clip path. Mixed-depth bodies retain
// local clips and contribute ordering constraints before any SVG is committed.
type ConnectorCompositing struct {
	Mode            string   `json:"mode"` // painter | hybrid | clipped
	Reason          string   `json:"reason,omitempty"`
	Guard           float64  `json:"guard_svg_units"`
	LineClipOwners  []string `json:"line_clip_owners,omitempty"`
	ArrowClipOwners []string `json:"arrow_clip_owners,omitempty"`
}
