package engine

import (
	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/editing"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// BuildRenderReport assembles the report for the current scene state: R plus
// breakdown, and every label/caption occlusion located — with a padding patch
// attached to each in-group caption-ride (the value the repair loop converges
// to, so applying it is guaranteed to clear the ride).
func BuildRenderReport(doc *model.Document) diagnostics.RenderReport {
	_, report := RenderSceneWithReport(doc)
	return report
}

func buildRenderReport(doc *model.Document, observed render.SceneResult) diagnostics.RenderReport {
	rep := diagnostics.RenderReport{Readability: diagnostics.ReadabilityObserved(doc, &observed), ScreenLabels: observed.ScreenLabels}
	if doc == nil {
		return rep
	}
	rep.ContentFits = diagnostics.ContentFits(doc)
	rep.Defects = append(rep.Defects, diagnostics.ContentCompositionDefects(rep.ContentFits)...)
	for _, observation := range rep.ContentFits {
		if issue, ok := diagnostics.ContentFitIssue(observation); ok {
			rep.Defects = append(rep.Defects, diagnostics.ReportDefect{Kind: "content-fit", Severity: string(issue.Severity), Location: observation.Path, Message: issue.Message})
		}
	}
	var pad map[string]float64
	for _, is := range diagnostics.LabelOcclusionIssues(doc) {
		d := diagnostics.ReportDefect{Severity: string(is.Severity), Message: is.Message}
		if m := diagnostics.CaptionOcclRe.FindStringSubmatch(is.Message); m != nil {
			// The repair simulation only supplies caption padding patches.
			// Plan reports and reports without caption rides do not use it.
			if pad == nil {
				pad = captionPatchValues(doc)
			}
			d.Kind = "caption-occlusion"
			label := m[1]
			d.Location = groupTarget(doc, label)
			if v, ok := pad[label]; ok {
				d.Patch = &diagnostics.Patch{Target: d.Location, Field: "layout.padding", Value: v}
			}
		} else {
			// A label covered by a node from another module — the screen-space
			// neighbour-label class. Located, but no reliable auto-patch yet (L4).
			d.Kind = "neighbour-occlusion"
		}
		rep.Defects = append(rep.Defects, d)
	}
	return rep
}

// captionPatchValues simulates the repair loop on a clone and reads the front
// padding each caption-ride group converged to, keyed by group label — the
// patch value that clears that group's ride.
func captionPatchValues(doc *model.Document) map[string]float64 {
	clone := scene.CloneDocParts(doc)
	editing.RepairScene(clone)
	out := map[string]float64{}
	scene.WalkParts(clone, func(p *model.CompositePart) {
		if p.Label != "" && p.Layout != nil && p.Layout.Padding != nil {
			out[p.Label] = *p.Layout.Padding
		}
	})
	return out
}

// groupTarget returns the id of the group carrying the given label (so a patch
// targets it precisely), falling back to the label itself.
func groupTarget(doc *model.Document, label string) string {
	target := label
	scene.WalkParts(doc, func(p *model.CompositePart) {
		if p.Label == label && p.ID != "" {
			target = p.ID
		}
	})
	return target
}
