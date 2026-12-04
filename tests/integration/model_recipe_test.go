package integration_test

import (
	"context"
	"encoding/json"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/nodecraft"
	"github.com/NexusFox88/iso-topology/meshasset"
)

func TestModelAppearanceRefreshesSavedDesign(t *testing.T) {
	for format, source := range map[string]string{
		"yaml": "# keep architecture\nnodes:\n  api: {shape: rectangle, label: API}\n",
		"json": `{"nodes":{"api":{"shape":"rectangle","label":"API"}}}`,
		"d2":   "# keep architecture\napi: API\n",
	} {
		t.Run(format, func(t *testing.T) {
			asset, err := nodecraft.Builtin("gateway")
			if err != nil {
				t.Fatal(err)
			}
			recipe := *asset.Recipe
			asset.Recipe = nil // Previously exported project, without editable metadata.
			apply := func(src []byte, a meshasset.Asset) []byte {
				t.Helper()
				raw, _ := json.Marshal(a)
				out, err := iso.ApplyOpText(format, src, iso.EditOp{Kind: "set-appearance", ID: "api", Fields: map[string]string{"asset": string(raw)}})
				if err != nil {
					t.Fatal(err)
				}
				return out
			}
			old := apply([]byte(source), asset)
			before, _, err := iso.RenderSource(format, old)
			if err != nil {
				t.Fatal(err)
			}
			recipe.Brief = "A bridge with two port banks"
			asset.Name = "Transfer bridge"
			asset.Recipe = &recipe
			changed := apply(old, asset)
			doc, err := iso.LoadInput(context.Background(), format, changed, iso.LayoutDagre)
			if err != nil {
				t.Fatal(err)
			}
			saved := doc.Assets[asset.ID()]
			if len(doc.Assets) != 1 || saved.Recipe == nil || *saved.Recipe != recipe || saved.Name != asset.Name {
				t.Fatal("same-geometry upgrade lost editable design")
			}
			after, _, err := iso.RenderSource(format, changed)
			if err != nil || before != after {
				t.Fatal("authoring metadata changed rendered geometry", err)
			}
			asset.Recipe, asset.Name = nil, ""
			imported := apply(changed, asset)
			doc, err = iso.LoadInput(context.Background(), format, imported, iso.LayoutDagre)
			if err != nil {
				t.Fatal(err)
			}
			if doc.Assets[asset.ID()].Recipe == nil || doc.Assets[asset.ID()].Recipe.Brief != recipe.Brief {
				t.Fatal("geometry-only import erased recipe")
			}
		})
	}
}
