package isotopo

import (
	diagnostics "github.com/MarkovWangRR/iso-topology/internal/diagnostics"
	editing "github.com/MarkovWangRR/iso-topology/internal/editing"
)

// ApplyOp applies a direct-manipulation edit to DSL text and re-renders it:
// newSrc is the rewritten document (comments and formatting preserved), svg and
// issues are RenderSource of that result. The operation is stateless — newSrc
// is a pure function of (format, src, op). err is non-nil only when the op
// itself can't be applied (e.g. the target id isn't in the source).
func ApplyOp(format string, src []byte, op EditOp) ([]byte, string, []Issue, error) {
	return editing.ApplyOp(format, src, op)
}

// ApplyOpText applies an edit and returns ONLY the rewritten DSL text — the
// comment-preserving transform, without rendering. Embedders that render
// separately (or with a non-default layout engine) use this.
func ApplyOpText(format string, src []byte, op EditOp) ([]byte, error) {
	return editing.ApplyOpText(format, src, op)
}

// ApplyReadableProfile turns a scene into a legibility-first "documentation"
// render (issue #11). It is the one-switch bundle behind `isotopo render
// --readable`: instead of asking authors to combine several knobs, it layers
// readability defaults over whatever theme the scene already uses.
//
// It is OPT-IN and conservative — it only fills gaps the author left blank, so a
// scene that has already made a choice (explicit label orientation, colors,
// padding) keeps it:
//
//   - Labels default to screen orientation (flat, upright) with a canvas-aware
//     contrast chip, so text is legible on any background and fill — the single
//     biggest readability win over sheared on-face text.
//   - A canvas padding floor gives the scene breathing room.
//
// Contrast auto-repair (#8) still runs in the normal render path on top of this.
func ApplyReadableProfile(doc *Document) { editing.ApplyReadableProfile(doc) }

// ComposeScene aligns off-track parts in every composite node of the doc,
// mutating offsets in place. Returns a human/agent-readable fix list in the
// RepairAndReport style.
func ComposeScene(doc *Document) []string { return editing.ComposeScene(doc) }

// same detail form. Stateless: a pure function of (format, src, kind, id, ci).
func Fields(format string, src []byte, kind string, id string, ci int) ([]Field, error) {
	return editing.Fields(format, src, kind, id, ci)
}

// LocalizeFields returns a copy of fs with the visible copy localized for the
// Studio UI language. lang=="zh" translates everything; otherwise the English
// group keys are tidied into friendly titles. The input is not mutated.
func LocalizeFields(fs []Field, lang string) []Field { return editing.LocalizeFields(fs, lang) }

// MarkRepairable flags every issue in `before` that no longer appears in
// `after` (the validation of a repaired clone) as auto-repairable, so agents
// and humans can tell "this warning will be fixed by `isotopo repair --write`
// (and is already auto-fixed at render time)" apart from issues that need a
// hand edit. Matching is exact on severity+path+message.
func MarkRepairable(before []Issue, after []Issue) []Issue {
	return diagnostics.MarkRepairable(before, after)
}

// RenderSource validates and renders a DSL document to one topology SVG. Parse
// and validation errors are returned as Issues (with an error-severity entry),
// not as err — err is reserved for future I/O paths and is currently always nil.
// The layout engine is the default (dagre); d2 auto-layout honours it, YAML/JSON
// have no layout step.
func RenderSource(format string, src []byte) (string, []Issue, error) {
	return editing.RenderSource(format, src)
}

// RepairAndReport runs the projection-repair loop and returns the iteration
// count plus a human/agent-readable list of what it cleared (occlusions that
// vanished, overlap pairs that were separated). Side-effect-free measurement:
// the defect snapshots are taken via the clone-based detectors. This is the L1
// "what I fixed" report of the agent-loop harness plan.
func RepairAndReport(doc *Document) (int, []string) { return editing.RepairAndReport(doc) }

// RepairScene is the Phase-1 projection-repair loop (docs/design/layout-engine-
// master-plan.md): it measures the rendered scene and locally repairs the
// defects that only exist in the projected output, re-checking each round until
// the scene is clean or a budget is hit — "optimize in the space you render".
// Repaired defect classes:
//   - caption clearance: a group label ridden by its front-most child → widen
//     the group's front padding;
//   - node overlap: two sibling footprints collide — at the top level AND
//     (WS-G) inside each group — → push them apart;
//   - routing (WS-G): an orthogonal connector crossing another edge or
//     tunnelling a node → escalate it to routing:"orthogonal2", kept only on
//     strict measured improvement (repair_routing.go).
//
// It is a strict no-op on an already-clean scene (0 iterations, byte-identical
// output), so it is safe to run unconditionally. Returns the doc and iteration
// count.
func RepairScene(doc *Document) (*Document, int) { return editing.RepairScene(doc) }

// RepairSource runs the projection-repair loop (RepairScene) against the
// document parsed from src and persists the repairs BACK into the source text,
// comment-preserved — closing the loop that render-time repair leaves open:
// without this, `render` silently fixes occlusions/overlaps/contrast in memory
// on every run while `validate` keeps warning about them forever, because the
// author's file never learns about the fix.
//
// Mechanics: the doc is parsed twice; one copy is repaired; the two part trees
// are diffed field-by-field; each difference becomes a set-field edit op
// applied through ApplyOpText, so comments and formatting survive exactly as
// they do for Studio edits. By construction, loading the persisted source
// reproduces the repaired document state — persistence cannot behave
// differently from what `render` already draws today.
//
// Only YAML sources are supported: a .d2 file's geometry is generated by
// auto-layout, so there is nothing stable to write a repair into.
//
// Returns the new source (== src when nothing needed repair), the fix list
// from RepairAndReport, and an error only for parse/apply failures.
func RepairSource(lang string, src []byte) ([]byte, []string, error) {
	return editing.RepairSource(lang, src)
}

// RepairSourceWithOptions is RepairSource with pass selection.
func RepairSourceWithOptions(lang string, src []byte, opts RepairOptions) ([]byte, []string, error) {
	return editing.RepairSourceWithOptions(lang, src, opts)
}
