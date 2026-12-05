// bench-data-ai renders intentionally demanding reference architectures. An
// explicit manifest selects advanced appearances; ordinary input stays untouched.
// Reports record defects, not a self-awarded visual-quality pass.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/pprof"
	"sort"
	"strings"
	"time"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/nodecraft"
	"github.com/NexusFox88/iso-topology/meshasset"
	"github.com/NexusFox88/iso-topology/textmetrics"
	yaml "gopkg.in/yaml.v3"
)

type scenario struct {
	ID                   string            `json:"id"`
	Title                string            `json:"title"`
	Purpose              string            `json:"purpose"`
	Nodes                int               `json:"nodes"`
	Edges                int               `json:"edges"`
	Appearances          map[string]string `json:"appearances"`
	GeneratedAppearances map[string]string `json:"generated_appearances,omitempty"`
}
type observation struct {
	Case           string         `json:"case"`
	Variant        string         `json:"variant"`
	Nodes          int            `json:"nodes"`
	Edges          int            `json:"edges"`
	SubmittedEdges int            `json:"submitted_edges"`
	MissingEdges   []int          `json:"missing_edges,omitempty"`
	DurationMS     int64          `json:"duration_ms"`
	Candidate      string         `json:"candidate"`
	Movement       float64        `json:"movement"`
	Defects        map[string]int `json:"defects"`
	SVG            string         `json:"svg"`
	Review         string         `json:"visual_review"`
}

