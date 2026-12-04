package integration_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

// Architecture-only holdouts: no coordinates, layout directives, theme tuning
// or sample-name branches. Keep these inputs fixed when changing the engine.
func TestDesignArchitectureHoldouts(t *testing.T) {
	for _, name := range []string{"saas", "pipeline", "deployment"} {
		t.Run(name, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join("tests/integration/testdata/design", name+".yaml"))
			if err != nil {
				t.Fatal(err)
			}
			doc, err := iso.ParseYAML(source)
			if err != nil {
				t.Fatal(err)
			}
			result, err := iso.DesignScene(doc, iso.DesignOptions{Width: 960})
			if err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join("tmp/art-direction/holdouts", name)
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "topology.svg"), []byte(result.Scene.SVG), 0644); err != nil {
				t.Fatal(err)
			}
			report, _ := json.MarshalIndent(result.Report, "", "  ")
			os.WriteFile(filepath.Join(dir, "report.json"), report, 0644)
			t.Logf("candidate=%s trials=%d readability=%+v defects=%+v", result.Candidate, result.Candidates, result.Report.Readability, result.Report.Defects)
			r := result.Report.Readability
			if r.Occlusions+r.BodyOcclusions+r.Tunnels+r.Overlaps != 0 {
				t.Errorf("critical visual defect: %+v", r)
			}
			if len(result.Scene.Routes) != len(doc.Scene().Connectors) {
				t.Fatal("lost relationships")
			}
			reopen, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &result.State})
			if err != nil || reopen.Scene.SVG != result.Scene.SVG {
				t.Error("save/reopen changed design", err)
			}
		})
	}
}

func TestDesignSimpleChainArrowSpace(t *testing.T) {
	source := `nodes:
  scene:
    shape: composite
    parts:
      - {id: user, shape: rectangle, label: Client}
      - {id: api, shape: rectangle, label: Public API}
      - {id: db, shape: cylinder, label: Database}
    connectors:
      - {from: user, to: api, routing: orthogonal}
      - {from: api, to: db, routing: orthogonal}
`
	doc, _ := iso.ParseYAML([]byte(source))
	result, err := iso.DesignScene(doc, iso.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%s %+v", result.Candidate, result.Report.Defects)
	os.MkdirAll("tmp/art-direction/holdouts/simple-chain", 0755)
	os.WriteFile("tmp/art-direction/holdouts/simple-chain/topology.svg", []byte(result.Scene.SVG), 0644)
	for _, d := range result.Report.Defects {
		if d.Kind == "connector-space" {
			t.Error(d.Message)
		}
	}
}

func TestDesignBatchChangesPreserveUnaffectedRegions(t *testing.T) {
	for _, nested := range []bool{false, true} {
		name := "root"
		if nested {
			name = "nested"
		}
		t.Run(name, func(t *testing.T) {
			source := []byte(designMicroservices)
			if nested {
				var err error
				source, err = os.ReadFile("tests/integration/testdata/design/deployment.yaml")
				if err != nil {
					t.Fatal(err)
				}
			}
			doc, err := iso.ParseYAML(source)
			if err != nil {
				t.Fatal(err)
			}
			before, err := iso.DesignScene(doc, iso.DesignOptions{})
			if err != nil {
				t.Fatal(err)
			}
			parts := &doc.Scene().Parts
			from := "events"
			if nested {
				for _, p := range doc.Scene().Parts {
					if p.ID == "services" {
						parts = &p.Parts
					}
				}
			}
			for _, item := range []struct{ id, shape string }{{"audit", "rectangle"}, {"cache_new", "cylinder"}, {"notify", "rectangle"}} {
				*parts = append(*parts, &iso.CompositePart{ID: item.id, Shape: item.shape, Label: item.id})
				doc.Scene().Connectors = append(doc.Scene().Connectors, &iso.Connector{From: from, To: item.id, Routing: "orthogonal"})
			}
			after, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &before.State})
			if err != nil {
				t.Fatal(err)
			}
			for id, old := range before.State.Positions {
				p := after.State.Positions[id]
				if nested && id == "services" {
					continue
				} // The edited group's boundary may grow and move; its children retain their local arrangement.
				if p.X != old.X || p.Y != old.Y || p.Z != old.Z {
					t.Errorf("batch insertion moved existing %s: %+v -> %+v", id, old, p)
				}
			}
			r := after.Report.Readability
			t.Logf("candidates=%d movement=%v quality=%+v", after.Candidates, after.Movement, r)
			if r.Occlusions+r.BodyOcclusions+r.Tunnels+r.Overlaps != 0 {
				t.Errorf("batch insertion created critical defect: %+v", r)
			}
			dir := "tmp/art-direction/holdouts/batch-" + name
			os.MkdirAll(dir, 0755)
			os.WriteFile(filepath.Join(dir, "topology.svg"), []byte(after.Scene.SVG), 0644)
			reopened, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &after.State})
			if err != nil || reopened.Scene.SVG != after.Scene.SVG {
				t.Error("batch edit did not replay", err)
			}
		})
	}
}

// Larger architecture inputs use no coordinates or layout directives. At narrow
// widths the display report must expose the reading limit, never hide labels.
func TestDesignLargerArchitectures(t *testing.T) {
	for _, size := range []int{12, 30} {
		for _, kind := range []string{"tree", "pipeline"} {
			t.Run(fmt.Sprintf("%s-%d", kind, size), func(t *testing.T) {
				root := &iso.Node{Shape: "composite"}
				for i := 0; i < size; i++ {
					id := fmt.Sprintf("node%d", i)
					shape := "rectangle"
					if i%5 == 4 {
						shape = "cylinder"
					}
					root.Parts = append(root.Parts, &iso.CompositePart{ID: id, Shape: shape, Label: fmt.Sprintf("Service %d", i)})
					if i > 0 {
						parent := i - 1
						if kind == "tree" {
							parent = (i - 1) / 3
						}
						root.Connectors = append(root.Connectors, &iso.Connector{From: fmt.Sprintf("node%d", parent), To: id, Routing: "orthogonal"})
					}
				}
				doc := &iso.Document{Nodes: map[string]*iso.Node{"scene": root}}
				result, err := iso.DesignScene(doc, iso.DesignOptions{Width: 960})
				if err != nil {
					t.Fatal(err)
				}
				r := result.Report.Readability
				t.Logf("candidate=%s trials=%d q=%+v display=%+v", result.Candidate, result.Candidates, r, result.Report.Display)
				if r.Occlusions+r.BodyOcclusions+r.Tunnels+r.Overlaps != 0 {
					t.Errorf("critical defect: %+v", r)
				}
				if len(result.Scene.Routes) != size-1 || len(result.State.Positions) != size {
					t.Fatal("lost architecture")
				}
				if result.Report.Display == nil {
					t.Fatal("missing final-size observation")
				}
				dir := fmt.Sprintf("tmp/art-direction/holdouts/%s-%d", kind, size)
				os.MkdirAll(dir, 0755)
				os.WriteFile(filepath.Join(dir, "topology.svg"), []byte(result.Scene.SVG), 0644)
			})
		}
	}
}
