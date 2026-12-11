package editing_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/input"
	model "github.com/NexusFox88/iso-topology/internal/model"
	scenepkg "github.com/NexusFox88/iso-topology/internal/scene"
)

// sloppyVariant builds a freehand-scattered scene: n parts at pseudo-random
// (deterministic) off-grid offsets, no shared tracks.
func sloppyVariant(seed int) []byte {
	coords := [][2]int{}
	x, y := 13+seed*7, 27+seed*11
	for i := 0; i < 6; i++ {
		coords = append(coords, [2]int{x, y})
		x = (x*73 + 131 + seed*17) % 700
		y = (y*57 + 213 + seed*29) % 800
	}
	var b strings.Builder
	b.WriteString("nodes:\n  scene:\n    shape: composite\n    parts:\n")
	for i, c := range coords {
		fmt.Fprintf(&b, "      - { id: p%d, shape: rectangle, offset: { wx: %d, wy: %d }, geom: { w: 120, d: 90, h: 30 }, label: \"P%d\" }\n", i, c[0], c[1], i)
	}
	return []byte(b.String())
}

// TestComposeLiftsSloppyScenes is the M3 benchmark gate: on freehand-scattered
// scenes the compose pass must lift the composition score by the pre-registered
// margin (+0.15) with ZERO defect regressions, and be idempotent.
func TestComposeLiftsSloppyScenes(t *testing.T) {
	for seed := 0; seed < 3; seed++ {
		src := sloppyVariant(seed)
		before, err := input.Parse(src)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		b := diagnostics.EvaluateComposition(before)
		rb := diagnostics.Readability(before)

		out, fixes, err := editing.RepairSourceWithOptions("yaml", src, editing.RepairOptions{Compose: true})
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if len(fixes) == 0 {
			t.Fatalf("seed %d: compose found nothing on a scattered scene (before align=%.2f)", seed, b.Alignment)
		}
		after, err := input.Parse(out)
		if err != nil {
			t.Fatalf("seed %d: persisted source does not parse: %v", seed, err)
		}
		a := diagnostics.EvaluateComposition(after)
		ra := diagnostics.Readability(after)

		if a.Score < b.Score+0.15 {
			t.Errorf("seed %d: lift too small: %.2f -> %.2f (pre-registered margin +0.15)", seed, b.Score, a.Score)
		}
		if ra.Overlaps > rb.Overlaps || ra.Tunnels > rb.Tunnels || ra.Occlusions > rb.Occlusions {
			t.Errorf("seed %d: defect regression: before {ov:%d tu:%d oc:%d} after {ov:%d tu:%d oc:%d}",
				seed, rb.Overlaps, rb.Tunnels, rb.Occlusions, ra.Overlaps, ra.Tunnels, ra.Occlusions)
		}

		// Idempotence on the persisted result.
		out2, fixes2, err := editing.RepairSourceWithOptions("yaml", out, editing.RepairOptions{Compose: true})
		if err != nil {
			t.Fatalf("seed %d: second pass: %v", seed, err)
		}
		if len(fixes2) != 0 || string(out2) != string(out) {
			t.Errorf("seed %d: compose not idempotent (second pass: %d fixes)", seed, len(fixes2))
		}
	}
}

