package editing

import (
	"context"
	"fmt"
	"math"
	"strings"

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
	Purpose  string              `json:"purpose,omitempty"`
	Previous *layout.LayoutState `json:"previous,omitempty"`
	Reflow   bool                `json:"reflow,omitempty"`
	Width    float64             `json:"width,omitempty"`
}
type DesignResult struct {
	defects    quality.VisualDefects    // immutable acceptance baseline for local edits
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
	presentation string
	state        layout.LayoutState
	movement     float64
	name         string
	doc          *model.Document
	scene        render.SceneResult
	report       diagnostics.RenderReport
	defects      quality.VisualDefects
	space        map[int]float64
}

// DesignScene measures content before layout, evaluates a bounded candidate set
// using actual routed output, and returns one consistent drawing/report pair.
// It never writes automatic positions or presentation defaults into the source.
func DesignScene(doc *model.Document, opts DesignOptions, evaluate func(*model.Document) (render.SceneResult, diagnostics.RenderReport)) (DesignResult, error) {
	return DesignSceneForEdit(doc, opts, func(d *model.Document, _ float64) (render.SceneResult, diagnostics.RenderReport) {
		return evaluate(d)
	}, nil)
}

// DesignSceneForEdit can retain an established composition when the
// submitted edit introduces no new visual defect. It still renders and checks
// the full result; insertion repair remains available for regressions.
func DesignSceneForEdit(doc *model.Document, opts DesignOptions, renderAt func(*model.Document, float64) (render.SceneResult, diagnostics.RenderReport), accepted *DesignResult) (DesignResult, error) {
	return DesignSceneContext(context.Background(), doc, opts, renderAt, accepted)
}
func DesignSceneContext(ctx context.Context, doc *model.Document, opts DesignOptions, renderAt func(*model.Document, float64) (render.SceneResult, diagnostics.RenderReport), accepted *DesignResult) (DesignResult, error) {
	if err := ctx.Err(); err != nil {
		return DesignResult{}, err
	}
	if doc == nil || doc.Scene() == nil {
		return DesignResult{}, fmt.Errorf("design requires one scene")
	}
	if doc.Scene().Shape == "composite" && len(doc.Scene().Parts) == 0 {
		return DesignResult{}, fmt.Errorf("design requires at least one part")
	}
	purpose := opts.Purpose
	if purpose == "" && opts.Previous != nil {
		purpose = opts.Previous.Purpose
	}
	if purpose == "" && opts.Width == 0 && opts.Previous != nil && layout.ModernReading(opts.Previous.Presentation) && opts.Previous.DisplayWidth == 0 && len(opts.Previous.Positions) == 0 && layout.ReadingPartCount(doc.Scene()) > 14 {
		purpose = "deployment"
	}
	if purpose == "" {
		purpose = "overview"
	}
	defaults := map[string]float64{"overview": 960, "explanation": 1280, "deployment": 1600}
	defaultWidth, ok := defaults[purpose]
	if !ok {
		return DesignResult{}, fmt.Errorf("design purpose must be overview, explanation or deployment")
	}
	width := opts.Width
	if width == 0 && opts.Previous != nil && (opts.Purpose == "" || purpose == opts.Previous.Purpose) {
		width = opts.Previous.DisplayWidth
	}
	if width == 0 {
		width = defaultWidth
	}
	if width < 160 || width > 10000 || math.IsNaN(width) || math.IsInf(width, 0) {
		return DesignResult{}, fmt.Errorf("design width must be between 160 and 10000")
	}
	if err := layout.ValidateLayoutState(doc.Scene(), opts.Previous); err != nil {
		return DesignResult{}, err
	}
	evaluate := func(d *model.Document) (render.SceneResult, diagnostics.RenderReport) {
		return renderAt(d, width)
	}
	if opts.Previous != nil && layout.IsReadingPresentation(opts.Previous.Presentation) {
		return designReadingGrid(ctx, doc, opts, purpose, width, evaluate)
	}
	preserveWords := opts.Previous != nil && !opts.Reflow && opts.Previous.Presentation == "whole-words"
	base := designDefaults(doc, preserveWords)
	readableBase := designDefaults(doc, true)
	root := base.Scene()
	if root.Shape == "composite" && root.Layout == nil {
		root.Layout = &model.Layout{Mode: "auto"}
	}
	baseGap := 1.2
	if purpose == "deployment" {
		baseGap = 1.6
	}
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
	grouped := false
	if flexible {
		specs = []struct {
			name, mode string
			cols       int
			gap        float64
		}{{"authored", "", 0, 0}, {"flow", "auto", 0, baseGap}, {"flow-open", "auto", 0, math.Max(2, baseGap)}, {"grid", "grid", int(math.Ceil(math.Sqrt(float64(len(root.Parts))))), baseGap}, {"grid-narrow", "grid", 2, baseGap}}
		if scene.HasModelAppearance(root) {
			specs = append(specs, struct {
				name, mode string
				cols       int
				gap        float64
			}{"model-graph", "", 0, 0},
				struct {
					name, mode string
					cols       int
					gap        float64
				}{"model-graph-open", "auto", 0, math.Max(2, baseGap)})
		}
		grouped = false
		for _, p := range root.Parts {
			if p != nil && len(p.Parts) > 0 {
				grouped = true
			}
		}
		if grouped {
			specs = append(specs, struct {
				name, mode string
				cols       int
				gap        float64
			}{"group-grid", "grid", 2, baseGap}, struct {
				name, mode string
				cols       int
				gap        float64
			}{"group-grid-column", "column", 0, baseGap}, struct {
				name, mode string
				cols       int
				gap        float64
			}{"group-column", "grid", 2, baseGap})
		}
		if len(root.Connectors) == 0 || grouped {
			specs = append(specs, struct {
				name, mode string
				cols       int
				gap        float64
			}{"column", "column", 0, baseGap})
		}
	}
	if scene.HasNativeAssembly(root) && root.Shape == "composite" && (root.Layout == nil || root.Layout.Mode == "auto" && root.Layout.Engine == "") {
		specs = append(specs, struct {
			name, mode string
			cols       int
			gap        float64
		}{"native-clearance", "", 0, baseGap})
	}
	if flexible && grouped && (!scene.HasModelAppearance(root) || scene.HasNativeAssembly(root)) {
		for _, mode := range []string{"column", "row", "auto"} {
			specs = append(specs, struct {
				name, mode string
				cols       int
				gap        float64
			}{"compact-groups-" + mode, mode, 0, baseGap})
		}
		for _, mode := range []string{"column", "row", "auto", "grid"} {
			for _, gap := range []float64{0.4, 0.8} {
				specs = append(specs, struct {
					name, mode string
					cols       int
					gap        float64
				}{"compact-groups-dense-" + mode, mode, 2, gap})
			}
		}
		groupCount := 0
		for _, p := range root.Parts {
			if p != nil && len(p.Parts) > 0 {
				groupCount++
			}
		}
		if groupCount >= 2 && groupCount == len(root.Parts) && groupCount <= 6 {
			for i := 0; i < 2*groupCount; i++ {
				specs = append(specs, struct {
					name, mode string
					cols       int
					gap        float64
				}{fmt.Sprintf("compact-groups-order-%d-open", i), "column", i, math.Max(2, baseGap)})
			}
		}
		if groupCount >= 2 && groupCount == len(root.Parts) && groupCount <= 6 {
			for i := 1; i < 2*groupCount; i++ {
				specs = append(specs, struct {
					name, mode string
					cols       int
					gap        float64
				}{fmt.Sprintf("compact-groups-order-%d", i), "column", i, baseGap})
			}
		}
	}

	// Dense flat feedback graphs can be needlessly spread out by force layout.
	// Offer reduced spacing as additional candidates, preserving the ordinary
	// renderer and accepting it only against actual routed output and defects.
	flatFeedback := flexible && len(root.Parts) >= 8 && !scene.HasModelAppearance(root)
	for _, p := range root.Parts {
		if p != nil && len(p.Parts) > 0 {
			flatFeedback = false
		}
	}
	if flatFeedback && len(layout.FeedbackEdges(root.Parts, root.Connectors)) > 0 {
		for _, factor := range []float64{0.5, 0.65, 0.8} {
			specs = append(specs, struct {
				name, mode string
				cols       int
				gap        float64
			}{"compact-feedback", "", 0, factor})
		}
	}

	if opts.Previous != nil && !opts.Reflow {
		specs = append([]struct {
			name, mode string
			cols       int
			gap        float64
		}{{"stable", "", 0, 0}}, specs...)
		if scene.HasModelAppearance(root) || doc.Canvas != nil && doc.Canvas.Routing == "negotiated" {
			// Local edits in an established advanced-appearance project retain
			// its composition. Stabilization and insertion repair still run;
			// exhaustive whole-scene alternatives belong to explicit Reflow.
			specs = specs[:1]
		}
	}
	// Typography is a presentation candidate, never an unconditional resize.
	// Only add the second set when measured geometry differs.
	if (opts.Previous == nil || opts.Reflow) && designGeometryDiffers(base, readableBase) {
		originals := len(specs)
		for i := 0; i < originals; i++ {
			spec := specs[i]
			spec.name = "readable-" + spec.name
			specs = append(specs, spec)
		}
	}
	var best *designCandidate
	var renderFailure error
	var baseline quality.VisualDefects
	extra := 0
	for _, spec := range specs {
		if err := ctx.Err(); err != nil {
			return DesignResult{}, err
		}
		chosenBase := base
		name := strings.TrimPrefix(spec.name, "readable-")
		if name != spec.name {
			chosenBase = readableBase
		}
		candidate := scene.CloneDocParts(chosenBase)
		if candidate.Scene().Layout == nil && root.Layout != nil {
			l := *root.Layout
			candidate.Scene().Layout = &l
		}
		if strings.HasPrefix(name, "compact-groups-") {
			gap := 1.2
			if strings.HasSuffix(name, "-open") {
				gap = 2
			}

			if strings.HasPrefix(name, "compact-groups-dense-") {
				gap = spec.gap
			}
			compactDesignGroups(candidate.Scene().Parts, gap)
			if name == "compact-groups-dense-grid" {
				designGroupLayout(candidate.Scene().Parts, "grid")
			}
		}
		if strings.HasPrefix(name, "group-") {
			mode := "grid"
			if name == "group-column" {
				mode = "column"
			}
			designGroupLayout(candidate.Scene().Parts, mode)
		}
		if spec.mode != "" {
			gap := spec.gap
			lay := *root.Layout
			lay.Mode, lay.Cols, lay.Gap = spec.mode, spec.cols, &gap
			candidate.Scene().Layout = &lay
		}
		// Resolve once. Rendering and diagnostics consume this exact chosen geometry.
		var resolved *model.Node
		if name == "native-clearance" {
			resolved = layout.ResolvedNativeClearance(candidate.Scene(), candidate.Canvas)
		} else if strings.HasPrefix(name, "compact-groups-order-") {
			resolved = layout.ResolvedGroupOrder(candidate.Scene(), candidate.Canvas, spec.cols)
		} else if strings.HasPrefix(name, "compact-groups-") {
			resolved = layout.ResolvedDesignGraph(candidate.Scene(), candidate.Canvas)
		} else if strings.HasPrefix(name, "model-graph") {
			resolved = layout.ResolvedModelGraph(candidate.Scene(), candidate.Canvas)
		} else {
			resolved = layout.ResolvedLayout(candidate.Scene(), candidate.Canvas)
		}
		if name == "compact-feedback" {
			layout.CompactResolvedGraph(resolved, spec.gap)
		}
		if name == "stable" {
			layout.StabilizeLayout(resolved, root, *opts.Previous)
		}
		layout.ApplyLayoutLocks(resolved, root, opts.Previous)
		for id, n := range candidate.Nodes {
			if n == candidate.Scene() {
				candidate.Nodes[id] = resolved
				break
			}
		}
		if candidate.Canvas != nil && candidate.Canvas.Routing == "negotiated" {
			cc := *candidate.Canvas
			candidate.Canvas = &cc
			model.SetRoutingDisplayWidth(candidate.Canvas, width)
			if opts.Previous != nil && !opts.Reflow {
				model.SetCanvasRoutePreferences(candidate.Canvas, opts.Previous.Routes)
			}
		}
		drawn, report := evaluate(candidate)
		if err := ctx.Err(); err != nil {
			return DesignResult{}, err
		}
		if len(drawn.Errors) > 0 {
			if renderFailure == nil {
				renderFailure = fmt.Errorf("design render failed: %s", drawn.Errors[0].Message)
			}
			continue
		}
		space := observeDesignOutput(drawn, &report, width)
		defects := diagnostics.SceneVisualDefectsObserved(candidate.Scene(), candidate.Theme, candidate.Canvas, &drawn)
		state := layout.CaptureLayoutState(resolved)
		if drawn.Routing != nil {
			state.Routes = drawn.Routing.Preferences
		}
		movement := 0.0
		if opts.Previous != nil && !opts.Reflow {
			movement = layout.LayoutMovement(state, *opts.Previous)
		}
		presentation := "compact"
		if preserveWords || name != spec.name {
			presentation = "whole-words"
		}
		current := &designCandidate{presentation: presentation, name: spec.name, doc: candidate, scene: drawn, report: report, defects: defects, state: state, movement: movement, space: space}
		if spec.name == "stable" && !(accepted != nil && accepted.defects != nil && defects.NoWorseThan(accepted.defects)) {
			var count int
			current, count = refineDesignInsertions(current, base, opts.Previous, width, evaluate)
			extra += count
		}
		if best == nil {
			best = current
			baseline = defects
			q := current.report.Readability
			knownClear := true
			for k := range current.defects {
				if k.Kind != "crossing" && !strings.HasSuffix(k.Kind, "-unresolved") {
					knownClear = false
				}
			}
			if name == "stable" && current.movement == 0 && q.Occlusions+q.BodyOcclusions+q.Tunnels+q.Overlaps == 0 && knownClear {
				// A stationary composition with no hidden content outranks any
				// global move. Insertion repair has already run; typography is
				// checked below. Explicit Reflow still explores global candidates.
				specs = specs[:1]
				break
			}
			continue
		}
		// A prettier bounding box cannot buy a newly hidden node, crossed body or
		// lost label. Keep the baseline if no candidate is safely better.
		if !designDefectsAcceptable(defects, baseline, opts.Previous != nil || scene.HasModelAppearance(root) && !scene.HasNativeAssembly(root)) {
			continue
		}
		if designBetter(current, best, width) {
			best = current
		}
	}
	if best == nil {
		return DesignResult{}, renderFailure
	}
	if !opts.Reflow && strings.TrimPrefix(best.name, "readable-") != "stable" && best.name != "stable-refined" {
		best, extra = refineDesignInsertions(best, base, opts.Previous, width, evaluate)
	}
	best = fitDesignConnectorText(best, doc, width, evaluate)
	best.state.Purpose, best.state.DisplayWidth = purpose, width
	best.state.Presentation = best.presentation
	layout.PreserveLayoutLocks(&best.state, opts.Previous)
	if cv := best.doc.Canvas; cv != nil && cv.IconMode != "" {
		filtered := best.report.Defects[:0]
		for _, issue := range best.report.Defects {
			if issue.Kind != "service-readability" {
				filtered = append(filtered, issue)
			}
		}
		best.report.Defects = append(filtered, diagnostics.ServiceDisplayDefect(best.report.Display, cv.Projection)...)
	}
	best.scene.Model = render.BuildInteractionModel(best.doc)
	profile := "technical-v1"
	if doc.Theme != nil {
		profile = "authored"
	}
	if best.scene.Routing != nil {
		best.state.Routes = best.scene.Routing.Preferences
	}
	return DesignResult{defects: best.defects, document: best.doc, State: best.state, Movement: best.movement, Scene: best.scene, Report: best.report, Candidate: best.name, Candidates: len(specs) + extra, Profile: profile, Issues: diagnostics.Validate(best.doc)}, nil
}

