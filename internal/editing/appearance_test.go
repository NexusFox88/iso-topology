package editing_test

import (
	"encoding/json"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/nodecraft"
	"strings"
	"testing"
)

func TestNodeAppearanceAtomicSourceEdit(t *testing.T) {
	a, _ := nodecraft.Builtin("gateway")
	encoded, _ := json.Marshal(a)
	sources := []string{
		"# architecture\nnodes:\n  scene:\n    shape: composite\n    parts:\n      - id: api # keep entry comment\n        shape: rectangle\n        label: API\n        offset: {wx: 40, wy: 20}\n      - {id: db, shape: cylinder}\n    connectors:\n      - {from: api, to: db, label: query}\n",
		`{"nodes":{"scene":{"shape":"composite","parts":[{"id":"api","shape":"rectangle","label":"API","offset":{"wx":40,"wy":20}},{"id":"db","shape":"cylinder"}],"connectors":[{"from":"api","to":"db","label":"query"}]}}}`,
	}
	for _, src := range sources {
		format := "yaml"
		if json.Valid([]byte(src)) {
			format = "json"
		}
		t.Run(format, func(t *testing.T) {
			op := editing.EditOp{Kind: "set-appearance", Target: "node", ID: "api", Fields: map[string]string{"asset": string(encoded)}}
			out, e := editing.ApplyOpText(format, []byte(src), op)
			if e != nil {
				t.Fatal(e)
			}
			doc, e := input.Parse(out)
			if e != nil {
				t.Fatal(e)
			}
			p := doc.Scene().Parts[0]
			if p.Appearance == nil || p.Appearance.Asset != a.ID() || p.Shape != "rectangle" || p.Offset.WX != 40 || doc.Scene().Connectors[0].Label != "query" {
				t.Fatal("changed architecture")
			}
			if format == "yaml" && (!strings.Contains(string(out), "# architecture") || !strings.Contains(string(out), "# keep entry comment")) {
				t.Fatal("lost comments")
			}
			// Reuse one immutable resource across nodes; no duplication or extra download.
			op.ID = "db"
			twice, e := editing.ApplyOpText(format, out, op)
			if e != nil {
				t.Fatal(e)
			}
			doc, e = input.Parse(twice)
			if e != nil || len(doc.Assets) != 1 {
				t.Fatalf("duplicated model resource: %v", e)
			}
			op.Fields["asset"] = ""
			reset, e := editing.ApplyOpText(format, twice, op)
			if e != nil {
				t.Fatal(e)
			}
			doc, e = input.Parse(reset)
			if e != nil || doc.Scene().Parts[1].Appearance != nil || len(doc.Assets) != 1 {
				t.Fatalf("reset lost reusable asset: %v", e)
			}
			op.Fields["asset"] = `{"format":"glb","sha256":"invalid","data":"bad"}`
			failed, e := editing.ApplyOpText(format, out, op)
			if e == nil || string(failed) != string(out) {
				t.Fatal("invalid asset changed source")
			}
		})
	}
}
