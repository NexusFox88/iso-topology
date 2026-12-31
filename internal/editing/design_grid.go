package editing

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/style"
)

// RequestReadingGrid selects the project presentation without changing source.
// Re-composition of an older layout must be requested explicitly.
func RequestReadingGrid(opts *DesignOptions) error {
	s := layout.LayoutState{Version: 1}
	if opts.Previous != nil {
		s = *opts.Previous
		if !opts.Reflow && layout.IsReadingPresentation(s.Presentation) {
			return nil
		}
		if len(s.Positions) > 0 && s.Presentation != layout.ReadingPresentation && !opts.Reflow {
			return fmt.Errorf("existing layout retained: preview the reading grid with reflow in a new directory")
		}
		if s.Presentation != "" && s.Presentation != "compact" && s.Presentation != "whole-words" && !layout.IsReadingPresentation(s.Presentation) {
			return fmt.Errorf("invalid design presentation %q", s.Presentation)
		}
	}
	s.Presentation = layout.ReadingPresentation
	opts.Previous = &s
	return nil
}

func designReadingGrid(ctx context.Context, doc *model.Document, opts DesignOptions, purpose string, width float64, evaluate func(*model.Document) (render.SceneResult, diagnostics.RenderReport)) (DesignResult, error) {
	previous := opts.Previous
	nested, err := layout.CheckReadingInput(doc.Scene())
	if err != nil {
		return DesignResult{}, err
	}
	if opts.Reflow {
		var locked []string
		for k, v := range previous.Positions {
			if v.Locked {
				locked = append(locked, k)
			}
		}
		sort.Strings(locked)
		for _, k := range locked {
			return DesignResult{}, fmt.Errorf("unlock %q before requesting full reflow", k)
		}
	}
	if len(previous.Routes) > 0 {
		return DesignResult{}, fmt.Errorf("saved manual routes require the original presentation")
	}
	if doc.Canvas != nil && doc.Canvas.Projection == "top" {
		return DesignResult{}, fmt.Errorf("use an isometric source for reading layout")
	}
	// Give a plain, unthemed scene measurable surfaces. Resolve only
	// on a private copy so the project continues to carry the original source.
	if doc.Theme == nil {
		doc = scene.CloneDocParts(doc)
		doc.Theme = &model.Theme{Use: "clean-light"}
		if doc.Canvas != nil {
			canvas := *doc.Canvas
			doc.Canvas = &canvas
		}
		style.ResolveThemeUse(doc)
		if previous.Presentation == layout.ReadingPresentation {
			style.ApplyRoleDefaults(doc)
		}
	}
	modern := previous.Presentation == layout.ReadingPresentation
	pitch, laneGap := layout.ReadingSpacing(doc.Scene())
	if modern {
		pitch, laneGap = layout.CompactReadingSpacing(doc.Scene())
	}
	resume := !opts.Reflow && len(previous.Positions) > 0
	var grids []layout.ReadingGrid
	count := 1
	if resume {
		if len(previous.Positions) < layout.ReadingPartCount(doc.Scene()) {
			count = 12
		}
	} else if nested {
		count = 3
	} else {
		grids = layout.ReadingGrids(ctx, doc.Scene())
		if err := ctx.Err(); err != nil {
			return DesignResult{}, err
		}
		count = len(grids)
	}
	var best DesignResult
	minCost := math.Inf(1)
	var failure error
	baseCount := count
	for i := 0; i < count; i++ {
		if err := ctx.Err(); err != nil {
			return DesignResult{}, err
		}
		d := designDefaults(doc, true)
		model.UseReadingGrid(d.Canvas)
		style.PrepareReadingCards(d)
		if modern {
			style.StyleReadingRoles(d)
		}
		n := d.Scene()
		if resume {
			if err := layout.ResumeReadingGrid(n, previous, pitch, i); err != nil {
				failure = err
				continue
			}
		} else if nested {
			layout.ReadingTree(n, pitch, i)
		} else {
			sp, gap := pitch, laneGap
			if modern {
				switch i / baseCount {
				case 1:
					sp += 40
					gap += 24
				case 2:
					sp += 86
					gap += 12
				}
			}
			grids[i%baseCount].Apply(n, sp, gap)
		}
		state := layout.CaptureLayoutState(n)
		state.Presentation, state.Purpose, state.DisplayWidth = previous.Presentation, purpose, width
		layout.PreserveLayoutLocks(&state, previous)
		style.SizeReadingType(d, width)
		drawn, report := evaluate(d)
		if len(drawn.Errors) > 0 {
			failure = fmt.Errorf("reading layout: %s", drawn.Errors[0].Message)
			continue
		}
		newDefects := diagnostics.ReadingDefects(n, drawn, report.Display, width)
		report.Defects = append(report.Defects, newDefects...)
		r := report.Readability
		cost := 100000*float64(len(newDefects)) + float64(r.Tunnels+r.Overlaps+r.Occlusions+r.BodyOcclusions)*1e6 + float64(r.Crossings)*4e4 + float64(r.Bends)*30 + r.Length/15
		if report.Display != nil {
			cost += report.Display.SVGWidth/3 + report.Display.SVGHeight/12
			for _, target := range report.Display.Targets {
				if target.Width == width {
					cost += float64(target.BelowReference) * 40000
				}
			}
		}
		for _, c := range n.Connectors {
			a, b := 0., 0.
			same := false
			for _, p := range n.Parts {
				hasA, hasB := false, false
				for _, q := range p.Parts {
					if q.ID == c.From {
						hasA = true
						a = q.Offset.WX
					}
					if q.ID == c.To {
						hasB = true
						b = q.Offset.WX
					}
				}
				if hasA && hasB {
					same = true
				}
			}
			if same && b < a {
				cost += 1500
			}
		}
		for _, def := range report.Defects {
			if def.Kind == "group-caption-route" || (modern && (strings.HasPrefix(def.Kind, "iso-route-clearance") || def.Severity == "error")) {
				cost += 500000
			}
		}
		for _, route := range drawn.Routes {
			if route.Drawing == nil {
				continue
			}
			pts := route.Drawing.Points
			var l float64
			for j := 1; j < len(pts); j++ {
				l += math.Hypot(pts[j][0]-pts[j-1][0], pts[j][1]-pts[j-1][1])
			}
			if len(pts) > 1 {
				ratio := l / max(1, math.Hypot(pts[0][0]-pts[len(pts)-1][0], pts[0][1]-pts[len(pts)-1][1]))
				cost += ratio*ratio*12 + math.Max(0, ratio-2)*5000
			}
		}
		if drawn.IsoRouteCrowding != nil {
			cost += float64(len(drawn.IsoRouteCrowding.Conflicts)) * 20000
		}
		// Stable candidate order breaks sub-pixel ties. Never round the output geometry.
		if modern {
			cost = math.Round(cost*1e5) / 1e5
		}
		if cost < minCost {
			minCost = cost
			best = DesignResult{State: state, document: d, Scene: drawn, Report: report, Candidate: "reading-grid", Candidates: count, Profile: previous.Presentation}
		}
		// Only expand an unresolved layout. Each pass sees the same authored
		// topology, in the same order, with additional room for parallel runs.
		if modern && !resume && !nested && i+1 == count && minCost >= 40000 && count < 3*baseCount {
			count += baseCount
		}
	}
	if err := ctx.Err(); err != nil {
		return DesignResult{}, err
	}
	if best.document == nil {
		if failure != nil {
			return DesignResult{}, failure
		}
		return DesignResult{}, fmt.Errorf("no unobstructed layout found; keep the previous project or preview a reflow")
	}
	best.Candidates = count
	best.Scene.Model = render.BuildInteractionModel(best.document)
	best.Issues = diagnostics.Validate(best.document)
	best.defects = diagnostics.SceneVisualDefectsObserved(best.document.Scene(), best.document.Theme, best.document.Canvas, &best.Scene)
	return best, nil
}
