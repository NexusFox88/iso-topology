package routing_test

import (
	"math"
	"os"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/iso25d"
	"github.com/NexusFox88/iso-topology/meshasset"
)

func TestModelPortsAttachAtPhysicalSurface(t *testing.T) {
	data, e := os.ReadFile("meshasset/testdata/device.glb")
	if e != nil {
		t.Fatal(e)
	}
	m, e := meshasset.DecodeGLB(data, meshasset.Limits{})
	if e != nil {
		t.Fatal(e)
	}
	o := iso25d.ConvertOpts{Model: m}
	w, d, h := iso25d.ShapeDimensions("model", o)
	body := iso25d.ShapeBody("model", o)
	p := scene.PartInfo{Id: "gateway", Shape: "model", W: w, D: d, H: h, OffWX: -100, OffWY: 200, OffWZ: 40, Body: &body}
	ports := routing.InstancePorts(p)
	if len(ports) != 4 {
		t.Fatalf("missing model ports: %v", ports)
	}
	elevated := false
	ar := routing.NewAnchorResolver([]scene.PartInfo{p}, 0, 0)
	for _, port := range ports {
		if port.Approximate {
			t.Fatal("model port uses envelope")
		}
		local := [3]float64{port.WX - p.OffWX, port.WY - p.OffWY, port.WZ - p.OffWZ}
		for k, max := range [3]float64{w, d, h} {
			if local[k] < -1e-7 || local[k] > max+1e-7 {
				t.Fatalf("port off physical model: %v", local)
			}
		}
		if local[2] > .1 {
			elevated = true
		}
		x, y := geometry.ProjectIso(local[0], local[1], local[2])
		surface, hit := body.SurfacePoint(x, y)
		if !hit {
			t.Fatal("port misses model")
		}
		for k, v := range local {
			if math.Abs(v-surface[k]) > 1e-6 {
				t.Fatalf("port uses false depth: %v vs %v", local, surface)
			}
		}
		side := port.Name[len("port-"):]
		ax, ay, az, ok := ar.World("gateway." + side + "-mid")
		if !ok || math.Abs(ax-port.WX)+math.Abs(ay-port.WY)+math.Abs(az-port.WZ) > 1e-6 {
			t.Fatal("semantic anchor disagrees with rendered port")
		}
	}
	if !elevated {
		t.Fatal("all model ports were flattened onto ground")
	}
	if body.TopAnchor == nil {
		t.Fatal("missing on-surface central anchor")
	}
}

// Real generated multi-blade model. Translation must not make its extreme
// boundary miss the physical surface and silently delete attached connectors.
func TestModelPortsSurviveTranslation(t *testing.T) {
	data, err := os.ReadFile("meshasset/testdata/prefill-blades.glb")
	if err != nil {
		t.Fatal(err)
	}
	mesh, err := meshasset.DecodeGLB(data, meshasset.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	opts := iso25d.ConvertOpts{Model: mesh}
	w, d, h := iso25d.ShapeDimensions("model", opts)
	body := iso25d.ShapeBody("model", opts)
	for _, off := range [][3]float64{{0, 0, 0}, {540, 858, 40}, {540, 978, 40}, {-1000, 2000, 40}, {10000, -10000, 100}} {
		p := scene.PartInfo{Id: "blades", Shape: "model", W: w, D: d, H: h, OffWX: off[0], OffWY: off[1], OffWZ: off[2], Body: &body}
		ports := routing.InstancePorts(p)
		if len(ports) != 4 {
			t.Fatalf("translation %v lost ports: %+v", off, ports)
		}
		for _, port := range ports {
			local := [3]float64{port.WX - off[0], port.WY - off[1], port.WZ - off[2]}
			x, y := geometry.ProjectIso(local[0], local[1], local[2])
			surface, hit := body.SurfacePoint(x, y)
			if !hit {
				t.Fatalf("port %s does not touch model at %v", port.Name, off)
			}
			for k := range local {
				if math.Abs(local[k]-surface[k]) > 1e-5 {
					t.Fatalf("port %s uses false depth", port.Name)
				}
			}
		}
	}
}
