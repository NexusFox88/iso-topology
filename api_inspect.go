package isotopo

import (
	catalog "github.com/MarkovWangRR/iso-topology/internal/catalog"
	diagnostics "github.com/MarkovWangRR/iso-topology/internal/diagnostics"
	model "github.com/MarkovWangRR/iso-topology/internal/model"
)

// BodyOcclusions detects body-vs-body occlusion across the document. It is an
// iso-only, height-induced signal: under projection: top the silhouette IS the
// footprint, and footprint collisions are already the overlap metric's job, so
// top-projection documents report none.
func BodyOcclusions(doc *Document) []BodyOcclusion { return diagnostics.BodyOcclusions(doc) }

// CapabilityReport returns the live capability set for this build.
// Pure function — no IO, no globals.
func CapabilityReport() Capabilities { return catalog.CapabilityReport() }

// ContainerFitIssues warns when a child's EFFECTIVE footprint exceeds 90% of a
// fixed-size parent container on either axis — the "child bursting its tray /
// child nearly as big as its parent" defect. It reads the authored tree (auto
// containers have no fixed size yet) and uses partFootprint, so a clamped shape
// like a cloud (rendered floor 200×140) is measured at its true drawn size, not
// its smaller authored geom.
func ContainerFitIssues(doc *Document) []Issue { return diagnostics.ContainerFitIssues(doc) }

// ContentFitIssues reports estimated budget overflow as a warning, including
// intentional authored placements. Unknown font ink is not a structural error.
func ContentFitIssues(doc *Document) []Issue { return diagnostics.ContentFitIssues(doc) }

// ContentFits returns bounded top-face layout observations in deterministic
// node/instance order without mutating the author document. Free captions and
// other unsupported shapes remain explicitly unsupported; the separate plan
// renderer has no observations here. Each item identifies its measurement;
// these observations do not certify legibility or visibility.
func ContentFits(doc *Document) []ContentFitObservation { return diagnostics.ContentFits(doc) }

// DiffIssues compares two issue lists (before and after an edit).
// Issues are matched by (Path, Message) pair.
func DiffIssues(before []Issue, after []Issue) IssueDiff {
	return diagnostics.DiffIssues(before, after)
}

// EvaluateComposition scores the document's scene. Safe on a raw document:
// layout is solved on a clone, matching what the renderer paints.
func EvaluateComposition(doc *Document) *CompositionReport {
	return diagnostics.EvaluateComposition(doc)
}

// EvaluateIso scores the scene using the engine's real connector routes:
// orthogonal, straight AND bezier geometry all come from the in-memory
// collector, so the score measures exactly what is painted. Node footprints
// are the same applyLayout output.
func EvaluateIso(n *Node, theme *Theme, canvas *Canvas) *PlanReport {
	return diagnostics.EvaluateIso(n, theme, canvas)
}

// EvaluateIsoReport is EvaluateIso plus the iso-only extras (see IsoReport).
func EvaluateIsoReport(n *Node, theme *Theme, canvas *Canvas) *IsoReport {
	return diagnostics.EvaluateIsoReport(n, theme, canvas)
}

// EvaluateIsoText parses a document and scores the iso engine's real routing.
func EvaluateIsoText(format string, src []byte) (*PlanReport, error) {
	return diagnostics.EvaluateIsoText(format, src)
}

// EvaluatePlan computes the scorecard from a scene's flat geometry.
func EvaluatePlan(n *Node, theme *Theme, canvas *Canvas) *PlanReport {
	return diagnostics.EvaluatePlan(n, theme, canvas)
}

// EvaluatePlanText parses a document and scores its plan-view layout.
func EvaluatePlanText(format string, src []byte) (*PlanReport, error) {
	return diagnostics.EvaluatePlanText(format, src)
}

// LabelOcclusionIssues warns when text is covered by a later-painted node in
// the rendered view. It covers three kinds of text:
//
//   - group labels, whose silent auto-lift (resolveGroupLabelOcclusion) would
//     otherwise swallow the defect — a caption floating over a node body still
//     reads as cramped;
//   - iso_text titles;
//   - ordinary node face labels (the default top-face label), which have no
//     auto-lift at all: a node painted in front simply hides them.
//
// Labels with text.orient: screen are drawn on the top screen layer and can
// never be occluded by a node body, so they are skipped — which is why the
// theme is threaded through (orient is often set theme-wide).
func LabelOcclusionIssues(doc *Document) []Issue { return diagnostics.LabelOcclusionIssues(doc) }

