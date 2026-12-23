package routing

import (
	"math"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/typography"
	"github.com/NexusFox88/iso-topology/iso25d"
)

// ScreenLabelProtection supplements the legacy placement obstacles for the
// optional compaction pass. Unmeasured text prevents compaction; its estimated
// rectangle is not a safe claim about what the browser will paint.
type ScreenLabelProtection struct {
	ServiceDiagram bool
	Icons          map[string]string // native identity icons share the measured caption
	SurfaceLabels  map[string]bool   // explicit native surface-label preference
	ModelPrecise   bool
	ModelUncertain bool
	ModelStrokes   []ConnectorTextStroke
	ModelRects     []geometry.ScreenRect
	Rects          []geometry.ScreenRect
	Uncertain      bool
	Prepare        func(*ScreenLabelProtection)
}

type ScreenLabelPlacement struct {
	Index          int
	Block          typography.ScreenTextBlock
	Family, Weight string
	X, Y           float64
	Preferred      bool
}

func (p ScreenLabelPlacement) Rect() geometry.ScreenRect {
	// Match the pointer rectangle actually submitted by the emitter.
	x := geometry.SvgCoord((p.X + p.Block.Width/2) - p.Block.Width/2)
	y := geometry.SvgCoord(p.Y)
	return geometry.ScreenRect{X0: x, Y0: y, X1: x + geometry.SvgCoord(p.Block.Width), Y1: y + geometry.SvgCoord(p.Block.Height)}
}

func ProtectScreenLabelContent(parts []iso25d.CompositePart, infos []scene.PartInfo, protection *ScreenLabelProtection) {
	tx, ty := scene.PartsScreenOrigin(infos)
	partRects := PartScreenRects(infos)
	for index, p := range parts {
		o := p.Opts
		// These surfaces contain unmeasured text or unbounded visual effects.
		// Keep the established layout until those producers supply envelopes.
		if len(o.Rows) > 0 || o.Header != "" || o.Blur > 0 || len(o.FaceSurfaces) > 0 || o.ShadowColor != "" || o.BackglowColor != "" {
			protection.Uncertain = true
		}
		// Procedural face details and fills are clipped to their body's faces.
		// Extra stroke layers can extend outside that geometry; keep those,
		// unbounded effects and structured content on the conservative path.
		modelUnknown := len(o.Rows) > 0 || o.Header != "" || o.Blur > 0 || o.ShadowColor != "" || o.BackglowColor != ""
		for _, surface := range o.FaceSurfaces {
			modelUnknown = modelUnknown || surface != nil && len(surface.Strokes) > 0
		}
		protection.ModelUncertain = protection.ModelUncertain || modelUnknown
		content := iso25d.ShapeContent(p.Shape, o)
		protection.Uncertain = protection.Uncertain || content.EstimatedText
		// Keep an unbound-font producer's conservative envelope locally.
		// It must not turn an unrelated, text-free tray or long connector
		// into a full rectangular obstacle for every model caption.
		// Missing producer geometry still requires the global fallback.
		if content.EstimatedText {
			if index < len(partRects) {
				protection.ModelRects = append(protection.ModelRects, partRects[index])
			} else {
				protection.ModelUncertain = true
			}
		}
		ox, oy := geometry.ProjectIso(p.OffWX, p.OffWY, p.OffWZ)
		add := func(points [][2]float64, margin float64) {
			if len(points) == 0 {
				return
			}
			r := geometry.ScreenRect{X0: math.Inf(1), Y0: math.Inf(1), X1: math.Inf(-1), Y1: math.Inf(-1)}
			for _, pt := range points {
				r.X0, r.Y0 = math.Min(r.X0, pt[0]+ox+tx), math.Min(r.Y0, pt[1]+oy+ty)
				r.X1, r.Y1 = math.Max(r.X1, pt[0]+ox+tx), math.Max(r.Y1, pt[1]+oy+ty)
			}
			protection.Rects = append(protection.Rects, r.Inflate(margin))
		}
		body := iso25d.ShapeBody(p.Shape, o)
		stroke := math.Max(1.5, math.Max(o.StrokeWidth, math.Max(o.TopStroke.Width, math.Max(o.LeftStroke.Width, o.RightStroke.Width))))
		stroke = math.Max(stroke, o.OutlineWidth)
		for _, poly := range body.Polygons {
			add(poly, stroke/2+body.MaxError+.03)
		}
		for _, element := range content.Elements {
			add(element.Quad[:], .03)
			protection.ModelRects = append(protection.ModelRects, protection.Rects[len(protection.Rects)-1])
		}
	}
}

