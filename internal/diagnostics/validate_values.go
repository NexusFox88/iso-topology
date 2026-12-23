package diagnostics

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/catalog"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/routing"
)

// checkGeom flags geometry that renders degenerate or corrupts the canvas:
// non-finite (NaN/Inf) dimensions emit literal "NaN"/"+Inf" into the SVG, and
// absurd magnitudes overflow the viewBox. Shared by the node-level and part-level
// walks so a top-level shape and a nested part get the same feedback. Negative is
// a warning (zero is the legitimate "auto" case); non-finite/overflow is an error.
func checkGeom(g *model.Geom, path string, issues *[]model.Issue) {
	if g == nil {
		return
	}
	for _, d := range []struct {
		name string
		v    float64
	}{{"w", g.W}, {"d", g.D}, {"h", g.H}} {
		switch {
		case math.IsNaN(d.v) || math.IsInf(d.v, 0):
			*issues = append(*issues, model.Issue{
				Severity: model.SeverityError,
				Path:     fmt.Sprintf("%s.geom.%s", path, d.name),
				Message:  fmt.Sprintf("dimension %s must be a finite number, got %g", d.name, d.v),
			})
		case d.v < 0:
			*issues = append(*issues, model.Issue{
				Severity: model.SeverityWarning,
				Path:     fmt.Sprintf("%s.geom.%s", path, d.name),
				Message:  fmt.Sprintf("negative dimension %s=%g renders degenerate", d.name, d.v),
			})
		case d.v > model.MaxGeomDim:
			*issues = append(*issues, model.Issue{
				Severity: model.SeverityError,
				Path:     fmt.Sprintf("%s.geom.%s", path, d.name),
				Message:  fmt.Sprintf("dimension %s=%g is too large; the canvas overflows", d.name, d.v),
			})
		}
	}
	// A huge polygon side count is a render-time resource sink — flag it (the
	// renderer also hard-caps at maxPrismSides as the actual safety net).
	if g.Sides > model.MaxPrismSides {
		*issues = append(*issues, model.Issue{
			Severity: model.SeverityError,
			Path:     path + ".geom.sides",
			Message:  fmt.Sprintf("geom.sides=%d is too large (max %d); it would exhaust render resources", g.Sides, model.MaxPrismSides),
		})
	}
}

// validatePart recurses into one CompositePart's structural checks.
func validatePart(p *model.CompositePart, path string, validShapes []string, issues *[]model.Issue) {
	if p == nil {
		return
	}
	if !model.Contains(validShapes, p.Shape) {
		*issues = append(*issues, model.Issue{
			Severity: model.SeverityError,
			Path:     path + ".shape",
			Message:  fmt.Sprintf("unknown shape %q", p.Shape),
			Suggest:  model.Nearest(p.Shape, validShapes),
		})
	}
	if model.IsContainerShape(p.Shape) && len(p.Parts) == 0 {
		*issues = append(*issues, model.Issue{
			Severity: model.SeverityWarning,
			Path:     path + ".parts",
			Message:  "group has no nested parts — renders as an empty substrate",
		})
	}
	if p.Stack != nil && p.Stack.Count <= 0 {
		*issues = append(*issues, model.Issue{
			Severity: model.SeverityWarning,
			Path:     path + ".stack.count",
			Message:  "stack.count must be > 0; ignored",
		})
	}
	// Negative numbers are always a mistake (zero is the legitimate "auto"
	// case, so only < 0 is flagged). A negative dimension renders degenerate;
	// a negative gap pulls a part back over its own anchor.
	checkGeom(p.Geom, path, issues)
	// Offset coordinates feed the projection directly; a non-finite one emits a
	// literal NaN/Inf into the SVG transform — same hazard as geom, caught here.
	if o := p.Offset; o != nil {
		for _, d := range []struct {
			name string
			v    float64
		}{{"wx", o.WX}, {"wy", o.WY}, {"wz", o.WZ}} {
			if math.IsNaN(d.v) || math.IsInf(d.v, 0) {
				*issues = append(*issues, model.Issue{
					Severity: model.SeverityError,
					Path:     fmt.Sprintf("%s.offset.%s", path, d.name),
					Message:  fmt.Sprintf("offset.%s must be a finite number, got %g", d.name, d.v),
				})
			}
		}
	}
	if p.Place != nil {
		// A place block with no recognized relation means the agent used a key
		// the decoder dropped (e.g. `below:` — not a relation; use `above` /
		// `inFrontOf`). The part then silently falls back to auto-layout.
		if p.Place.RightOf == "" && p.Place.LeftOf == "" && p.Place.InFrontOf == "" &&
			p.Place.Behind == "" && p.Place.Above == "" {
			*issues = append(*issues, model.Issue{
				Severity: model.SeverityWarning,
				Path:     path + ".place",
				Message:  "place has no recognized relation (one of " + strings.Join(model.PlaceRelations, "/") + "); the part falls back to auto-layout",
			})
		}
		for _, g := range []struct {
			name string
			v    *float64
		}{{"gap", p.Place.Gap}, {"gapX", p.Place.GapX}, {"gapY", p.Place.GapY}} {
			if g.v != nil && *g.v < 0 {
				*issues = append(*issues, model.Issue{
					Severity: model.SeverityWarning,
					Path:     fmt.Sprintf("%s.place.%s", path, g.name),
					Message:  fmt.Sprintf("negative %s pulls the part back over its anchor", g.name),
				})
			}
		}
	}
	if p.Layout != nil && p.Layout.Gap != nil && *p.Layout.Gap < 0 {
		*issues = append(*issues, model.Issue{
			Severity: model.SeverityWarning,
			Path:     path + ".layout.gap",
			Message:  "negative layout gap overlaps children",
		})
	}
	// v5 — group layouts never dispatch to an external engine, so an
	// engine key here is always ignored (and typos still get a hint).
	*issues = append(*issues, layout.LayoutEngineIssues(p.Layout, path+".layout", false)...)
	for i, child := range p.Parts {
		validatePart(child, fmt.Sprintf("%s.parts[%d]", path, i), validShapes, issues)
	}
}

// checkAnchor flags a bad ".anchor" suffix on a connector endpoint. Only runs
// when the part id itself resolves (otherwise the id error already covers it),
// so the agent never gets two errors for one bad ref.
func checkAnchor(ref, path string, allIDs map[string]struct{}, issues *[]model.Issue) {
	id, suffix, explicit := model.SplitConnectorRef(ref)
	if !explicit {
		return
	}
	if _, ok := allIDs[id]; !ok {
		return
	}
	if model.Contains(model.AnchorNames, suffix) || routing.IsFixedPortRef(ref) {
		return
	}
	*issues = append(*issues, model.Issue{
		// Warning, not Error: the renderer falls back to top-mid, so a bad anchor
		// shouldn't blank the whole diagram — surface it without killing render.
		Severity: model.SeverityWarning,
		Path:     path,
		Message:  fmt.Sprintf("unknown anchor %q on %q — renders at top-mid; valid anchors: top/bottom/left/right/front/back (+ -mid), port-left/port-back/port-right/port-front", suffix, id),
		Suggest:  model.Nearest(suffix, model.AnchorNames),
	})
}

func ValidShapeList() []string {
	cap := catalog.CapabilityReport()
	set := map[string]struct{}{}
	for _, s := range cap.Shapes {
		set[s.IsoName] = struct{}{}
		for _, alias := range s.AcceptedAs {
			set[alias] = struct{}{}
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
