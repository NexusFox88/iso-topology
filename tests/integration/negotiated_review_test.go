package integration_test

import (
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/engine"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"testing"
	"time"
)

// Render the unchanged, maintained architectures. Artifacts are opt-in and
// isolated under ignored tmp; the test always checks source and edge identity.
func TestNegotiatedArchitectures(t *testing.T) {
	for _, name := range []string{"ai-platform", "data-fabric", "langchain-app"} {
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile("samples/topology/" + name + "/input.yaml")
			if err != nil {
				t.Fatal(err)
			}
			doc, err := iso.ParseYAML(raw)
			if err != nil {
				t.Fatal(err)
			}
			baseline := iso.RenderScene(doc)
			if doc.Canvas == nil {
				doc.Canvas = &iso.Canvas{}
			}
			doc.Canvas.Routing = "negotiated"
			source, _ := json.Marshal(doc)
			start := time.Now()
			got := iso.RenderScene(doc)
			elapsed := time.Since(start)
			after, _ := json.Marshal(doc)
			if string(source) != string(after) {
				t.Fatal("source mutation")
			}
			if len(got.Routes) != len(baseline.Routes) {
				t.Fatal("lost routes")
			}
			for i, r := range got.Routes {
				b := baseline.Routes[i]
				if r.Index != b.Index || r.From != b.From || r.To != b.To {
					t.Fatal("changed edge identity", i)
				}
			}
			if got.Routing == nil || got.Routing.After.Physical > got.Routing.Before.Physical {
				t.Fatal("physical regression")
			}
			t.Logf("render=%s status=%s work=%d before=%+v after=%+v", elapsed, got.Routing.Status, got.Routing.Operations, got.Routing.Before, got.Routing.After)
			if os.Getenv("ISO_EDA_REVIEW") != "" {
				dir := "tmp/eda-routing/review/" + name
				if err = os.MkdirAll(dir, 0755); err != nil {
					t.Fatal(err)
				}
				for n, s := range map[string]string{"baseline.svg": baseline.SVG, "negotiated.svg": got.SVG} {
					if err = os.WriteFile(filepath.Join(dir, n), []byte(s), 0644); err != nil {
						t.Fatal(err)
					}
				}
				report, _ := json.MarshalIndent(got.Routing, "", "  ")
				os.WriteFile(filepath.Join(dir, "routing.json"), report, 0644)
			}
		})
	}
}

