package diagnostics

import (
	"github.com/NexusFox88/iso-topology/internal/quality"
	"github.com/NexusFox88/iso-topology/iso25d"
	"testing"
)

func TestStructuredCompositionDetectsFailuresPerObject(t *testing.T) {
	a := ContentFitObservation{NodeID: "scene", PartID: "service", PartIndex: 0, Path: "nodes.scene.parts[0]", Composition: &iso25d.ContentComposition{Shape: "rectangle", AuthoredLines: 3, RenderedLines: 10, ExtraLines: 7, BodyAspect: 2, ProjectedArea: 10000}}
	b := ContentFitObservation{NodeID: "scene", PartID: "peer", PartIndex: 1, Path: "nodes.scene.parts[1]", Composition: &iso25d.ContentComposition{Shape: "rectangle", AuthoredLines: 3, RenderedLines: 3, ProjectedArea: 80000}}
	kinds := map[string]bool{}
	for _, d := range ContentCompositionDefects([]ContentFitObservation{a, b}) {
		kinds[d.Kind] = true
	}
	for _, kind := range []string{"content-fragmentation", "content-tower", "content-weight"} {
		if !kinds[kind] {
			t.Error("undetected", kind)
		}
	}
	before := quality.VisualDefects{}
	AddContentFitDefects(before, []ContentFitObservation{a})
	shifted := a
	shifted.PartIndex = 5
	shifted.Path = "nodes.scene.parts[5]"
	after := quality.VisualDefects{}
	AddContentFitDefects(after, []ContentFitObservation{shifted})
	if !after.NoWorseThan(before) {
		t.Fatal("array insertion changed stable object identity")
	}
	other := a
	other.PartID = "other"
	after = quality.VisualDefects{}
	AddContentFitDefects(after, []ContentFitObservation{other})
	if after.NoWorseThan(before) {
		t.Fatal("another node paid for a new defect")
	}
	a.Composition = &iso25d.ContentComposition{AuthoredLines: 3, RenderedLines: 3}
	if len(ContentCompositionDefects([]ContentFitObservation{a})) != 0 {
		t.Fatal("intentional line breaks falsely flagged")
	}
}