// TestComposePreservesComments: the persistence path is the comment-preserving
// edit-op machinery — compose must not be the pass that breaks that contract.
func TestComposePreservesComments(t *testing.T) {
	src := []byte(`# top comment
nodes:
  scene:
    shape: composite
    parts:
      # the api box
      - { id: a, shape: rectangle, offset: { wx: 13, wy: 27 },  geom: { w: 120, d: 90, h: 30 }, label: "A" }
      - { id: b, shape: rectangle, offset: { wx: 431, wy: 88 }, geom: { w: 120, d: 90, h: 30 }, label: "B" }
      - { id: c, shape: rectangle, offset: { wx: 197, wy: 411 },geom: { w: 120, d: 90, h: 30 }, label: "C" }
`)
	out, fixes, err := editing.RepairSourceWithOptions("yaml", src, editing.RepairOptions{Compose: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(fixes) == 0 {
		t.Fatal("expected compose fixes")
	}
	if !strings.Contains(string(out), "# top comment") || !strings.Contains(string(out), "# the api box") {
		t.Error("comments lost during compose persistence")
	}
}

// TestComposeNeverCreatesOverlap: a snap whose target track would collide with
// another footprint must be skipped, not applied.
func TestComposeNeverCreatesOverlap(t *testing.T) {
	// b is 20u off a's y-track, but a third part occupies the landing zone:
	// snapping b fully onto the track would overlap it.
	src := []byte(`
nodes:
  scene:
    shape: composite
    parts:
      - { id: a,  shape: rectangle, offset: { wx: 0,   wy: 0 },  geom: { w: 120, d: 90, h: 30 }, label: "A" }
      - { id: mid,shape: rectangle, offset: { wx: 140, wy: 0 },  geom: { w: 120, d: 90, h: 30 }, label: "M" }
      - { id: b,  shape: rectangle, offset: { wx: 150, wy: 110 },geom: { w: 120, d: 90, h: 30 }, label: "B" }
`)
	doc, err := input.Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	before := diagnostics.Readability(doc)
	doc2, _ := input.Parse(src)
	editing.ComposeScene(doc2)
	after := diagnostics.Readability(doc2)
	if after.Overlaps > before.Overlaps {
		t.Errorf("compose created an overlap: %d -> %d", before.Overlaps, after.Overlaps)
	}
}

// Alignment is useful only when it preserves the topology's readability.
// Vary heights and connections as well as offsets: disjoint ground footprints
// alone do not prevent a new projected occlusion or a route through a node.
func TestComposePreservesVisualDefects(t *testing.T) {
	for seed := 0; seed < 24; seed++ {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			doc, err := input.Parse(sloppyVariant(seed))
			if err != nil {
				t.Fatal(err)
			}
			n := doc.Scene()
			for i, p := range n.Parts {
				p.Geom.H = float64(50 + (seed*37+i*71)%220)
			}
			n.Connectors = []*model.Connector{
				{From: "p0", To: "p3", Routing: "orthogonal"},
				{From: "p1", To: "p4", Routing: "orthogonal"},
				{From: "p2", To: "p5", Routing: "orthogonal"},
			}
			before := diagnostics.Readability(doc)
			labels := diagnostics.LabelOcclusionIssues(doc)
			bodyPairs := map[[2]string]float64{}
			for _, oc := range diagnostics.BodyOcclusions(doc) {
				bodyPairs[[2]string{oc.Hidden, oc.Occluder}] = oc.Frac
			}
			editing.ComposeScene(doc)
			after := diagnostics.Readability(doc)
			if after.Occlusions > before.Occlusions || after.BodyOcclusions > before.BodyOcclusions ||
				after.Overlaps > before.Overlaps || after.Tunnels > before.Tunnels || after.Crossings > before.Crossings {
				t.Errorf("alignment introduced a visual defect: before %+v; after %+v", before, after)
			}
			if diff := diagnostics.DiffIssues(labels, diagnostics.LabelOcclusionIssues(doc)); len(diff.New) != 0 {
				t.Errorf("alignment introduced label occlusions even if the count stayed constant: %v", diff.New)
			}
			for _, oc := range diagnostics.BodyOcclusions(doc) {
				if oc.Frac > bodyPairs[[2]string{oc.Hidden, oc.Occluder}]+1e-9 {
					t.Errorf("alignment introduced or worsened a specific body occlusion: %+v", oc)
				}
			}
			first, _ := json.Marshal(doc)
			fixes := editing.ComposeScene(doc)
			second, _ := json.Marshal(doc)
			if len(fixes) != 0 || string(first) != string(second) {
				t.Errorf("repeated composition changed an accepted result: %v", fixes)
			}
		})
	}
}