func designBetter(a, b *designCandidate, width float64) bool {
	ar, br := a.report.Readability, b.report.Readability
	critical := func(c *designCandidate) int {
		r := c.report.Readability
		count := r.Occlusions + r.BodyOcclusions + r.Tunnels + r.Overlaps
		if c.report.Routing != nil {
			count += c.report.Routing.After.Physical
		}
		for k := range c.defects {
			if k.Kind == "route-covered" {
				count++
			}
		}
		return count
	}
	if critical(a) != critical(b) {
		return critical(a) < critical(b)
	}
	captionHits := func(c *designCandidate) int {
		n := 0
		for k := range c.defects {
			if k.Kind == "group-caption-route" {
				n++
			}
		}
		return n
	}
	if av, bv := captionHits(a), captionHits(b); av != bv {
		return av < bv
	}
	// The advanced-appearance workflow needs this extra ranking criterion.
	// Keep ordinary diagrams on the pre-integration ordering.
	blockedLabels := func(c *designCandidate) int {
		n := 0
		for k := range c.defects {
			if k.Kind == "connector-label-blocked" || k.Kind == "connector-label-missing" {
				n++
			}
		}
		return n
	}
	if a.doc != nil && b.doc != nil && ((a.report.Routing != nil && b.report.Routing != nil) || (scene.HasModelAppearance(a.doc.Scene()) && scene.HasModelAppearance(b.doc.Scene()))) {
		if av, bv := blockedLabels(a), blockedLabels(b); av != bv {
			return av < bv
		}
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
	if (ae >= 12) != (be >= 12) {
		return ae >= 12
	}
	if math.Abs(ae-be) > .25 {
		return ae > be
	}
	// Capacity is layout feedback after readable scale and stable positions,
	// not permission to stretch the composition until its text becomes tiny.
	if a.report.Routing != nil && b.report.Routing != nil {
		av, bv := a.report.Routing.After, b.report.Routing.After
		if av.Labels != bv.Labels {
			return av.Labels < bv.Labels
		}
		if av.Capacity != bv.Capacity {
			return av.Capacity < bv.Capacity
		}
		conflictA, conflictB := float64(av.Crossings)*32+av.Overlap, float64(bv.Crossings)*32+bv.Overlap
		if math.Abs(conflictA-conflictB) > .01 {
			return conflictA < conflictB
		}
	}
	// Visible intersections take precedence over secondary arrow spacing.
	if ar.Crossings != br.Crossings {
		return ar.Crossings < br.Crossings
	}
	// Equal-quality, equally stable drawings should leave an arrow enough
	// room to read before minimizing bends and total wire length.
	if len(a.space) != len(b.space) {
		return len(a.space) < len(b.space)
	}
	shortfall := func(spaces map[int]float64) float64 {
		worst := 0.0
		for _, v := range spaces {
			worst = math.Max(worst, v)
		}
		return worst
	}
	if av, bv := shortfall(a.space), shortfall(b.space); math.Abs(av-bv) > .01 {
		return av < bv
	}
	aspectPenalty := func(c *designCandidate) float64 {
		if d := c.report.Display; d != nil && d.AspectRatio > 0 {
			return math.Max(0, math.Max(d.AspectRatio, 1/d.AspectRatio)-3)
		}
		return 0
	}
	if av, bv := aspectPenalty(a), aspectPenalty(b); math.Abs(av-bv) > .1 {
		return av < bv
	}
	wordBreaks := func(c *designCandidate) int {
		n := 0
		for _, o := range c.report.ContentFits {
			if o.Composition != nil {
				n += o.Composition.WordBreaks
			}
		}
		return n
	}
	if av, bv := wordBreaks(a), wordBreaks(b); av != bv {
		return av < bv
	}
	if ar.Bends != br.Bends {
		return ar.Bends < br.Bends
	}
	return ar.Length < br.Length-.01
}

func designDefaults(doc *model.Document, preserveWords bool) *model.Document {
	return projectDefaults(doc, preserveWords, false)
}
func projectDefaults(doc *model.Document, preserveWords, automatic bool) *model.Document {
	out := scene.CloneDocParts(doc)
	// Copy style records before materializing inherited typography/geometry.
	var copyStyles func([]*model.CompositePart)
	copyStyles = func(parts []*model.CompositePart) {
		for _, p := range parts {
			if p != nil {
				p.Style = style.MergeStyle(nil, p.Style)
				if automaticContentPanel(out.Theme, p.Shape, p.Geom, p.Content, p.Style) {
					c := *p.Content
					c.Layout = "panel"
					p.Content = &c
				}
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
			if automaticContentPanel(out.Theme, n.Shape, n.Geom, n.Content, n.Style) {
				c := *n.Content
				c.Layout = "panel"
				n.Content = &c
			}
			copyStyles(n.Parts)
			n.Connectors = scene.ModelConnectors(n)
			for _, c := range n.Connectors {
				if c != nil && c.Arrow == "" {
					c.Arrow = "triangle"
				}
			}
		}
	}
	if automatic && doc.Theme != nil && doc.Theme.Use == "" {
		// A custom palette already defines the material. Do not mix in an
		// unrelated theme's sizing, decorations and paint masks.
		style.ApplyRoleDefaults(out)
	} else if preserveWords {
		style.ApplyReadableDesignProfile(out)
	} else {
		style.ApplyDesignProfile(out)
	}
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
// PreviewDesignObserved reuses the submitted isometric drawing for internal
// consumers that retain detailed observations. Public Preview keeps its existing
// lightweight observation contract; alternate projections still render normally.
func PreviewDesignObserved(r DesignResult, projection string) render.SceneResult {
	if r.document != nil && r.Scene.SVG != "" && projection == "iso" &&
		(r.document.Canvas == nil || r.document.Canvas.Projection != "top") {
		return r.Scene
	}
	return r.Preview(projection)
}

func (r DesignResult) Preview(projection string) render.SceneResult {
	if r.document == nil || projection == "" {
		return r.Scene
	}
	return render.RenderSceneWithInteraction(DesignViewDocument(r, projection))
}

// DesignViewDocument keeps the selected layout and its locks. A view override
// belongs only to this export, never to the project or a subsequent edit.
func DesignViewDocument(r DesignResult, projection string) *model.Document {
	if r.document == nil {
		return nil
	}
	doc := scene.CloneDocParts(r.document)
	cv := model.Canvas{}
	if doc.Canvas != nil {
		cv = *doc.Canvas
	}
	if projection != "" {
		cv.Projection = projection
	}
	if cv.Projection == "top" && layout.ModernReading(r.State.Presentation) {
		model.UseReadingPlan(&cv)
	}
	doc.Canvas = &cv
	return doc
}

// Fields reads authored values and the effective presentation of this exact design.
func (r DesignResult) Fields(format string, src []byte, kind, id string, ci int) ([]Field, error) {
	fields, err := fieldsWithDocument(format, src, kind, id, ci, r.document)
	if err == nil && kind == "node" && r.document != nil {
		if part := scene.FindPart(r.document, id); part != nil {
			x, y, z := scene.PartLocalOffset(part, r.document.Scene().GridStep)
			values := map[string]float64{"offset.wx": x, "offset.wy": y, "offset.wz": z}
			for i := range fields {
				if value, ok := values[fields[i].Path]; ok && fields[i].Value == "" {
					fields[i].Eff = fstrv(value)
				}
			}
		}
	}
	return fields, err
}

func observeDesignOutput(scene render.SceneResult, report *diagnostics.RenderReport, width float64) map[int]float64 {
	// Keep a single target in the submitted report. A partial report may
	// have failed at a different width, so measure that case independently.
	if d := report.Display; d != nil && d.Status == "complete" && len(d.Targets) > 0 && d.Targets[0].Width == width {
		selected := *d
		selected.Targets = d.Targets[:1:1]
		report.Display = &selected
	} else {
		report.Display = diagnostics.ObserveDisplayReadability(scene.SVG, width)
	}
	if d := report.Display; d != nil && d.AspectRatio > 0 && (d.AspectRatio > 3 || d.AspectRatio < 1.0/3) {
		report.Defects = append(report.Defects, diagnostics.ReportDefect{Kind: "composition-aspect", Severity: "warning", Location: "canvas", Message: "The submitted viewport is more than 3:1; inspect the complete diagram at the intended display width or recompose unlocked nodes."})
	}
	svgWidth := 0.0
	if report.Display != nil {
		svgWidth = report.Display.SVGWidth
	}
	spaces, issues := diagnostics.DesignConnectorSpace(scene, width, svgWidth)
	report.Defects = append(report.Defects, issues...)
	return spaces
}

// Compact alternatives apply only to automatically arranged groups, never to
// authored row/grid/ring rules or coordinates. The regular solver measures
// each alternative; route/text evaluation still decides whether to keep it.
func designGroupLayout(parts []*model.CompositePart, mode string) {
	for _, p := range parts {
		if p == nil {
			continue
		}
		designGroupLayout(p.Parts, mode)
		if p.Layout == nil || p.Layout.Mode != "auto" || p.Layout.Engine != "" {
			continue
		}
		flexible := true
		for _, c := range p.Parts {
			if c != nil && (c.Offset != nil || c.Position != nil || c.Place != nil) {
				flexible = false
			}
		}
		if flexible {
			copy := *p.Layout
			copy.Mode, copy.Cols = mode, 2
			p.Layout = &copy
		}
	}
}

// Presentation inference is confined to unset source choices. Legacy render,
// custom theme geometry, screen labels and manual icons retain their contract.
func automaticContentPanel(theme *model.Theme, shape string, geom *model.Geom, content *model.Content, styling *model.Style) bool {
	if theme != nil || geom != nil || content == nil || content.Layout != "" || !style.BoxFamilyShape(shape) {
		return false
	}
	if styling != nil && styling.Text != nil && styling.Text.Orient == "screen" {
		return false
	}
	_, o := style.Flatten(&model.Node{Shape: shape, Style: styling}, theme)
	return o.IconAnchor == "" && o.IconOffX == 0 && o.IconOffY == 0
}

func designGeometryDiffers(a, b *model.Document) bool {
	var differs func([]*model.CompositePart, []*model.CompositePart) bool
	differs = func(a, b []*model.CompositePart) bool {
		for i, p := range a {
			if p == nil {
				continue
			}
			q := b[i]
			w, d, h := scene.PartDimensions(p)
			qw, qd, qh := scene.PartDimensions(q)
			if w != qw || d != qd || h != qh || differs(p.Parts, q.Parts) {
				return true
			}
		}
		return false
	}
	for id, n := range a.Nodes {
		if n == nil {
			continue
		}
		m := b.Nodes[id]
		if n.Geom != nil && m.Geom != nil && (n.Geom.W != m.Geom.W || n.Geom.D != m.Geom.D || n.Geom.H != m.Geom.H) {
			return true
		}
		if differs(n.Parts, m.Parts) {
			return true
		}
	}
	return false
}

// In a fresh ordinary composition no route has been accepted yet. Crossing
// identity must not lock the search to the first arbitrary layout. Retain the
// per-object gate for hidden content and every edit of an established project.
func designDefectsAcceptable(after, before quality.VisualDefects, preserveCrossings bool) bool {
	if preserveCrossings {
		return after.NoWorseThan(before)
	}
	for k, v := range after {
		if k.Kind != "crossing" && v > before[k]+1e-9 {
			return false
		}
	}
	return true
}

func compactDesignGroups(parts []*model.CompositePart, gap float64) {
	for _, p := range parts {
		if p == nil {
			continue
		}
		compactDesignGroups(p.Parts, gap)
		if p.Layout != nil && p.Layout.Mode == "auto" && p.Layout.Engine == "" && p.Layout.Gap == nil {
			l := *p.Layout
			l.Gap = &gap
			p.Layout = &l
		}
	}
}
