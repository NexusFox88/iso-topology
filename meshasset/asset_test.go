package meshasset

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAssetPortableAndContentAddressed(t *testing.T) {
	a, e := NewAsset(fixture(t), "Gateway", Limits{})
	if e != nil {
		t.Fatal(e)
	}
	lib := Library{a.ID(): a}
	b, e := json.Marshal(lib)
	if e != nil {
		t.Fatal(e)
	}
	var restored Library
	if e = json.Unmarshal(b, &restored); e != nil {
		t.Fatal(e)
	}
	decoded, e := restored.Decode(Limits{})
	if e != nil {
		t.Fatal(e)
	}
	if len(decoded) != 1 || decoded[a.ID()].SHA256 != a.SHA256 {
		t.Fatal("model changed after portable round trip")
	}
	renamed := a
	renamed.Name = "Ingress"
	if renamed.ID() != a.ID() {
		t.Fatal("display name changed model identity")
	}
	restored[a.ID()] = renamed
	if lib[a.ID()].Name != "Gateway" {
		t.Fatal("library copy mutated source metadata")
	}
}
func TestAssetRejectsCorruptionAndAggregateBudget(t *testing.T) {
	a, e := NewAsset(fixture(t), "", Limits{})
	if e != nil {
		t.Fatal(e)
	}
	cases := []Asset{a, a, a, a}
	cases[0].SHA256 = strings.Repeat("0", 64)
	cases[1].Data = "https://example.invalid/model.glb"
	cases[2].Format = "obj"
	cases[3].Data = a.Data[:len(a.Data)-4]
	for _, a := range cases {
		if _, e := a.Decode(Limits{}); e == nil {
			t.Fatal("accepted corrupted or external model")
		}
	}
	if _, e := (Library{"wrong": a}).Decode(Limits{}); e == nil {
		t.Fatal("accepted wrong content key")
	}
	b, e := NewAsset(rewrite(t, fixture(t), func(j map[string]any) { j["asset"].(map[string]any)["generator"] = "different metadata" }), "", Limits{})
	if e != nil {
		t.Fatal(e)
	}
	m, e := a.Decode(Limits{})
	if e != nil {
		t.Fatal(e)
	}
	_, e = (Library{a.ID(): a, b.ID(): b}).Decode(Limits{Vertices: len(m.Positions) + 1})
	if e == nil {
		t.Fatal("multiple assets bypassed project geometry limit")
	}
}