func TestNegotiatedComplexReading(t *testing.T) {
	for _, name := range []string{"data-ai", "commerce"} {
		t.Run(name, func(t *testing.T) {
			raw, e := os.ReadFile("tests/integration/testdata/negotiated/" + name + ".yaml")
			if e != nil {
				t.Fatal(e)
			}
			doc, e := iso.ParseYAML(raw)
			if e != nil {
				t.Fatal(e)
			}
			start := time.Now()
			design, e := iso.DesignScene(doc, iso.DesignOptions{Width: 960})
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("design=%s routes=%d report=%+v", time.Since(start), len(design.Scene.Routes), design.Scene.Routing.After)
			if len(design.Scene.Routes) != len(doc.Scene().Connectors) {
				t.Fatal("lost routes")
			}
			for i, r := range design.Scene.Routes {
				c := doc.Scene().Connectors[i]
				if r.Index != i || r.From != c.From || r.To != c.To {
					t.Fatal("identity changed", i)
				}
			}
			reopened, e := iso.DesignScene(doc, iso.DesignOptions{Previous: &design.State})
			if e != nil || reopened.Scene.SVG != design.Scene.SVG {
				if reopened.Scene.Routing != nil {
					t.Logf("reopen=%+v candidate %s -> %s, positions equal %v", reopened.Scene.Routing.After, design.Candidate, reopened.Candidate, reflect.DeepEqual(design.State.Positions, reopened.State.Positions))
				}
				for key, prev := range design.State.Routes {
					next := reopened.State.Routes[key]
					if !reflect.DeepEqual(prev, next) {
						t.Logf("route %s -> %s changed: %v -> %v", prev.From, prev.To, prev.World, next.World)
						break
					}
				}
				t.Fatal("complex reopen changed drawing", e)
			}
			q := design.Scene.Routing
			if q.After.Physical != 0 || q.After.Capacity != 0 || q.After.Crossings >= q.Before.Crossings || q.After.Overlap >= q.Before.Overlap || q.After.Labels > q.Before.Labels {
				t.Fatalf("coordination regression: %+v -> %+v", q.Before, q.After)
			}
			// Moving an existing child must not launch an insertion search for
			// the parent whose measured bounds changed as a consequence.
			id := doc.Scene().Parts[0].Parts[0].ID
			_, moved, err := engine.ApplyDesignOpFromResult("yaml", raw, iso.EditOp{Kind: "move", Target: "node", ID: id, DWX: 12, DWY: 6}, iso.DesignOptions{Width: 960, Previous: &design.State}, design)
			if err != nil {
				t.Fatal(err)
			}
			if moved.Candidates != 1 || len(moved.Scene.Routes) != len(design.Scene.Routes) {
				t.Fatalf("drag produced %d layout candidates and %d routes", moved.Candidates, len(moved.Scene.Routes))
			}
			for i, r := range moved.Scene.Routes {
				old := design.Scene.Routes[i]
				if r.Index != old.Index || r.From != old.From || r.To != old.To {
					t.Fatal("drag changed edge", i)
				}
			}
			if os.Getenv("ISO_EDA_REVIEW") != "" {
				dir := "tmp/eda-routing/review/" + name
				os.MkdirAll(dir, 0755)
				os.WriteFile(filepath.Join(dir, "negotiated.svg"), []byte(design.Scene.SVG), 0644)
				project, _ := json.MarshalIndent(iso.DesignProject{Version: 1, Source: string(raw), State: design.State}, "", "  ")
				os.WriteFile(filepath.Join(dir, "diagram.isotopo.json"), project, 0644)
				report, _ := json.MarshalIndent(design.Report, "", "  ")
				os.WriteFile(filepath.Join(dir, "report.json"), report, 0644)
			}
		})
	}
}

// Run explicitly with ISO_EDA_BENCH=1. Keep timings out of correctness gates.
func TestNegotiatedTimings(t *testing.T) {
	if os.Getenv("ISO_EDA_BENCH") == "" {
		t.Skip("opt-in measurements")
	}
	for _, name := range []string{"data-ai", "commerce"} {
		raw, err := os.ReadFile("tests/integration/testdata/negotiated/" + name + ".yaml")
		if err != nil {
			t.Fatal(err)
		}
		doc, err := iso.ParseYAML(raw)
		if err != nil {
			t.Fatal(err)
		}
		id := doc.Scene().Parts[0].Parts[0].ID
		var base iso.DesignResult
		for _, mode := range []string{"full", "local"} {
			var samples, alloc []int
			for i := 0; i < 10; i++ {
				if mode == "full" && i > 0 && os.Getenv("ISO_EDA_LOCAL_ONLY") != "" {
					break
				}
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				var d iso.DesignResult
				if mode == "full" {
					d, err = iso.DesignScene(doc, iso.DesignOptions{Width: 960})
					base = d
				} else {
					_, d, err = engine.ApplyDesignOpFromResult("yaml", raw, iso.EditOp{Kind: "move", Target: "node", ID: id, DWX: 12, DWY: 6}, iso.DesignOptions{Width: 960, Previous: &base.State}, base)
				}
				elapsed := time.Since(start)
				runtime.ReadMemStats(&b)
				if err != nil {
					t.Fatal(err)
				}
				samples = append(samples, int(elapsed.Milliseconds()))
				alloc = append(alloc, int((b.TotalAlloc-a.TotalAlloc)>>20))
				if i == 0 {
					r := d.Scene.Routing
					t.Logf("%s %s %d candidates %d coord %d search %d changes", name, mode, d.Candidates, r.Operations, r.SearchOperations, r.After.Changes)
				}
			}
			if len(samples) < 10 {
				continue
			}
			sort.Ints(samples)
			sort.Ints(alloc)
			t.Logf("%s %s p50/p95 ms %d/%d allocated MiB %d/%d", name, mode, samples[4], samples[9], alloc[4], alloc[9])
		}
	}
}
