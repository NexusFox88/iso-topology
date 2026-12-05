package input_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/input"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/internal/style"
	"github.com/NexusFox88/iso-topology/meshasset"
	yaml "gopkg.in/yaml.v3"
)

func assetDocument(t *testing.T) *model.Document {
	t.Helper()
	data, e := os.ReadFile("meshasset/testdata/device.glb")
	if e != nil {
		t.Fatal(e)
	}
	a, e := meshasset.NewAsset(data, "Gateway", meshasset.Limits{})
	if e != nil {
		t.Fatal(e)
	}
	return &model.Document{Assets: meshasset.Library{a.ID(): a}, Nodes: map[string]*model.Node{"scene": {Shape: "composite", Parts: []*model.CompositePart{{ID: "api", Shape: "rectangle", Appearance: &model.Appearance{Asset: a.ID()}, Label: "API Gateway"}}}}}
}
func TestModelAssetsResolveWithoutChangingAuthoredGeometry(t *testing.T) {
	doc := assetDocument(t)
	for _, format := range []string{"json", "yaml"} {
		t.Run(format, func(t *testing.T) {
			var data []byte
			var e error
			if format == "json" {
				data, e = json.Marshal(doc)
			} else {
				data, e = yaml.Marshal(doc)
			}
			if e != nil {
				t.Fatal(e)
			}
			parsed, e := input.Parse(data)
			if e != nil {
				t.Fatal(e)
			}
			p := parsed.Scene().Parts[0]
			if p.Shape != "rectangle" || p.ID != "api" || p.Label != "API Gateway" || p.Geom != nil || p.Offset != nil {
				t.Fatal("binding changed authored semantics or geometry")
			}
			shape, o := style.Flatten(&model.Node{Shape: p.Shape, Appearance: p.Appearance}, nil)
			if shape != "model" || o.Model == nil {
				t.Fatal("missing model lowering")
			}
			w, d, h := scene.PartDimensions(p)
			if w != 120 || d < 71 || d > 73 || h < 27 || h > 29 {
				t.Fatalf("layout used legacy box dimensions: %v %v %v", w, d, h)
			}
			style.ApplyDesignProfile(parsed)
			if p.Geom != nil {
				t.Fatal("generic theme distorted authored model proportions")
			}
			again, e := json.Marshal(parsed)
			if e != nil {
				t.Fatal(e)
			}
			restored, e := input.ParseJSON(again)
			if e != nil {
				t.Fatal(e)
			}
			if model.AppearanceMesh(restored.Scene().Parts[0].Appearance) == nil {
				t.Fatal("model lost after save/reopen")
			}
		})
	}
}
func TestModelAssetsResolveAtomically(t *testing.T) {
	doc := assetDocument(t)
	p := doc.Scene().Parts[0]
	before := p.Appearance
	doc.Scene().Parts = append(doc.Scene().Parts, &model.CompositePart{ID: "missing", Shape: "rectangle", Appearance: &model.Appearance{Asset: "sha256:missing"}})
	if e := input.ResolveAssets(doc); e == nil || !strings.Contains(e.Error(), "missing") {
		t.Fatalf("want missing resource error: %v", e)
	}
	if p.Appearance != before || model.AppearanceMesh(p.Appearance) != nil {
		t.Fatal("failed binding mutated valid node")
	}
	doc.Scene().Parts = doc.Scene().Parts[:1]
	p.Shape = "group"
	if e := input.ResolveAssets(doc); e == nil {
		t.Fatal("container model accepted")
	}
}
