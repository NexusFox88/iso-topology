package main

import (
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"os"
	"strings"
	"testing"
)

func TestPairedProjects(t *testing.T) {
	for _, key := range []string{"plates/aws-dual-az", "plates/azure-hub", "plates/gcp-regions", "office-network/office-network"} {
		t.Run(key, func(t *testing.T) {
			b, err := os.ReadFile("../../docs/assets/" + key + ".isotopo.json")
			if err != nil {
				t.Fatal(err)
			}
			p, err := iso.ParseDesignProject(b)
			if err != nil {
				t.Fatal(err)
			}
			q := request{Source: p.Source, Previous: &p.State, Paired: true}
			run := func() response {
				raw, _ := json.Marshal(q)
				r := process(string(raw))
				if r.Error != "" || r.Plan == "" || len(r.Model) == 0 || len(r.Edges) == 0 || !strings.Contains(r.Plan, `data-projection="top"`) {
					t.Fatalf("paired render: %s", r.Error)
				}
				return r
			}
			r := run()
			if r.Source != p.Source || !hasUntrustedAssets(r.Source+"\n# https://example.com") {
				t.Fatal("source or trust mismatch")
			}
			if strings.Contains(p.Source, "serviceAssets:") && !hasUntrustedAssets(strings.Replace(p.Source, "base64,", "base64,z", 1)) {
				t.Fatal("accepted altered service icon")
			}
			id := strings.Split(r.Edges[0].From, ".")[0]
			q.Op = &iso.EditOp{Kind: "move", Target: "node", ID: id, DWX: 7, DWY: 3}
			moved := run()
			if moved.SVG == r.SVG || moved.Plan == r.Plan {
				t.Fatal("move missing")
			}
			q.Source = moved.Source
			q.Previous = moved.State
			q.Op = nil
			again := run()
			if again.SVG != moved.SVG || again.Plan != moved.Plan {
				t.Fatal("views changed on reopen")
			}
		})
	}
}
