package meshasset

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"
)

func fixture(t *testing.T) []byte {
	t.Helper()
	b, e := os.ReadFile("testdata/device.glb")
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func rewrite(t *testing.T, b []byte, fn func(map[string]any)) []byte {
	t.Helper()
	n := int(binary.LittleEndian.Uint32(b[12:]))
	var j map[string]any
	if e := json.Unmarshal(b[20:20+n], &j); e != nil {
		t.Fatal(e)
	}
	fn(j)
	js, e := json.Marshal(j)
	if e != nil {
		t.Fatal(e)
	}
	for len(js)%4 != 0 {
		js = append(js, ' ')
	}
	out := make([]byte, 20)
	copy(out, b[:20])
	binary.LittleEndian.PutUint32(out[12:], uint32(len(js)))
	out = append(out, js...)
	out = append(out, b[20+n:]...)
	binary.LittleEndian.PutUint32(out[8:], uint32(len(out)))
	return out
}
func TestGLBRealGeneratedModel(t *testing.T) {
	m, e := DecodeGLB(fixture(t), Limits{})
	if e != nil {
		t.Fatal(e)
	}
	if len(m.Triangles) < 100 || len(m.Materials) != 3 {
		t.Fatalf("lost model detail/materials: %d triangles, %d materials", len(m.Triangles), len(m.Materials))
	}
	size := m.Size()
	want := Vec3{4, 2.4, .92}
	for i := range size {
		if math.Abs(size[i]-want[i]) > 1e-5 {
			t.Fatalf("wrong axes/dimensions: %v", size)
		}
	}
	if len(m.SHA256) != 64 {
		t.Fatal("missing content hash")
	}
	if m.Materials[0].BaseColor[0] >= .35 {
		t.Fatal("fixture should retain linear-light color, not sRGB")
	}
	for _, n := range m.Normals {
		l := math.Sqrt(n[0]*n[0] + n[1]*n[1] + n[2]*n[2])
		if math.Abs(l-1) > 1e-6 {
			t.Fatalf("invalid normal %v", n)
		}
	}
}
func TestGLBTransformAndInstances(t *testing.T) {
	b := fixture(t)
	base, e := DecodeGLB(b, Limits{})
	if e != nil {
		t.Fatal(e)
	}
	// Apply a parent transform to every existing scene root. Translation is Y-up
	// in glTF and becomes Z-up in the returned geometry.
	b = rewrite(t, b, func(j map[string]any) {
		ns := j["nodes"].([]any)
		s := j["scenes"].([]any)[0].(map[string]any)
		roots := s["nodes"]
		j["nodes"] = append(ns, map[string]any{"children": roots, "translation": []float64{10, 20, 30}, "scale": []float64{2, 3, 4}})
		s["nodes"] = []int{len(ns)}
	})
	m, e := DecodeGLB(b, Limits{})
	if e != nil {
		t.Fatal(e)
	}
	if len(m.Triangles) != len(base.Triangles) {
		t.Fatal("lost parts")
	}
	for i, w := range (Vec3{base.Min[0]*2 + 10, base.Min[1]*4 - 30, base.Min[2]*3 + 20}) {
		if math.Abs(m.Min[i]-w) > 1e-5 {
			t.Fatalf("parent transform lost: got %v", m.Min)
		}
	}
	// A second instance expands geometry and must count against the budget.
	b = rewrite(t, fixture(t), func(j map[string]any) {
		ns := j["nodes"].([]any)
		ns = append(ns, ns[0])
		j["nodes"] = ns
		s := j["scenes"].([]any)[0].(map[string]any)
		s["nodes"] = append(s["nodes"].([]any), float64(len(ns)-1))
	})
	_, e = DecodeGLB(b, Limits{Vertices: len(base.Positions)})
	if e == nil || !strings.Contains(e.Error(), "vertex limit") {
		t.Fatalf("instances bypassed limit: %v", e)
	}
}
func TestGLBRejectsInvalidOrUnsupported(t *testing.T) {
	b := fixture(t)
	cases := []struct {
		name, contains string
		mutate         func(map[string]any)
	}{
		{"external buffer", "external resources", func(j map[string]any) {
			j["buffers"].([]any)[0].(map[string]any)["uri"] = "https://example.invalid/private.glb"
		}},
		{"required extension", "extensions", func(j map[string]any) { j["extensionsRequired"] = []string{"KHR_draco_mesh_compression"} }},
		{"animation", "animated", func(j map[string]any) { j["animations"] = []any{map[string]any{}} }},
		{"cycle", "scene root", func(j map[string]any) { j["nodes"].([]any)[0].(map[string]any)["children"] = []int{0} }},
		{"duplicate root", "repeated", func(j map[string]any) { j["scenes"].([]any)[0].(map[string]any)["nodes"] = []int{0, 0} }},
		{"singular transform", "singular", func(j map[string]any) { j["nodes"].([]any)[0].(map[string]any)["scale"] = []int{0, 1, 1} }},
		{"invalid quaternion", "quaternion", func(j map[string]any) { j["nodes"].([]any)[0].(map[string]any)["rotation"] = []int{0, 0, 0, 0} }},
		{"accessor overrun", "exceed", func(j map[string]any) { j["accessors"].([]any)[0].(map[string]any)["count"] = 99999 }},
		{"negative offset", "offset", func(j map[string]any) { j["accessors"].([]any)[0].(map[string]any)["byteOffset"] = -1 }},
		{"sparse accessor", "sparse", func(j map[string]any) {
			j["accessors"].([]any)[0].(map[string]any)["sparse"] = map[string]any{"count": 1}
		}},
		{"translucency", "transparent", func(j map[string]any) { j["materials"].([]any)[0].(map[string]any)["alphaMode"] = "BLEND" }},
		{"texture", "textures", func(j map[string]any) {
			j["materials"].([]any)[0].(map[string]any)["normalTexture"] = map[string]any{"index": 0}
		}},
		{"color range", "factor", func(j map[string]any) { j["materials"].([]any)[0].(map[string]any)["emissiveFactor"] = []int{2, 0, 0} }},
		{"primitive mode", "triangle", func(j map[string]any) {
			j["meshes"].([]any)[0].(map[string]any)["primitives"].([]any)[0].(map[string]any)["mode"] = 1
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, e := DecodeGLB(rewrite(t, b, tc.mutate), Limits{})
			if e == nil || !strings.Contains(e.Error(), tc.contains) {
				t.Fatalf("want %q error, got %v", tc.contains, e)
			}
		})
	}
	for i := 0; i < len(b); i++ {
		if _, e := DecodeGLB(b[:i], Limits{}); e == nil {
			t.Fatalf("accepted truncated input at %d", i)
		}
	}
	for _, l := range []Limits{{Bytes: 10}, {Vertices: 4}, {Triangles: 4}, {Nodes: 1}, {Depth: -1}} {
		if _, e := DecodeGLB(b, l); e == nil {
			t.Fatalf("accepted over limit %+v", l)
		}
	}
}
func TestGLBTransformNormalsAndReflection(t *testing.T) {
	m, e := nodeMatrix(glNode{Scale: []float64{-2, 3, 4}})
	if e != nil {
		t.Fatal(e)
	}
	n := m.normal(unit(Vec3{1, 1, 1}))
	expected := unit(Vec3{-.5, 1.0 / 3, .25})
	for i := range n {
		if math.Abs(n[i]-expected[i]) > 1e-12 {
			t.Fatalf("normal transform: %v != %v", n, expected)
		}
	}
	b := rewrite(t, fixture(t), func(j map[string]any) {
		for _, v := range j["nodes"].([]any) {
			v.(map[string]any)["scale"] = []int{-1, 1, 1}
		}
	})
	mesh, e := DecodeGLB(b, Limits{})
	if e != nil {
		t.Fatal(e)
	}
	for _, tr := range mesh.Triangles {
		a, b, c := tr.Vertices[0], tr.Vertices[1], tr.Vertices[2]
		face := unit(cross(sub(mesh.Positions[b], mesh.Positions[a]), sub(mesh.Positions[c], mesh.Positions[a])))
		n := mesh.Normals[a]
		if face[0]*n[0]+face[1]*n[1]+face[2]*n[2] < -0.01 {
			t.Fatal("reflected winding disagrees with normals")
		}
	}
}
func FuzzDecodeGLB(f *testing.F) {
	b, _ := os.ReadFile("testdata/device.glb")
	f.Add(b)
	f.Add([]byte("not glb"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) >= 12 && string(b[:4]) == "glTF" {
			b = append([]byte(nil), b...)
			binary.LittleEndian.PutUint32(b[8:], uint32(len(b)))
		}
		_, _ = DecodeGLB(b, Limits{Bytes: 1 << 20, Vertices: 10000, Triangles: 10000, Nodes: 100, Depth: 16})
	})
}

