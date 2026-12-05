package iso25d

import (
	"bytes"
	"encoding/base64"
	"image"
	_ "image/png"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/meshasset"
)

func testModel(t *testing.T) *meshasset.Mesh {
	t.Helper()
	b, e := os.ReadFile("../meshasset/testdata/device.glb")
	if e != nil {
		t.Fatal(e)
	}
	m, e := meshasset.DecodeGLB(b, meshasset.Limits{})
	if e != nil {
		t.Fatal(e)
	}
	return m
}
func modelImage(t *testing.T, s string) image.Image {
	t.Helper()
	a := strings.SplitN(s, "base64,", 2)
	if len(a) != 2 {
		t.Fatal("model missing image")
	}
	b, e := base64.StdEncoding.DecodeString(strings.SplitN(a[1], `"`, 2)[0])
	if e != nil {
		t.Fatal(e)
	}
	im, _, e := image.Decode(bytes.NewReader(b))
	if e != nil {
		t.Fatal(e)
	}
	return im
}
func TestModelGeometryAndRasterShareProjection(t *testing.T) {
	o := ConvertOpts{Model: testModel(t), Width: 240}
	w, d, h := ShapeDimensions("model", o)
	size := o.Model.Size()
	if math.Abs(d/w-size[1]/size[0]) > 1e-9 || math.Abs(h/w-size[2]/size[0]) > 1e-9 {
		t.Fatal("default scaling distorted model")
	}
	surfaces, e := ModelSurfaces(o)
	if e != nil {
		t.Fatal(e)
	}
	body := ShapeBody("model", o)
	if body.Envelope || len(body.Polygons) != len(surfaces) {
		t.Fatal("model body is not actual facets")
	}
	tx, ty := PartOriginOffset("model", o)
	if tx != d*cos30+24 || ty != h+24 {
		t.Fatal("origin drift")
	}
	svg, e := RenderModel(o)
	if e != nil {
		t.Fatal(e)
	}
	im := modelImage(t, svg)
	total, covered := 0, 0
	// Every opaque output sample must land inside the shared body, allowing one
	// pixel for antialiasing/rounding. This catches centering and axis drift.
	for y := 0; y < im.Bounds().Dy(); y++ {
		for x := 0; x < im.Bounds().Dx(); x++ {
			_, _, _, a := im.At(x, y).RGBA()
			if a < 60000 {
				continue
			}
			total++
			p := [2]float64{float64(x) + .5 - tx, float64(y) + .5 - ty}
			for _, poly := range body.Polygons {
				if pointInConvexPoly(p, poly, 1.5) {
					covered++
					break
				}
			}
		}
	}
	if total < 1000 || float64(covered)/float64(total) < .995 {
		t.Fatalf("raster/body mismatch: %d/%d", covered, total)
	}
	paint := ShapePaint("model", o, 1)
	if !paint.Uncertain || len(paint.Polygons) != 0 {
		t.Fatal("unverified raster coverage claimed as physical opacity")
	}
	if b := ShapeSpatialBody("model", o); b.Reason != "" || b.Model == nil || len(b.Faces) != len(surfaces) {
		t.Fatal("model physical surfaces missing")
	}
}
func TestModelOcclusionIndependentOfFaceOrder(t *testing.T) {
	m := testModel(t)
	a, e := RenderModel(ConvertOpts{Model: m, Width: 160})
	if e != nil {
		t.Fatal(e)
	}
	for i, j := 0, len(m.Triangles)-1; i < j; i, j = i+1, j-1 {
		m.Triangles[i], m.Triangles[j] = m.Triangles[j], m.Triangles[i]
	}
	b, e := RenderModel(ConvertOpts{Model: m, Width: 160})
	if e != nil {
		t.Fatal(e)
	}
	ai, bi := modelImage(t, a), modelImage(t, b)
	different := 0
	for y := 0; y < ai.Bounds().Dy(); y++ {
		for x := 0; x < ai.Bounds().Dx(); x++ {
			if ai.At(x, y) != bi.At(x, y) {
				different++
			}
		}
	}
	if different > 2 {
		t.Fatalf("triangle iteration changed visible surface: %d pixels", different)
	}
}
func TestModelExplicitDimensionsAndErrors(t *testing.T) {
	o := ConvertOpts{Model: testModel(t), Width: 100, Depth: 80, Height: 40}
	w, d, h := ShapeDimensions("model", o)
	if w != 100 || d != 80 || h != 40 {
		t.Fatal("authored dimensions lost")
	}
	if _, e := RenderModel(ConvertOpts{}); e == nil {
		t.Fatal("missing asset accepted")
	}
	o.Model.Triangles[0].Vertices[0] = -1
	if _, e := RenderModel(o); e == nil {
		t.Fatal("unsafe model accepted")
	}
}

func TestModelSurfacePointUsesPhysicalDepth(t *testing.T) {
	body := ProjectedBody{SurfaceTriangles: [][3][3]float64{
		{{0, 0, 0}, {20, 0, 0}, {0, 20, 0}},
		{{5, 5, 5}, {25, 5, 5}, {5, 25, 5}},
	}}
	x, y := project(2, 2, 0)
	p, ok := body.SurfacePoint(x, y)
	if !ok || math.Abs(p[0]-7) > 1e-9 || math.Abs(p[1]-7) > 1e-9 || math.Abs(p[2]-5) > 1e-9 {
		t.Fatalf("not the foremost physical surface: %v %v", p, ok)
	}
	if _, ok := body.SurfacePoint(100, 100); ok {
		t.Fatal("ray miss was replaced by envelope")
	}
}
func TestModelDefaultFitsFullVolumeAndAuthoredSizeWins(t *testing.T) {
	m := testModel(t)
	m.Max[2] = m.Min[2] + 20
	w, d, h := ShapeDimensions("model", ConvertOpts{Model: m})
	if h != 120 || w >= 120 || d >= 120 {
		t.Fatalf("tall model exceeds default envelope: %v %v %v", w, d, h)
	}
	w, d, h = ShapeDimensions("model", ConvertOpts{Model: m, Width: 240})
	if w != 240 || h != 1200 {
		t.Fatalf("authored scale not retained: %v %v %v", w, d, h)
	}
}
func TestModelPlanKeepsThroughHole(t *testing.T) {
	s, e := RenderModelPlan(ConvertOpts{Model: testModel(t), Width: 240})
	if e != nil {
		t.Fatal(e)
	}
	im := modelImage(t, s)
	_, _, _, alpha := im.At(144, 96).RGBA()
	if alpha != 0 {
		t.Fatal("plan view filled model's through-hole")
	}
	_, _, _, solid := im.At(80, 96).RGBA()
	if solid < 60000 {
		t.Fatal("missing adjacent solid material")
	}
}
