package diagnostics

import (
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
)

// ReadabilityReport is the per-scene breakdown plus the scalar score R∈[0,1].
type ReadabilityReport struct {
	Occlusions int `json:"occlusions"` // iso-screen label/caption occlusions
	// BodyOcclusions (WS-H) counts nodes whose projected silhouette is
	// substantially painted over by a nearer body (BodyOcclusions in
	// occlusion.go) — the master plan's last Phase-1 open occlusion class.
	BodyOcclusions int     `json:"body_occlusions"`
	Crossings      int     `json:"crossings"`
	Tunnels        int     `json:"tunnels"`  // edges routed through an unrelated node
	Overlaps       int     `json:"overlaps"` // node footprints that collide
	Bends          int     `json:"bends"`
	Length         float64 `json:"length"`
	Cost           float64 `json:"cost"`  // weighted sum (0 = ideal)
	Score          float64 `json:"score"` // R = 1/(1+cost) ∈ (0,1], 1 = ideal
}

// Readability weights — occlusion dominates (it destroys readability outright),
// then tunnelling/overlap (a node or edge in the wrong place), then crossings,
// then route complexity, with length as a negligible tiebreak. Calibrated
// further against the benchmark corpus in later Phase-0 iterations.
const (
	WOcclusion = 5.0
	// A mostly-hidden node body is as destructive as a hidden caption — the
	// reader cannot see the node at all — and it is the same height-induced,
	// iso-only defect family, so it carries the same weight as wOcclusion.
	// Threshold 0.4 (occlusion.go) keeps the term at zero on the whole
	// shipped corpus, so existing R values only move on genuinely-buried scenes.
	WBodyOcclusion = 5.0
	WOverlap       = 4.0
	WTunnel        = 3.0
	WCrossing      = 1.0
	// Orthogonal edges inherently bend (1–2 per edge) — that is normal and
	// readable, so bends are only a faint tiebreak, never enough to rank a clean
	// flow below a broken scene.
	WBend = 0.02
	// Length scales with scene SIZE, not quality, so it must stay a negligible
	// tiebreak — never enough to rank a larger clean scene below a broken one.
	WLength = 0.0001
)

// Readability scores a parsed document. It is safe on a raw (unsolved) doc: the
// sub-calls each solve layout on a clone, matching what the renderer paints.
func Readability(doc *model.Document) ReadabilityReport {
	return ReadabilityObserved(doc, nil)
}

// ReadabilityObserved consumes routes from the same submitted document. A nil
// observation retains the standalone evaluator; top views retain iso scoring.
func ReadabilityObserved(doc *model.Document, observed *render.SceneResult) ReadabilityReport {
	var r ReadabilityReport
	if doc == nil {
		r.Score = 1
		return r
	}
	if scene := doc.Scene(); scene != nil {
		if ev := evaluateIsoObserved(scene, doc.Theme, doc.Canvas, RouteSourceCollector, nil, observed); ev != nil {
			r.Crossings = ev.Crossings
			r.Tunnels = ev.EdgesThroughNodes
			r.Overlaps = ev.NodeOverlaps
			r.Bends = ev.TotalBends
			r.Length = ev.TotalEdgeLen
			r.BodyOcclusions = ev.BodyOcclusions
		}
	}
	r.Occlusions = len(LabelOcclusionIssues(doc))

	r.Cost = WOcclusion*float64(r.Occlusions) +
		WBodyOcclusion*float64(r.BodyOcclusions) +
		WOverlap*float64(r.Overlaps) +
		WTunnel*float64(r.Tunnels) +
		WCrossing*float64(r.Crossings) +
		WBend*float64(r.Bends) +
		WLength*r.Length
	r.Score = 1.0 / (1.0 + r.Cost)
	return r
}

// ContrastIssueCount counts labels flagged below the text/fill contrast
// threshold — the before/after metric for the contrast-repair pass.
func ContrastIssueCount(doc *model.Document) int {
	n := 0
	for _, is := range VisualContrastIssues(doc) {
		if strings.Contains(is.Message, "low contrast between top fill") {
			n++
		}
	}
	return n
}

// OcclusionMessages snapshots the current label/caption occlusions as a set,
// trimmed to the defect phrase (before the em-dash rationale) so before/after
// comparison is stable.
func OcclusionMessages(doc *model.Document) map[string]bool {
	out := map[string]bool{}
	for _, is := range LabelOcclusionIssues(doc) {
		msg := is.Message
		if i := strings.Index(msg, " — "); i >= 0 {
			msg = msg[:i]
		}
		out[msg] = true
	}
	return out
}
