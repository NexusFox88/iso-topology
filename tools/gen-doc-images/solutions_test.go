package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

func TestPlanServiceArrows(t *testing.T) {
	const svg = `<svg><path d="M0 0 L80 0" stroke-width="4" marker-end="url(#service-arrow-0)" data-connector="0"/><path d="M0 30 L80 30" stroke-width="4" marker-end="url(#service-arrow-1)" data-connector="1"/></svg>`
	connectors := []*iso.Connector{{Arrow: "triangle"}, {Arrow: "triangle"}}
	_, routes, err := planExampleRoutes(svg, connectors)
	if err != nil {
		t.Fatal(err)
	}
	pattern, err := planStrokePattern(svg, 1)
	if err != nil {
		t.Fatal(err)
	}
	stripped, _, err := planArrowProbe(svg, pattern.FindString(svg), routes[1].Drawing.Points)
	if err != nil || !strings.Contains(stripped, "#service-arrow-0") || strings.Contains(stripped, "#service-arrow-1") {
		t.Fatalf("wrong marker removed: %s, %v", stripped, err)
	}
	for _, key := range []string{"service-arrow-1", `data-connector="1"`} {
		if _, _, err := planExampleRoutes(strings.Replace(svg, key, strings.Replace(key, "1", "0", 1), 1), connectors); err == nil {
			t.Fatalf("accepted duplicate %s", key)
		}
	}
}

// Reopen each download, check the two published views and perform the precise
// Studio edit in each walkthrough. An unrelated edge deletion must not pass.
func TestSolutionWalkthroughs(t *testing.T) {
	t.Chdir("../..")
	views := map[string]Example{}
	for _, e := range loadInventory().Examples {
		if e.Plan != nil && !e.plan && !e.dark {
			views[filepath.Base(e.Source)] = e
		}
	}
	for _, tc := range []struct {
		slug, name, from, to string
		left                 int
	}{
		{"aws-multi-az", "aws-dual-az", "api_b", "db", 6},
		{"azure-hub-spoke", "azure-spokes", "fw", "db", 3},
		{"industrial-iot", "factory", "flow", "bq", 5},
		{"payment-processing", "checkout", "pay", "hook", 5},
		{"data-center-network", "fabric", "leaf_a", "rack_a", 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, ok := views[tc.name+".isotopo.json"]
			if !ok {
				t.Fatal("missing projection pair")
			}
			for _, dir := range []string{"docs/", "docs/zh/"} {
				page := string(read(dir + "solutions/" + tc.slug + ".mdx"))
				for _, path := range []string{e.Source, e.SVG, e.Plan.SVG, e.PNG[0], e.Plan.PNG[0]} {
					if !strings.Contains(page, strings.TrimPrefix(path, "docs")) {
						t.Errorf("%s missing %s", dir, path)
					}
				}
			}
			p, err := iso.ParseDesignProject(read(e.Source))
			if err != nil {
				t.Fatal(err)
			}
			d, err := e.document()
			if err != nil {
				t.Fatal(err)
			}
			edges := d.Scene().Connectors
			var keep []string
			idx := -1
			for i, c := range edges {
				if strings.Split(c.From, ".")[0] == tc.from && strings.Split(c.To, ".")[0] == tc.to {
					idx = i
					continue
				}
				keep = append(keep, c.From+"->"+c.To)
			}
			if idx < 0 || len(keep) != tc.left {
				t.Fatalf("exercise edge not unique or count changed: %v", keep)
			}
			src, design, err := iso.ApplyDesignOpText(p.Format, []byte(p.Source), iso.EditOp{Kind: "delete", Target: "edge", CI: idx}, iso.DesignOptions{Previous: &p.State})
			if err != nil {
				t.Fatal(err)
			}
			p.Source, p.State = string(src), design.State
			data, err := json.Marshal(p)
			if err != nil {
				t.Fatal(err)
			}
			reopened, err := iso.ParseDesignProject(data)
			if err != nil {
				t.Fatal(err)
			}
			after, err := iso.ParseYAML([]byte(reopened.Source))
			if err != nil {
				t.Fatal(err)
			}
			if len(after.Scene().Connectors) != tc.left {
				t.Fatal("wrong number of remaining links")
			}
			for i, c := range after.Scene().Connectors {
				if keep[i] != c.From+"->"+c.To {
					t.Fatalf("route %d changed", i)
				}
			}
		})
	}
}
