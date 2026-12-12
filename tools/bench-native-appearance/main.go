// bench-native-appearance exercises generic assembly recipes on unchanged
// architecture graphs. It never inserts authored coordinates or removes edges.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	iso "github.com/NexusFox88/iso-topology"
	"os"
	"path/filepath"
	"time"
)

func main() {
	out := flag.String("out", "tmp/native-assembly-review", "ignored artifact directory")
	width := flag.Float64("width", 960, "actual reading width")
	flag.Parse()
	vocabulary, err := os.ReadFile("development/visual-benchmarks/assembly/visual-vocabulary.yaml")
	must(err)
	recipes, err := iso.ParseYAML(vocabulary)
	must(err)
	for _, name := range []string{"agent-runtime", "streaming-lakehouse", "disaggregated-inference"} {
		source, err := os.ReadFile("development/visual-benchmarks/data-ai/" + name + ".yaml")
		must(err)
		doc, err := iso.ParseYAML(source)
		must(err)
		var ids []string
		var walk func([]*iso.CompositePart)
		walk = func(parts []*iso.CompositePart) {
			for _, p := range parts {
				if p == nil {
					continue
				}
				if len(p.Parts) > 0 {
					walk(p.Parts)
				} else if p.Shape != "group" && p.Shape != "boundary" {
					ids = append(ids, p.ID)
				}
			}
		}
		walk(doc.Scene().Parts)
		edges := len(doc.Scene().Connectors)
		for i, id := range ids {
			data, e := json.Marshal(recipes.Scene().Parts[i%len(recipes.Scene().Parts)].Appearance.Assembly)
			must(e)
			source, e = iso.ApplyOpText("yaml", source, iso.EditOp{Kind: "set-appearance", ID: id, Fields: map[string]string{"assembly": string(data)}})
			must(e)
		}
		doc, err = iso.ParseYAML(source)
		must(err)
		before, err := json.Marshal(doc)
		must(err)
		start := time.Now()
		result, err := iso.DesignScene(doc, iso.DesignOptions{Width: *width})
		must(err)
		if len(result.Scene.Routes) != edges {
			panic("connection count changed")
		}
		overviewTime := time.Since(start)
		bundle, err := iso.BuildReadingBundle(doc, *width)
		must(err)
		after, err := json.Marshal(doc)
		must(err)
		if string(before) != string(after) {
			panic("source document mutated")
		}
		dir := filepath.Join(*out, name)
		must(os.MkdirAll(dir, 0755))
		write := func(name string, v any) {
			data, e := json.MarshalIndent(v, "", "  ")
			must(e)
			must(os.WriteFile(filepath.Join(dir, name), data, 0644))
		}
		must(os.WriteFile(filepath.Join(dir, "source.yaml"), source, 0644))
		must(os.WriteFile(filepath.Join(dir, "topology.svg"), []byte(result.Scene.SVG), 0644))
		write("project.isotopo.json", iso.DesignProject{Version: 1, Format: "yaml", Source: string(source), State: result.State})
		write("report.json", result.Report)
		write("coverage.json", bundle)
		for _, view := range bundle.Views {
			must(os.WriteFile(filepath.Join(dir, view.ID+".svg"), []byte(view.SVG), 0644))
		}
		fmt.Printf("%s: %d nodes, %d connections; overview %s; reading complete=%t, %d views, missing nodes=%v edges=%v; total %s\n", name, len(ids), edges, overviewTime, bundle.Complete, len(bundle.Views), bundle.UncoveredNodes, bundle.UncoveredEdges, time.Since(start))
	}
}
func must(err error) {
	if err != nil {
		panic(err)
	}
}
