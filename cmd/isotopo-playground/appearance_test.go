package main

import (
	"encoding/json"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/nodecraft"
	"github.com/NexusFox88/iso-topology/meshasset"
)

func TestBrowserDesignPortableAppearance(t *testing.T) {
	asset, err := nodecraft.Builtin("accelerator")
	if err != nil {
		t.Fatal(err)
	}
	recipe, err := nodecraft.PresetRecipe("accelerator")
	if err != nil {
		t.Fatal(err)
	}
	asset.Recipe = &meshasset.RecipeSource{Format: meshasset.RecipeFormat, Code: recipe, RuntimeSHA256: nodecraft.RuntimeSHA256, Brief: "Browser model, editable after reopen"}
	encoded, _ := json.Marshal(asset)
	op := &iso.EditOp{Kind: "set-appearance", Target: "node", ID: "api", Fields: map[string]string{"asset": string(encoded)}}
	// Project metadata and embedded models can exceed the old 64 KiB limit.
	source := example + "\n# " + strings.Repeat("large project comment ", 4000) + "\n"
	applied := call(t, source, op)
	if applied.Error != "" {
		t.Fatal(applied.Error)
	}
	if !strings.Contains(applied.Source, "# keep the owner's comment") || !strings.Contains(applied.SVG, "data:image/png;base64,") {
		t.Fatal("appearance or authored comment lost")
	}
	doc, err := iso.ParseYAML([]byte(applied.Source))
	if err != nil {
		t.Fatal(err)
	}
	saved := doc.Assets[asset.ID()]
	if saved.Recipe == nil || saved.Recipe.Brief != asset.Recipe.Brief {
		t.Fatal("portable recipe lost")
	}
	for _, n := range applied.Nodes {
		if n.ID == "api" && (n.Appearance == nil || n.Appearance.Name != asset.Name || n.Appearance.Brief != asset.Recipe.Brief) {
			t.Fatal("node inspector lost saved design metadata")
		}
		if n.ID != "api" && n.Appearance != nil {
			t.Fatal("appearance attached to wrong node")
		}
	}
	// This source alone reopens offline; no generation program is available.
	t.Setenv("ISOTOPO_NODE_RUNTIME", "/not-installed")
	reopened := call(t, applied.Source, nil)
	if reopened.Error != "" || reopened.SVG != applied.SVG {
		t.Fatal("offline geometry changed", reopened.Error)
	}
	for _, n := range reopened.Nodes {
		if n.ID == "api" && (n.Appearance == nil || n.Appearance.Brief != asset.Recipe.Brief) {
			t.Fatal("reopened inspector lost brief")
		}
	}
	for _, bad := range []iso.EditOp{
		{Kind: "set-appearance", Target: "node", ID: "missing", Fields: op.Fields},
		{Kind: "set-appearance", Target: "node", ID: "api", Fields: map[string]string{"asset": `{"format":"glb","data":"AAAA","sha256":"invalid"}`}},
	} {
		failed := call(t, applied.Source, &bad)
		if failed.Error == "" || failed.Source != applied.Source || failed.SVG != "" {
			t.Fatal("failed generation result partially applied")
		}
	}
	reset := call(t, applied.Source, &iso.EditOp{Kind: "set-appearance", Target: "node", ID: "api"})
	if reset.Error != "" {
		t.Fatal(reset.Error)
	}
	restored, err := iso.ParseYAML([]byte(reset.Source))
	if err != nil {
		t.Fatal(err)
	}
	if restored.Scene().Parts[0].Appearance != nil || len(restored.Assets) != 1 {
		t.Fatal("reset lost undo asset or retained appearance")
	}
}

func TestBrowserDesignRejectsUnrenderableAppearance(t *testing.T) {
	asset, err := nodecraft.Builtin("service")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(asset)
	source := strings.Replace(example, "id: api, shape: rectangle", "id: api, shape: rectangle, geom: {w: 100001, d: 120, h: 60}", 1)
	failed := call(t, source, &iso.EditOp{Kind: "set-appearance", ID: "api", Fields: map[string]string{"asset": string(raw)}})
	if failed.Error == "" || failed.Source != source || failed.SVG != "" || !strings.Contains(failed.Error, "api") {
		t.Fatal("browser published missing model", failed.Error)
	}
}