func TestGLBRejectsUnsafeBinaryAndLayout(t *testing.T) {
	original := fixture(t)
	var g glDocument
	n := int(binary.LittleEndian.Uint32(original[12:]))
	if e := json.Unmarshal(original[20:20+n], &g); e != nil {
		t.Fatal(e)
	}
	start := 20 + n + 8
	position := g.Accessors[g.Meshes[0].Primitives[0].Attributes["POSITION"]]
	posOff := start + g.BufferViews[*position.BufferView].ByteOffset + position.ByteOffset
	b := append([]byte(nil), original...)
	binary.LittleEndian.PutUint32(b[posOff:], math.Float32bits(float32(math.NaN())))
	if _, e := DecodeGLB(b, Limits{}); e == nil {
		t.Fatal("accepted NaN position")
	}
	idx := g.Accessors[*g.Meshes[0].Primitives[0].Indices]
	idxOff := start + g.BufferViews[*idx.BufferView].ByteOffset + idx.ByteOffset
	b = append([]byte(nil), original...)
	switch idx.ComponentType {
	case 5121:
		b[idxOff] = 255
	case 5123:
		binary.LittleEndian.PutUint16(b[idxOff:], 65535)
	case 5125:
		binary.LittleEndian.PutUint32(b[idxOff:], 0xffffffff)
	}
	if _, e := DecodeGLB(b, Limits{}); e == nil {
		t.Fatal("accepted invalid vertex index")
	}
	for _, mutation := range []func(map[string]any){
		func(j map[string]any) { j["bufferViews"].([]any)[0].(map[string]any)["byteLength"] = math.MaxInt32 },
		func(j map[string]any) { j["bufferViews"].([]any)[0].(map[string]any)["byteStride"] = 5 },
		func(j map[string]any) {
			j["nodes"].([]any)[0].(map[string]any)["matrix"] = []float64{1, 0, 0, 1, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
		},
	} {
		if _, e := DecodeGLB(rewrite(t, original, mutation), Limits{}); e == nil {
			t.Fatal("accepted unsafe buffer or transform")
		}
	}
}

func BenchmarkDecodeGLB(b *testing.B) {
	data, e := os.ReadFile("testdata/device.glb")
	if e != nil {
		b.Fatal(e)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, e := DecodeGLB(data, Limits{}); e != nil {
			b.Fatal(e)
		}
	}
}
