package editing

import (
	"fmt"
	"math"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/quality"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/style"
)

// DesignOptions describes the versioned new-diagram workflow. It is separate
// from authored DSL; output coordinates belong to resolved state, not source.
type DesignOptions struct {
	Previous *layout.LayoutState `json:"previous,omitempty"`
	Reflow   bool                `json:"reflow,omitempty"`
	Width    float64             `json:"width,omitempty"`
}
type DesignResult struct {
	document   *model.Document          // request-owned geometry for edits; never serialized into source
	State      layout.LayoutState       `json:"layout_state"`
	Movement   float64                  `json:"movement"`
	Scene      render.SceneResult       `json:"scene"`
	Report     diagnostics.RenderReport `json:"report"`
	Candidate  string                   `json:"candidate"`
	Candidates int                      `json:"candidates"`
	Profile    string                   `json:"profile"`
	Issues     []model.Issue            `json:"issues,omitempty"`
}
type designCandidate struct {
	state    layout.LayoutState
	movement float64
	name     string
	doc      *model.Document
	scene    render.SceneResult
	report   diagnostics.RenderReport
	defects  quality.VisualDefects
}

// DesignScene measures content before layout, evaluates a bounded candidate set
// using actual routed output, and returns one consistent drawing/report pair.
// It never writes automatic positions or presentation defaults into the source.
func DesignScene(doc *model.Document, opts DesignOptions, evaluate func(*model.Document) (render.SceneResult, diagnostics.RenderReport)) (DesignResult, error) {
	if doc == nil || doc.Scene() == nil {
		return DesignResult{}, fmt.Errorf("design requires one scene")
	}
	if doc.Scene().Shape == "composite" && len(doc.Scene().Parts) == 0 {
		return DesignResult{}, fmt.Errorf("design requires at least one part")
	}
	width := opts.Width
	if width == 0 {
		width = 960
	}
	if width < 160 || width > 10000 || math.IsNaN(width) || math.IsInf(width, 0) {
		return DesignResult{}, fmt.Errorf("design width must be between 160 and 10000")
	}
	if err := layout.ValidateLayoutState(doc.Scene(), opts.Previous); err != nil {
		return DesignResult{}, err
	}
	base := designDefaults(doc)
	root := base.Scene()
	if root.Shape == "composite" && root.Layout == nil {
		root.Layout = &model.Layout{Mode: "auto"}
	}
	baseGap := 1.2
	if root.Layout != nil && root.Layout.Gap != nil {
		baseGap = math.Max(baseGap, *root.Layout.Gap)
	}
	specs := []struct {
		name, mode string
		cols       int
		gap        float64
	}{{"authored", "", 0, 0}}
	flexible := root.Shape == "composite" && len(root.Parts) >= 2 && len(root.Parts) <= 48 && (root.Layout == nil || root.Layout.Mode == "auto" && root.Layout.Engine == "")
	if flexible {
		for _, p := range root.Parts {
			if p != nil && (p.Place != nil || p.Offset != nil || p.Position != nil) {
				flexible = false
				break
			}
		}
	}
	if flexible {
		specs = []struct {
			name, mode string
			cols       int
			gap        float64
		}{{"authored", "", 0, 0}, {"flow", "auto", 0, baseGap}, {"flow-open", "auto", 0, math.Max(2, baseGap)}, {"grid", "grid", int(math.Ceil(math.Sqrt(float64(len(root.Parts))))), baseGap}, {"grid-narrow", "grid", 2, baseGap}}
		if len(root.Connectors) == 0 {
			specs = append(specs, struct {
				name, mode string
				cols       int
				gap        float64
			}{"column", "column", 0, baseGap})
		}
	}
	if opts.Previous != nil && !opts.Reflow {
		specs = append([]struct {
			name, mode string
			cols       int
			gap        float64
		}{{"stable", "", 0, 0}}, specs...)
	}
	var best *designCandidate
	var baseline quality.VisualDefects
	for _, spec := range specs {
		candidate := scene.CloneDocParts(base)
		if spec.mode != "" {
			gap := spec.gap
			lay := *root.Layout
			lay.Mode, lay.Cols, lay.Gap = spec.mode, spec.cols, &gap
			candidate.Scene().Layout = &lay
		}
		// Resolve once. Rendering and diagnostics consume this exact chosen geometry.
		resolved := layout.ResolvedLayout(candidate.Scene(), candidate.Canvas)
		if spec.name == "stable" {
			layout.StabilizeLayout(resolved, root, *opts.Previous)
		}
		layout.ApplyLayoutLocks(resolved, root, opts.Previous)
		for id, n := range candidate.Nodes {
			if n == candidate.Scene() {
				candidate.Nodes[id] = resolved
				break
			}
		}
		drawn, report := evaluate(candidate)
		report.Display = diagnostics.ObserveDisplayReadability(drawn.SVG, width)
		defects := diagnostics.SceneVisualDefects(candidate.Scene(), candidate.Theme, candidate.Canvas)
		state := layout.CaptureLayoutState(resolved)
		movement := 0.0
		if opts.Previous != nil && !opts.Reflow {
			movement = layout.LayoutMovement(state, *opts.Previous)
		}
		current := &designCandidate{name: spec.name, doc: candidate, scene: drawn, report: report, defects: defects, state: state, movement: movement}
		if best == nil {
			best = current
			baseline = defects
			continue
		}
		// A prettier bounding box cannot buy a newly hidden node, crossed body or
		// lost label. Keep the baseline if no candidate is safely better.
		if !defects.NoWorseThan(baseline) {
			continue
		}
		if designBetter(current, best, width) {
			best = current
		}
	}
	extra := 0
	if !opts.Reflow {
		best, extra = refineDesignInsertions(best, base, opts.Previous, width, evaluate)
	}
	layout.PreserveLayoutLocks(&best.state, opts.Previous)
	best.scene.Model = render.BuildInteractionModel(best.doc)
	profile := "technical-v1"
	if doc.Theme != nil {
		profile = "authored"
	}
	return DesignResult{document: best.doc, State: best.state, Movement: best.movement, Scene: best.scene, Report: best.report, Candidate: best.name, Candidates: len(specs) + extra, Profile: profile, Issues: diagnostics.Validate(best.doc)}, nil
}

