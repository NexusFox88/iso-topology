package iso25d

import (
	"github.com/NexusFox88/iso-topology/meshasset"
	"strings"
	"testing"
)

func TestModelCompositeFailureIsAtomic(t *testing.T) {
	good := CompositePart{ID: "ordinary", Shape: "rectangle"}
	for _, bad := range []ConvertOpts{{}, {Model: testModel(t), Width: 100001}} {
		parts := []CompositePart{good, {ID: "inference", Shape: "model", Opts: bad}}
		svg, err := RenderCompositeChecked(parts)
		if err == nil || svg != "" || !strings.Contains(err.Error(), "inference") {
			t.Fatalf("partial success: %q %v", svg, err)
		}
		if RenderComposite(parts) != "" {
			t.Fatal("legacy export concealed a missing model")
		}
	}
	parts := []CompositePart{good, {ID: "inference", Shape: "model", Opts: ConvertOpts{Model: testModel(t)}}}
	svg, err := RenderCompositeChecked(parts)
	if err != nil || svg == "" || svg != RenderComposite(parts) {
		t.Fatal("valid checked output changed", err)
	}
}

func TestModelCompositePropagatesRasterBudget(t *testing.T) {
	// Many overlapping opaque faces are valid GLB geometry but deliberately
	// exceed the separate pixel work budget. This is not a parse-error fixture.
	m := &meshasset.Mesh{Positions: []meshasset.Vec3{{0, 0, 1}, {1, 0, 1}, {1, 1, 1}, {0, 1, 0}}, Normals: []meshasset.Vec3{{0, 0, 1}, {0, 0, 1}, {0, 0, 1}, {0, 0, 1}}, Min: meshasset.Vec3{0, 0, 0}, Max: meshasset.Vec3{1, 1, 1}, Materials: []meshasset.Material{{BaseColor: [4]float64{.5, .5, .5, 1}}}}
	for i := 0; i < 2000; i++ {
		m.Triangles = append(m.Triangles, meshasset.Triangle{Vertices: [3]int{0, 1, 2}})
	}
	if err := m.Validate(); err != nil {
		t.Fatal(err)
	}
	svg, err := RenderCompositeChecked([]CompositePart{{ID: "overdraw", Shape: "model", Opts: ConvertOpts{Model: m}}})
	if err == nil || !strings.Contains(err.Error(), "render work budget") || svg != "" {
		t.Fatalf("lost raster failure: %v", err)
	}
}
