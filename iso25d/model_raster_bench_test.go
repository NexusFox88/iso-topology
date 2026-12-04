package iso25d

import (
	"github.com/NexusFox88/iso-topology/meshasset"
	"os"
	"testing"
)

func BenchmarkModelRaster(b *testing.B) {
	raw, err := os.ReadFile("../meshasset/testdata/device.glb")
	if err != nil {
		b.Fatal(err)
	}
	mesh, err := meshasset.DecodeGLB(raw, meshasset.Limits{})
	if err != nil {
		b.Fatal(err)
	}
	options := ConvertOpts{Model: mesh, Width: 240}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := RenderModel(options); err != nil {
			b.Fatal(err)
		}
	}
}
