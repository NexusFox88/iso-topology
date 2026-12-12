package iso25d

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"math"
	"regexp"
	"testing"

	"github.com/NexusFox88/iso-topology/meshasset"
)

func TestAssemblyPaintOpaqueCoreMatchesRaster(t *testing.T) {
	for _, dims := range [][3]float64{{160, 112, 48}, {801, 519, 80}, {1200, 720, 112}} {
		assembly := meshasset.Assembly{Parts: []meshasset.AssemblyPart{{ID: "body", Shape: "prism", Sides: 6, Bevel: 3}, {ID: "cap", Fixed: meshasset.Vec3{0, 0, 5}, Inset: meshasset.Vec3{18, 18, 0}, Align: meshasset.Vec3{0, 0, 1}}}}
		mesh, err := meshasset.BuildAssembly(&assembly, meshasset.Vec3(dims))
		if err != nil {
			t.Fatal(err)
		}
		opts := ConvertOpts{Model: mesh, Width: dims[0], Depth: dims[1], Height: dims[2]}
		paint := ShapePaint("model", opts, 1)
		if paint.Uncertain || len(paint.Polygons) == 0 {
			t.Fatal("native coverage unavailable")
		}
		svg, err := RenderModel(opts)
		if err != nil {
			t.Fatal(err)
		}
		match := regexp.MustCompile(`base64,([^"<]+)`).FindStringSubmatch(svg)
		data, err := base64.StdEncoding.DecodeString(match[1])
		if err != nil {
			t.Fatal(err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		width, height := (dims[0]+dims[1])*cos30+48, (dims[0]+dims[1])*sin30+dims[2]+48
		ox, oy := dims[1]*cos30+24, dims[2]+24
		checked := 0
		for y := 0; y < img.Bounds().Dy(); y += 3 {
			for x := 0; x < img.Bounds().Dx(); x += 3 {
				q := [2]float64{(float64(x)+.5)*width/float64(img.Bounds().Dx()) - ox, (float64(y)+.5)*height/float64(img.Bounds().Dy()) - oy}
				core := false
				for _, p := range paint.Polygons {
					inside := true
					sign := 0.0
					for i, a := range p {
						b := p[(i+1)%len(p)]
						cross := (b[0]-a[0])*(q[1]-a[1]) - (b[1]-a[1])*(q[0]-a[0])
						if math.Abs(cross)/math.Hypot(b[0]-a[0], b[1]-a[1]) < paint.MaxError {
							inside = false
							break
						}
						if i == 0 {
							sign = cross
						} else if sign*cross < 0 {
							inside = false
							break
						}
					}
					if inside {
						core = true
						break
					}
				}
				if core {
					checked++
					_, _, _, alpha := img.At(x, y).RGBA()
					if alpha != 65535 {
						t.Fatalf("certified core is translucent at %d,%d: %d", x, y, alpha)
					}
				}
			}
		}
		if checked < 100 {
			t.Fatalf("vacuous coverage: %d", checked)
		}
	}
	if !ShapePaint("model", ConvertOpts{}, 1).Uncertain {
		t.Fatal("invalid/imported model falsely certified")
	}
}

func TestAssemblyCoplanarInlayUsesAuthoredPaintOrder(t *testing.T) {
	a := &meshasset.Assembly{Parts: []meshasset.AssemblyPart{{ID: "body", Shape: "cylinder", Color: "#779977"}, {ID: "inlay", Shape: "cylinder", Size: meshasset.Vec3{.7, .7, .1}, Align: meshasset.Vec3{.5, .5, 1}, Color: "#DDDDDD"}}}
	disabled := false
	a.Shadow = &disabled
	a.Highlights = &disabled
	mesh, err := meshasset.BuildAssembly(a, meshasset.Vec3{112, 112, 80})
	if err != nil {
		t.Fatal(err)
	}
	svg, err := RenderModel(ConvertOpts{Model: mesh, Width: 112, Depth: 112, Height: 80})
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile(`base64,([^"<]+)`).FindStringSubmatch(svg)
	data, _ := base64.StdEncoding.DecodeString(match[1])
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	width, height := 224*cos30+48, 224*sin30+80+48
	centerX, centerY := 112*cos30+24, 56.0+24
	var reference [4]uint32
	for dy := -5; dy <= 5; dy++ {
		for dx := -10; dx <= 10; dx++ {
			x := int((centerX + float64(dx)) * float64(img.Bounds().Dx()) / width)
			y := int((centerY + float64(dy)) * float64(img.Bounds().Dy()) / height)
			r, g, b, a := img.At(x, y).RGBA()
			pixel := [4]uint32{r, g, b, a}
			if dx == -10 && dy == -5 {
				reference = pixel
			}
			if pixel != reference {
				t.Fatalf("coplanar surface flicker at %d,%d: %v != %v", dx, dy, pixel, reference)
			}
		}
	}
}

func TestAssemblyConvexSurfaceDoesNotShadowItself(t *testing.T) {
	mesh, err := meshasset.BuildAssembly(&meshasset.Assembly{Parts: []meshasset.AssemblyPart{{ID: "body", Shape: "prism", Sides: 6, Bevel: 3}}}, meshasset.Vec3{160, 112, 48})
	if err != nil {
		t.Fatal(err)
	}
	opts := ConvertOpts{Model: mesh, Width: 160, Depth: 112, Height: 48}
	light := modelUnit([3]float64{-.4, .8, 1.5})
	shadow, err := newAssemblyShadow(opts, light)
	if err != nil {
		t.Fatal(err)
	}
	surfaces, err := modelSurfaces(opts, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range surfaces {
		p := [3]float64{}
		for k := range p {
			p[k] = (f.World[0][k] + f.World[1][k] + f.World[2][k]) / 3
		}
		if v := shadow.visibility(p, f.Normals[0]); v != 1 {
			t.Fatalf("convex surface self-shadow: %v", v)
		}
	}
}

func TestAssemblyCoverageMergePreservesGaps(t *testing.T) {
	square := [][][2]float64{{{0, 0}, {10, 0}, {10, 10}}, {{0, 0}, {10, 10}, {0, 10}}}
	if len(compactAssemblyRegions(square)) != 1 {
		t.Fatal("adjacent convex triangles not merged")
	}
	gap := [][][2]float64{{{0, 0}, {4, 0}, {4, 10}, {0, 10}}, {{6, 0}, {10, 0}, {10, 10}, {6, 10}}}
	if len(compactAssemblyRegions(gap)) != 2 {
		t.Fatal("gap was filled")
	}
	concave := [][][2]float64{{{0, 0}, {10, 0}, {10, 4}, {0, 4}}, {{0, 4}, {4, 4}, {4, 10}, {0, 10}}}
	if len(compactAssemblyRegions(concave)) != 2 {
		t.Fatal("notch was filled")
	}
}

func TestAssemblyBodyCacheDoesNotShareMutableRegions(t *testing.T) {
	mesh, err := meshasset.BuildAssembly(&meshasset.Assembly{Parts: []meshasset.AssemblyPart{{ID: "body", Bevel: 3}}}, meshasset.Vec3{160, 112, 48})
	if err != nil {
		t.Fatal(err)
	}
	opts := ConvertOpts{Model: mesh}
	first := ShapeBody("model", opts)
	expected := first.Polygons[0][0]
	first.Polygons[0][0] = [2]float64{9999, 9999}
	first.SurfaceTriangles[0][0] = [3]float64{9999, 9999, 9999}
	second := ShapeBody("model", opts)
	if second.Polygons[0][0] != expected || second.SurfaceTriangles[0][0] == first.SurfaceTriangles[0][0] {
		t.Fatal("cached geometry mutated through caller")
	}
}
