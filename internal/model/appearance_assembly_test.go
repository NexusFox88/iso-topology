package isotopo

import (
	"github.com/NexusFox88/iso-topology/meshasset"
	"testing"
)

func TestAssemblyBindingInvalidatesOnParametersAndDimensions(t *testing.T) {
	a := &Appearance{Assembly: &meshasset.Assembly{Parts: []meshasset.AssemblyPart{{ID: "body"}}}}
	original := AppearanceMeshAt(a, 160, 112, 48)
	a = WithAppearanceMesh(a, original)
	if AppearanceMeshAt(a, 160, 112, 48) != original {
		t.Fatal("unchanged resolved geometry was rebuilt")
	}
	resized := AppearanceMeshAt(a, 200, 112, 48)
	if resized == original || resized.Size()[0] != 200 {
		t.Fatal("resize used stale mesh")
	}
	a.Assembly.Color = "#FF0000"
	recolored := AppearanceMeshAt(a, 160, 112, 48)
	if recolored == original || recolored.Materials[0].BaseColor == original.Materials[0].BaseColor {
		t.Fatal("parameter edit used stale mesh")
	}
	if original.Size()[0] != 160 {
		t.Fatal("old saved geometry was mutated")
	}
	a.Assembly.Parts[0].Fixed[0] = 1000
	if AppearanceMeshAt(a, 160, 112, 48) != nil {
		t.Fatal("invalid declaration reused successful cached mesh")
	}
}