func fatal(e error) {
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
func save(path string, v any) {
	b, e := json.MarshalIndent(v, "", "  ")
	fatal(e)
	fatal(os.WriteFile(path, append(b, '\n'), 0644))
}
func main() {
	out := flag.String("out", "tmp/data-ai-review", "artifact directory")
	only := flag.String("only", "", "one scenario ID")
	mutations := flag.Bool("mutations", false, "also add and remove an audit sink using saved layout state")
	raster := flag.Bool("raster", true, "render 320, 576 and 1600px PNGs using resvg")
	variantOnly := flag.String("variant", "", "ordinary, advanced or generated; empty renders ordinary and offline presets")
	profile := flag.String("cpuprofile", "", "write a CPU profile for a controlled single-case run")
	flag.Parse()
	if *profile != "" {
		f, e := os.Create(*profile)
		fatal(e)
		defer f.Close()
		fatal(pprof.StartCPUProfile(f))
		defer pprof.StopCPUProfile()
	}
	if *variantOnly != "" && *variantOnly != "ordinary" && *variantOnly != "advanced" && *variantOnly != "generated" {
		fatal(fmt.Errorf("unknown variant %q", *variantOnly))
	}
	root := "development/visual-benchmarks/data-ai"
	raw, e := os.ReadFile(filepath.Join(root, "manifest.json"))
	fatal(e)
	var cases []scenario
	fatal(json.Unmarshal(raw, &cases))
	fatal(os.MkdirAll(*out, 0755))
	font := filepath.Join(*out, "review-font.ttf")
	fatal(os.WriteFile(font, textmetrics.ResolveBuiltin("Source Sans Pro", "600").Bytes(), 0644))
	var results []observation
	variants := []string{"ordinary", "advanced"}
	if *variantOnly != "" {
		variants = []string{*variantOnly}
	}
	var program []byte
	generated := map[string]meshasset.Asset{}
	for _, c := range cases {
		if *only != "" && *only != c.ID {
			continue
		}
		source, e := os.ReadFile(filepath.Join(root, c.ID+".yaml"))
		fatal(e)
		for _, variant := range variants {
			assignments := c.Appearances
			if variant == "generated" {
				assignments = c.GeneratedAppearances
				if len(assignments) == 0 {
					continue
				}
			}
			authored := append([]byte(nil), source...)
			ids := make([]string, 0, len(assignments))
			for id := range assignments {
				ids = append(ids, id)
			}
			sort.Strings(ids)
			if variant == "advanced" || variant == "generated" {
				for _, id := range ids {
					var asset meshasset.Asset
					if variant == "generated" {
						recipePath := assignments[id]
						var cached bool
						asset, cached = generated[recipePath]
						if !cached {
							if program == nil {
								program, e = nodecraft.LoadRuntime(context.Background())
								fatal(e)
							}
							recipe, e := os.ReadFile(filepath.Join(root, recipePath))
							fatal(e)
							asset, e = nodecraft.Build(context.Background(), program, nodecraft.Request{Name: strings.TrimSuffix(filepath.Base(recipePath), ".pipe"), Recipe: string(recipe)})
							fatal(e)
							generated[recipePath] = asset
						}
					} else {
						asset, e = nodecraft.Builtin(assignments[id])
						fatal(e)
					}
					encoded, e := json.Marshal(asset)
					fatal(e)
					authored, e = iso.ApplyOpText("yaml", authored, iso.EditOp{Kind: "set-appearance", Target: "node", ID: id, Fields: map[string]string{"asset": string(encoded)}})
					fatal(e)
				}
			}
			render := func(name string, src []byte, previous *iso.LayoutState) iso.DesignResult {
				started := time.Now()
				doc, e := iso.ParseYAML(src)
				fatal(e)
				result, e := iso.DesignScene(doc, iso.DesignOptions{Purpose: "deployment", Width: 1600, Previous: previous})
				fatal(e)
				dir := filepath.Join(*out, c.ID, name)
				fatal(os.MkdirAll(dir, 0755))
				fatal(os.WriteFile(filepath.Join(dir, "source.yaml"), src, 0644))
				svg := filepath.Join(dir, "topology.svg")
				fatal(os.WriteFile(svg, []byte(result.Scene.SVG), 0644))
				save(filepath.Join(dir, "project.isotopo.json"), iso.DesignProject{Version: 1, Format: "yaml", Source: string(src), State: result.State})
				save(filepath.Join(dir, "report.json"), result.Report)
				save(filepath.Join(dir, "issues.json"), result.Issues)
				defects := map[string]int{}
				for _, d := range result.Report.Defects {
					defects[d.Kind]++
				}
				nodes := 0
				for _, p := range result.Scene.Model {
					if !p.Container {
						nodes++
					}
				}
				submitted := map[int]bool{}
				for _, route := range result.Scene.Routes {
					submitted[route.Index] = true
				}
				var missing []int
				for index := range doc.Scene().Connectors {
					if !submitted[index] {
						missing = append(missing, index)
					}
				}
				review := "pending human/agent image inspection; metrics are not acceptance"
				if len(missing) > 0 {
					defects["missing-connector"] = len(missing)
					review = "failed: submitted diagram is missing architecture connections"
				}
				obs := observation{Case: c.ID, Variant: name, Nodes: nodes, Edges: len(doc.Scene().Connectors), SubmittedEdges: len(submitted), MissingEdges: missing, DurationMS: time.Since(started).Milliseconds(), Candidate: result.Candidate, Movement: result.Movement, Defects: defects, SVG: svg, Review: review}
				results = append(results, obs)
				save(filepath.Join(*out, "observations.json"), results)
				b, _ := json.Marshal(obs)
				fmt.Println(string(b))
				if *raster {
					for _, w := range []int{320, 576, 1600} {
						cmd := exec.Command("resvg", "--use-font-file", font, "--width", fmt.Sprint(w), svg, filepath.Join(dir, fmt.Sprintf("review-%d.png", w)))
						output, e := cmd.CombinedOutput()
						if e != nil {
							fatal(fmt.Errorf("raster %s: %w: %s", svg, e, output))
						}
					}
				}
				return result
			}
			initial := render(variant, authored, nil)
			if *mutations {
				doc, e := iso.ParseYAML(authored)
				fatal(e)
				doc.Scene().Parts = append(doc.Scene().Parts, &iso.CompositePart{ID: "audit_archive", Shape: "cylinder", Label: "Audit archive"})
				doc.Scene().Connectors = append(doc.Scene().Connectors, &iso.Connector{From: ids[0], To: "audit_archive", Routing: "orthogonal", Label: "audit events"})
				changed, e := yaml.Marshal(doc)
				fatal(e)
				added := render(variant+"-add", changed, &initial.State)
				render(variant+"-remove", authored, &added.State)
			}
		}
	}
	if len(results) == 0 {
		fatal(fmt.Errorf("no matching scenario %q", strings.TrimSpace(*only)))
	}
}
