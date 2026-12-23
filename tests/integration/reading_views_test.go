package integration_test

import (
	"bytes"
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/provider"
	"math"
	"strings"
	"testing"
)

func TestReadingCoveragePreservesGraphAndReplay(t *testing.T) {
	src := `nodes:
  scene:
    shape: composite
    layout: {mode: auto}
    parts:
      - {id: a, shape: rectangle, label: Request}
      - {id: b, shape: cylinder, label: Journal}
      - {id: isolated, shape: rectangle, label: Offline}
    connectors:
      - {from: a, to: b, label: checkpoint, arrow: triangle}
      - {from: b, to: a, label: recover, arrow: triangle}
`
	source := []byte(src)
	for _, id := range []string{"a", "b", "isolated"} {
		var err error
		source, err = iso.ApplyOpText("yaml", source, iso.EditOp{Kind: "set-appearance", ID: id, Fields: map[string]string{"assembly": nativeAssembly}})
		if err != nil {
			t.Fatal(err)
		}
	}
	doc, err := iso.ParseYAML(source)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := json.Marshal(doc)
	bundle, err := iso.BuildReadingBundle(doc, 960)
	if err != nil {
		t.Fatal(err)
	}
	after, _ := json.Marshal(doc)
	if string(before) != string(after) {
		t.Fatal("detail construction mutated source")
	}
	if !bundle.Complete {
		r, _ := iso.DesignScene(doc, iso.DesignOptions{Width: 960})
		t.Logf("design %s defects %v display %+v", r.Candidate, r.Report.Defects, r.Report.Display.Targets)
	}
	if !bundle.Complete || len(bundle.Nodes) != 3 || len(bundle.Edges) != 2 {
		t.Fatalf("incomplete identity coverage: missing nodes %v, edges %v", bundle.UncoveredNodes, bundle.UncoveredEdges)
	}
	for _, view := range bundle.Views {
		if view.Report.Display.Targets[0].MinimumEmPX < 12 {
			t.Fatal("unreadable detail accepted")
		}
		for _, defect := range view.Report.Defects {
			if strings.Contains(defect.Kind, "unresolved") {
				t.Fatal("unknown geometry accepted")
			}
		}
	}
	reopened, err := iso.ParseYAML(before)
	if err != nil {
		t.Fatal(err)
	}
	replay, err := iso.BuildReadingBundle(reopened, 960)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := json.Marshal(bundle)
	b, _ := json.Marshal(replay)
	if string(a) != string(b) {
		t.Fatal("reading views are not deterministic")
	}
	for i, v := range bundle.Views {
		if v.SVG != replay.Views[i].SVG {
			t.Fatal("replayed geometry differs")
		}
	}
}

func TestReadingRejectsInvalidWidths(t *testing.T) {
	doc, err := iso.ParseYAML([]byte("nodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: a, shape: rectangle, label: A}\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, width := range []float64{0, 159, 10001, math.NaN(), math.Inf(1)} {
		if _, err := iso.BuildReadingBundle(doc, width); err == nil {
			t.Fatalf("accepted width %v", width)
		}
	}
}

func TestReadingParallelEdgesAreCoveredOrExplicitlyUncovered(t *testing.T) {
	doc, err := iso.ParseYAML([]byte(`nodes:
  scene:
    shape: composite
    layout: {mode: auto}
    parts:
      - {id: a, shape: rectangle, label: A}
      - {id: b, shape: rectangle, label: B}
    connectors:
      - {from: a, to: b, label: first}
      - {from: a, to: b, label: second}
      - {from: b, to: a, label: return}
`))
	if err != nil {
		t.Fatal(err)
	}
	b, err := iso.BuildReadingBundle(doc, 960)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Edges) != 3 {
		t.Fatal("parallel edge identity was collapsed")
	}
	missing := map[int]bool{}
	for _, i := range b.UncoveredEdges {
		missing[i] = true
	}
	for i := 0; i < 3; i++ {
		if (len(b.Edges[i]) == 0) != missing[i] {
			t.Fatal("edge silently omitted", i)
		}
	}
	if b.Complete && len(missing) > 0 {
		t.Fatal("false complete coverage")
	}
}

func TestCloudReplicationReadingView(t *testing.T) {
	source, err := provider.Template("aws-dual-az")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := iso.ParseYAML([]byte(source))
	if err != nil {
		t.Fatal(err)
	}
	before, _ := json.Marshal(doc)
	for _, width := range []float64{320, 576, 960, 1440, 1600} {
		bundle, err := iso.BuildReadingBundle(doc, width)
		if err != nil {
			t.Fatal(err)
		}
		if !bundle.Complete || len(bundle.Edges[6]) == 0 {
			t.Fatalf("missing replication detail at %g: nodes %v, edges %v", width, bundle.UncoveredNodes, bundle.UncoveredEdges)
		}
	}
	after, _ := json.Marshal(doc)
	if !bytes.Equal(before, after) {
		t.Fatal("reading view changed the editable diagram")
	}
}