// CompactScreenLabels starts from the whole feasible placement, so improving
// an early label cannot push a later label away. Each accepted move keeps its
// side/alignment, shortens owner distance, preserves every peer's association
// margin, and clears all current labels and producer-supplied obstacles.
// Four deterministic passes bound work; no label is moved to make room for
// another. Unknown screen blocks retain the entire baseline arrangement.
func CompactScreenLabels(labels []ScreenLabelPlacement, bodies, obstacles []geometry.ScreenRect, protection ScreenLabelProtection) {
	if protection.Uncertain {
		return
	}
	eligible := false
	rects := make([]geometry.ScreenRect, len(labels))
	for i, p := range labels {
		if p.Block.Font == nil {
			return
		}
		rects[i] = p.Rect()
		_, _, _, ok := compactLabelRay(rects[i], bodies[p.Index])
		eligible = eligible || ok && !p.Preferred
	}
	if !eligible {
		return
	}
	if protection.Prepare != nil {
		protection.Prepare(&protection)
	}
	if protection.Uncertain {
		return
	}
	static := append(append([]geometry.ScreenRect(nil), obstacles...), protection.Rects...)
	// Rectangles only change at acceptance. Formatting all peer rectangles for
	// each candidate caused quadratic string allocation on large diagrams.
	all := make([]geometry.ScreenRect, len(static), len(static)+len(labels))
	copy(all, static)
	for pass := 0; pass < 4; pass++ {
		changed := false
		for i := range labels {
			p := &labels[i]
			if p.Preferred {
				continue
			}
			old, owner := rects[i], bodies[p.Index]
			start, dx, dy, ok := compactLabelRay(old, owner)
			if !ok {
				continue
			}
			all = all[:len(static)]
			for j, other := range rects {
				if j != i {
					all = append(all, other)
				}
			}
			x, y := freeTextBoxOnRay(start, dx, dy, all)
			candidate := *p
			// Keep the untouched axis before SVG rounding. Reconstructing it
			// from a rounded rect can shift a text anchor by one decimal step.
			if dx != 0 {
				candidate.X = x
			}
			if dy != 0 {
				candidate.Y = y
			}
			next := candidate.Rect()
			oldDistance, nextDistance := screenRectDistance(old, owner), screenRectDistance(next, owner)
			if nextDistance >= oldDistance-1 || geometry.Collides(next, all) {
				continue
			}
			// Staying inside the old label+owner envelope prevents growth on any
			// side of the canvas and preserves the chosen cardinal direction.
			if next.X0 < math.Min(old.X0, owner.X0)-.01 || next.Y0 < math.Min(old.Y0, owner.Y0)-.01 ||
				next.X1 > math.Max(old.X1, owner.X1)+.01 || next.Y1 > math.Max(old.Y1, owner.Y1)+.01 {
				continue
			}
			safe := true
			for j, peer := range bodies {
				if j != p.Index && screenRectDistance(next, peer)-nextDistance < screenRectDistance(old, peer)-oldDistance-.01 {
					safe = false
					break
				}
			}
			if safe {
				*p = candidate
				rects[i] = next
				changed = true
			}
		}
		if !changed {
			return
		}
	}
}

func screenRectDistance(a, b geometry.ScreenRect) float64 {
	return math.Hypot(math.Max(0, math.Max(a.X0-b.X1, b.X0-a.X1)), math.Max(0, math.Max(a.Y0-b.Y1, b.Y0-a.Y1)))
}

// Compact only the centered cardinal placements made by the fallback search.
// A clean authored/preferred hanging caption retains its exact position.
func compactLabelRay(box, owner geometry.ScreenRect) (geometry.ScreenRect, float64, float64, bool) {
	w, h := box.X1-box.X0, box.Y1-box.Y0
	x, y, dx, dy := box.X0, box.Y0, 0.0, 0.0
	switch {
	case math.Abs(box.Cx()-owner.Cx()) < .011 && box.Y0 > owner.Y1+11:
		y, dy = owner.Y1+10, 1
	case math.Abs(box.Cx()-owner.Cx()) < .011 && box.Y1 < owner.Y0-11:
		y, dy = owner.Y0-10-h, -1
	case math.Abs(box.Cy()-owner.Cy()) < .011 && box.X0 > owner.X1+11:
		x, dx = owner.X1+10, 1
	case math.Abs(box.Cy()-owner.Cy()) < .011 && box.X1 < owner.X0-11:
		x, dx = owner.X0-10-w, -1
	default:
		return box, 0, 0, false
	}
	return geometry.ScreenRect{X0: x, Y0: y, X1: x + w, Y1: y + h}, dx, dy, true
}
