package integration_test

import (
	"encoding/json"
	"os"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/meshasset"
)

func TestModelArchitectureKeepsEveryConnection(t *testing.T) {
	source, err := os.ReadFile("development/visual-benchmarks/data-ai/disaggregated-inference.yaml")
	if err != nil {
		t.Fatal(err)
	}
	glb, err := os.ReadFile("meshasset/testdata/prefill-blades.glb")
	if err != nil {
		t.Fatal(err)
	}
	asset, err := meshasset.NewAsset(glb, "Prefill blades", meshasset.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(asset)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"prefill_a", "prefill_b"} {
		source, err = iso.ApplyOpText("yaml", source, iso.EditOp{Kind: "set-appearance", ID: id, Fields: map[string]string{"asset": string(encoded)}})
		if err != nil {
			t.Fatal(err)
		}
	}
	doc, err := iso.ParseYAML(source)
	if err != nil {
		t.Fatal(err)
	}
	drawn := iso.RenderScene(doc)
	if len(drawn.Errors) > 0 {
		t.Fatal(drawn.Errors)
	}
	found := map[int]bool{}
	for _, r := range drawn.Routes {
		found[r.Index] = true
	}
	for i, c := range doc.Scene().Connectors {
		if !found[i] {
			t.Errorf("valid connection %d (%s -> %s) vanished from model scene", i, c.From, c.To)
		}
	}
}