// PlanFootprintIssues flags parts whose TOP-DOWN (plan) projection footprints
// touch, cross, or cover one another. Where VisualLint (lint.go) reports 3-D
// world interpenetration — solids occupying the same physical space across
// containers — this looks at the flat plan view the `evaluate`/Plan renderer
// draws: height is dropped, every part is its (x, y, w, d) footprint rectangle,
// and any two rectangles that meet are a defect.
//
// In the plan view two boxes sharing screen space read as broken regardless of
// their z, so the rule covers BOTH leaf nodes and group/container slabs. The one
// legitimate "overlap" — a child sitting inside its own group (or any ancestor)
// — is excluded by ancestry; stack replicas that share space by design are
// excluded too. boundary zones (dashed trust regions meant to wrap nodes) and
// iso_text labels carry no solid footprint and are skipped.
//
// Everything is a Warning: an intentional isometric stair/stack legitimately
// overlaps in plan, so a hit is a strong "look at this" signal, not a hard stop.
func PlanFootprintIssues(doc *Document) []Issue { return diagnostics.PlanFootprintIssues(doc) }

// Readability scores a parsed document. It is safe on a raw (unsolved) doc: the
// sub-calls each solve layout on a clone, matching what the renderer paints.
func Readability(doc *Document) ReadabilityReport { return diagnostics.Readability(doc) }

// RenderPlanAnnotated renders the plan view with every crossing and tunnelling
// edge highlighted in red, and returns the scorecard alongside it.
func RenderPlanAnnotated(n *Node, theme *Theme, canvas *Canvas) (string, *PlanReport) {
	return diagnostics.RenderPlanAnnotated(n, theme, canvas)
}

// RoundedSideIgnoredIssues warns when an explicit solid palette.right is set on a
// part that renders ROUNDED (cornerRadius >= the band threshold, including the
// default-rounded group/boundary slab). The rounded renderer (iso25d/rounded.go)
// collapses the two side walls into one band whose colour comes from top + left
// (left = the band's bottom stop); it never reads the solid right face — so a
// right colour the author set is silently dropped. This is the negative feedback
// for that footgun: set cornerRadius:0 for distinct left/right faces, or fold the
// colour into palette.left / a side gradient.
func RoundedSideIgnoredIssues(doc *Document) []Issue {
	return diagnostics.RoundedSideIgnoredIssues(doc)
}

// SeverityError is part of the public iso-topology API.
const SeverityError = model.SeverityError

// SeverityWarning is part of the public iso-topology API.
const SeverityWarning = model.SeverityWarning

// UnknownKeyIssues strict-decodes the YAML source and reports keys that match
// no struct field — the misspellings (style.palett, geom.with, effects.
// cornerRadious) that a lenient decode silently drops, the single largest
// class of invisible agent mistakes. Each is a warning (the document still
// renders, just missing that key's effect) carrying the source line and a
// nearest-field suggestion.
//
// Returns nil for JSON or anything that isn't a clean YAML type-mismatch
// (Parse already reports true syntax errors); this is a purely additive lint
// over otherwise-valid YAML, so it never blocks a render.
func UnknownKeyIssues(data []byte) []Issue { return diagnostics.UnknownKeyIssues(data) }

// Validate is part of the public iso-topology API.
func Validate(doc *Document) []Issue { return diagnostics.Validate(doc) }

// VisualContrastIssues checks colour contrast ratios:
//
//   - top face fill vs label text colour (< 3.0 → warning)
//   - top face fill vs canvas background (< 1.5 → warning)
//   - group/boundary top fill vs direct child top fill (< 1.3 → warning)
//   - iso:// icon with default ink on a dark top fill (luminance < 0.18, no /light or /RRGGBB suffix → warning)
//
// It also appends cloudFaceIssues — the cloud-specific "right face is dropped"
// lint — so cloud styling feedback rides the same wired entry point.
func VisualContrastIssues(doc *Document) []Issue { return diagnostics.VisualContrastIssues(doc) }

// VisualLint catches geometry problems pure structural validation can't: after
// solving layout/place into concrete positions, it flags atomic parts in
// DIFFERENT containers whose 3-D solids interpenetrate. The same-container case
// is already covered by the layout solver's sibling-overlap check; this adds
// the cross-container collisions — a `place`/`offset` that lands one group's
// part inside another group's part — that the sibling check structurally
// cannot see.
//
// It reports WORLD-space interpenetration, not iso screen-overlap: two solids
// occupying the same physical space is always a mistake, whereas parts that
// merely overlap on screen are usually intentional depth layering. That keeps
// the lint quiet on well-formed scenes — it stays silent on every bundled
// sample — so an agent can treat a hit as a real "fix this" signal.
func VisualLint(doc *Document) []Issue { return diagnostics.VisualLint(doc) }