func TestComposePreservesPlanRoutes(t *testing.T) {
	for seed := 0; seed < 24; seed++ {
		doc, err := input.Parse(sloppyVariant(seed))
		if err != nil {
			t.Fatal(err)
		}
		doc.Canvas = &model.Canvas{Projection: "top"}
		n := doc.Scene()
		n.Connectors = []*model.Connector{
			{From: "p0", To: "p3", Routing: "orthogonal"},
			{From: "p1", To: "p4", Routing: "orthogonal"},
			{From: "p2", To: "p5", Routing: "orthogonal"},
		}
		before := diagnostics.EvaluatePlan(scenepkg.CloneSceneForEval(n), nil, doc.Canvas)
		editing.ComposeScene(doc)
		after := diagnostics.EvaluatePlan(scenepkg.CloneSceneForEval(n), nil, doc.Canvas)
		if after.Crossings > before.Crossings || after.EdgesThroughNodes > before.EdgesThroughNodes || after.NodeOverlaps > before.NodeOverlaps {
			t.Errorf("seed %d: plan route regression: before %+v; after %+v", seed, before, after)
		}
	}
}

func TestComposePreservesPlaceConstrainedOffset(t *testing.T) {
	doc, err := input.Parse(sloppyVariant(4))
	if err != nil {
		t.Fatal(err)
	}
	p := doc.Scene().Parts[1]
	p.Place = &model.Place{RightOf: "p0"}
	before, _ := json.Marshal(p)
	editing.ComposeScene(doc)
	after, _ := json.Marshal(p)
	if string(before) != string(after) {
		t.Fatal("composition must preserve a place-constrained part, including its authored offset")
	}
}

func TestComposeRejectsNewCrossingAndRestoresOffset(t *testing.T) {
	doc, err := input.Parse(sloppyVariant(12))
	if err != nil {
		t.Fatal(err)
	}
	n := doc.Scene()
	for i, p := range n.Parts {
		p.Geom.H = float64(50 + (12*37+i*71)%220)
	}
	n.Connectors = []*model.Connector{
		{From: "p0", To: "p3", Routing: "orthogonal", Elbow: "xFirst"},
		{From: "p1", To: "p4", Routing: "orthogonal", Elbow: "xFirst"},
		{From: "p2", To: "p5", Routing: "orthogonal", Elbow: "xFirst"},
	}
	p := n.Parts[2]
	saved := *p.Offset
	connections, _ := json.Marshal(n.Connectors)
	if fixes := editing.ComposeScene(doc); len(fixes) == 0 {
		t.Fatal("safe alternatives should still improve this scene")
	}
	// Fixed elbow intent keeps this a rollback case even when automatic routing
	// can now repair the same crossing. The previous implementation moved p2
	// by +74 on x, introducing a new
	// crossing. Both rejected trials must restore all coordinates exactly.
	if *p.Offset != saved {
		t.Fatalf("rejected move leaked coordinates: before %+v; after %+v", saved, *p.Offset)
	}
	afterConnections, _ := json.Marshal(n.Connectors)
	if string(connections) != string(afterConnections) {
		t.Fatal("alignment changed connector semantics or styles")
	}
	if r := diagnostics.EvaluateIso(n, doc.Theme, doc.Canvas); r.Crossings != 0 || r.EdgesThroughNodes != 0 {
		t.Fatalf("safe alignment must preserve the initially clear routes: %+v", r)
	}
}

// Automatic routing may avoid the formerly blocking crossing after alignment.
// Judge the submitted geometry, not an obsolete fixed-coordinate expectation.
func TestComposeAutomaticAlignmentKeepsRoutesClear(t *testing.T) {
	doc, err := input.Parse(sloppyVariant(12))
	if err != nil {
		t.Fatal(err)
	}
	n := doc.Scene()
	for i, p := range n.Parts {
		p.Geom.H = float64(50 + (12*37+i*71)%220)
	}
	n.Connectors = []*model.Connector{
		{From: "p0", To: "p3", Routing: "orthogonal"},
		{From: "p1", To: "p4", Routing: "orthogonal"},
		{From: "p2", To: "p5", Routing: "orthogonal"},
	}
	before := diagnostics.SceneVisualDefects(n, doc.Theme, doc.Canvas)
	editing.ComposeScene(doc)
	after := diagnostics.SceneVisualDefects(n, doc.Theme, doc.Canvas)
	if !after.NoWorseThan(before) {
		t.Fatalf("automatic alignment introduced defects: before %v; after %v", before, after)
	}
	if r := diagnostics.EvaluateIso(n, doc.Theme, doc.Canvas); r.Crossings != 0 || r.EdgesThroughNodes != 0 {
		t.Fatalf("automatic alignment must keep submitted routes clear: %+v", r)
	}
}