func designBetter(a, b *designCandidate, width float64) bool {
	ar, br := a.report.Readability, b.report.Readability
	critical := func(r diagnostics.ReadabilityReport) int {
		return r.Occlusions + r.BodyOcclusions + r.Tunnels + r.Overlaps
	}
	if critical(ar) != critical(br) {
		return critical(ar) < critical(br)
	}
	if math.Abs(a.movement-b.movement) > .01 {
		return a.movement < b.movement
	}
	// First choose zero-loss geometry and stable positions, then display budget.
	em := func(c *designCandidate) float64 {
		d := c.report.Display
		if d == nil || d.Status != "complete" || len(d.Targets) == 0 {
			return 0
		}
		return math.Min(12, d.Targets[0].MinimumEmPX)
	}
	ae, be := em(a), em(b)
	if math.Abs(ae-be) > .25 {
		return ae > be
	}
	if ar.Crossings != br.Crossings {
		return ar.Crossings < br.Crossings
	}
	if ar.Bends != br.Bends {
		return ar.Bends < br.Bends
	}
	return ar.Length < br.Length-.01
}

func designDefaults(doc *model.Document) *model.Document {
	out := scene.CloneDocParts(doc)
	// Copy style records before materializing inherited typography/geometry.
	var copyStyles func([]*model.CompositePart)
	copyStyles = func(parts []*model.CompositePart) {
		for _, p := range parts {
			if p != nil {
				p.Style = style.MergeStyle(nil, p.Style)
				if model.IsContainerShape(p.Shape) && len(p.Parts) > 0 && p.Layout == nil {
					automatic := true
					for _, child := range p.Parts {
						if child != nil && (child.Offset != nil || child.Position != nil || child.Place != nil) {
							automatic = false
							break
						}
					}
					if automatic {
						p.Layout = &model.Layout{Mode: "auto"}
					}
				}
				copyStyles(p.Parts)
			}
		}
	}
	for _, n := range out.Nodes {
		if n != nil {
			copyStyles(n.Parts)
			for _, c := range n.Connectors {
				if c != nil && c.Arrow == "" {
					c.Arrow = "triangle"
				}
			}
		}
	}
	style.ApplyDesignProfile(out)
	if out.Canvas == nil {
		out.Canvas = &model.Canvas{Background: "#FCFCFA", Padding: 24}
	}
	canvas := *out.Canvas
	out.Canvas = &canvas
	if canvas.AspectRatio == 0 {
		out.Canvas.AspectRatio = -1
	}
	return out
}

// Preview projects the already chosen design; toggling view cannot recompose it.
func (r DesignResult) Preview(projection string) render.SceneResult {
	if r.document == nil || projection == "" {
		return r.Scene
	}
	doc := scene.CloneDocParts(r.document)
	cv := model.Canvas{}
	if doc.Canvas != nil {
		cv = *doc.Canvas
	}
	cv.Projection = projection
	doc.Canvas = &cv
	return render.RenderSceneWithInteraction(doc)
}

// Fields reads authored values and the effective presentation of this exact design.
func (r DesignResult) Fields(format string, src []byte, kind, id string, ci int) ([]Field, error) {
	return fieldsWithDocument(format, src, kind, id, ci, r.document)
}
