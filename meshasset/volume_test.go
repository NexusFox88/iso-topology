package meshasset

import (
	"math"
	"testing"
)

func TestModelVolumePreservesHolesAndSurfaceContact(t *testing.T) {
	m, e := DecodeGLB(fixture(t), Limits{})
	if e != nil {
		t.Fatal(e)
	}
	v, e := NewVolume(m)
	if e != nil {
		t.Fatal(e)
	}
	cases := []struct {
		name string
		a, b Vec3
		want [][2]float64
	}{
		{"through hole", Vec3{0, 0, -1}, Vec3{0, 0, 2}, nil},
		{"through solid", Vec3{1, 0, -1}, Vec3{1, 0, 2}, [][2]float64{{1.0 / 3, 1.8 / 3}}},
		{"along top face", Vec3{-1, 0, float64(float32(.8))}, Vec3{1, 0, float64(float32(.8))}, nil},
		{"outside", Vec3{-3, 0, 1}, Vec3{3, 0, 1}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, e := v.Intervals(tc.a, tc.b)
			if e != nil {
				t.Fatal(e)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for i, r := range got {
				for k, x := range r {
					if math.Abs(x-tc.want[i][k]) > 1e-6 {
						t.Fatalf("got %v, want %v", got, tc.want)
					}
				}
			}
		})
	}
	// The horizontal centreline crosses material on both sides of the hole.
	got, e := v.Intervals(Vec3{-3, 0, .4}, Vec3{3, 0, .4})
	if e != nil || len(got) != 2 {
		t.Fatalf("hole collapsed into solid bbox: %v %v", got, e)
	}
}
func TestModelVolumeRejectsOpenSurface(t *testing.T) {
	m, e := DecodeGLB(fixture(t), Limits{})
	if e != nil {
		t.Fatal(e)
	}
	m.Triangles = m.Triangles[1:]
	if _, e := NewVolume(m); e == nil {
		t.Fatal("open mesh certified as solid")
	}
}
func TestModelVolumeOverlappingInstancesAreUnion(t *testing.T) {
	m, e := DecodeGLB(fixture(t), Limits{})
	if e != nil {
		t.Fatal(e)
	}
	original := append([]Triangle(nil), m.Triangles...)
	for _, tr := range original {
		tr.Instance += 100
		m.Triangles = append(m.Triangles, tr)
	}
	v, e := NewVolume(m)
	if e != nil {
		t.Fatal(e)
	}
	got, e := v.Intervals(Vec3{1, 0, -1}, Vec3{1, 0, 2})
	if e != nil || len(got) != 1 {
		t.Fatalf("overlapping solids cancelled: %v %v", got, e)
	}
}

func TestModelVolumeHollowShellRetainsCavity(t *testing.T) {
	m := &Mesh{Min: Vec3{0, 0, 0}, Max: Vec3{4, 4, 4}, Materials: []Material{{BaseColor: [4]float64{1, 1, 1, 1}}}}
	addCube := func(lo, hi float64, reverse bool) {
		base := len(m.Positions)
		m.Positions = append(m.Positions, Vec3{lo, lo, lo}, Vec3{hi, lo, lo}, Vec3{hi, hi, lo}, Vec3{lo, hi, lo}, Vec3{lo, lo, hi}, Vec3{hi, lo, hi}, Vec3{hi, hi, hi}, Vec3{lo, hi, hi})
		for i := 0; i < 8; i++ {
			m.Normals = append(m.Normals, Vec3{0, 0, 1})
		}
		for _, f := range [][3]int{{0, 2, 1}, {0, 3, 2}, {4, 5, 6}, {4, 6, 7}, {0, 1, 5}, {0, 5, 4}, {1, 2, 6}, {1, 6, 5}, {2, 3, 7}, {2, 7, 6}, {3, 0, 4}, {3, 4, 7}} {
			if reverse {
				f[1], f[2] = f[2], f[1]
			}
			m.Triangles = append(m.Triangles, Triangle{Vertices: [3]int{base + f[0], base + f[1], base + f[2]}})
		}
	}
	addCube(0, 4, false)
	addCube(1, 3, true)
	v, e := NewVolume(m)
	if e != nil {
		t.Fatal(e)
	}
	got, e := v.Intervals(Vec3{2, 2, -1}, Vec3{2, 2, 5})
	if e != nil {
		t.Fatal(e)
	}
	want := [][2]float64{{1.0 / 6, 2.0 / 6}, {4.0 / 6, 5.0 / 6}}
	if len(got) != 2 {
		t.Fatalf("cavity filled: %v", got)
	}
	for i := range got {
		for k := range got[i] {
			if math.Abs(got[i][k]-want[i][k]) > 1e-8 {
				t.Fatalf("wrong shell intervals: %v", got)
			}
		}
	}
	// On the interior wall is contact, not material interior.
	got, e = v.Intervals(Vec3{1, 1.5, 1.5}, Vec3{1, 2.5, 1.5})
	if e != nil || len(got) != 0 {
		t.Fatalf("cavity wall was solid: %v %v", got, e)
	}
}

func TestModelVolumeDoesNotEraseThinMaterial(t *testing.T) {
	m, e := DecodeGLB(fixture(t), Limits{})
	if e != nil {
		t.Fatal(e)
	}
	for i := range m.Positions {
		m.Positions[i][0] *= 1e-12
	}
	m.Min[0] *= 1e-12
	m.Max[0] *= 1e-12
	v, e := NewVolume(m)
	if e != nil {
		t.Fatal(e)
	}
	got, e := v.Intervals(Vec3{-1, -.8, .4}, Vec3{1, -.8, .4})
	if e != nil || len(got) != 1 || got[0][1] <= got[0][0] {
		t.Fatalf("thin solid erased: %v %v", got, e)
	}
	if math.Abs((got[0][1]-got[0][0])-2e-12) > 1e-15 {
		t.Fatalf("incorrect thin interval: %v", got)
	}
}
