// Package meshasset reads portable node models without a rendering backend or
// modeling-runtime dependency. Coordinates are right-handed, Z-up, in meters.
package meshasset

import "math"

// Vec3 is a point or direction in model-local coordinates.
type Vec3 [3]float64

// Material retains glTF linear-light factors. Conversion to display colors
// belongs to the renderer; treating these values as sRGB darkens imported models.
type Material struct {
	Name                string
	BaseColor           [4]float64
	Metallic, Roughness float64
	Emissive            Vec3
	DoubleSided         bool
}

// Triangle references three vertices and one material in its Mesh.
type Triangle struct {
	// Instance distinguishes independently placed solids sharing coordinates.
	Instance int
	Vertices [3]int
	Material int
}

// Mesh is the resolved static scene, including every instance in the selected
// GLB scene. Normals are per vertex; Min/Max bound the transformed positions.
// Consumers must not mutate a mesh shared by multiple nodes.
type Mesh struct {
	Positions          []Vec3
	Normals            []Vec3
	Triangles          []Triangle
	Materials          []Material
	Min, Max           Vec3
	SHA256             string
	assemblyShadow     bool
	assemblyHighlights bool
	nativeAssembly     bool
}

func (m *Mesh) Size() Vec3 { return sub(m.Max, m.Min) }
func sub(a, b Vec3) Vec3   { return Vec3{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
func cross(a, b Vec3) Vec3 {
	return Vec3{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}
func unit(a Vec3) Vec3 {
	n := math.Sqrt(a[0]*a[0] + a[1]*a[1] + a[2]*a[2])
	if n == 0 {
		return Vec3{}
	}
	return Vec3{a[0] / n, a[1] / n, a[2] / n}
}
func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// AssemblyShadowEnabled reports the opt-in native material profile. Imported
// models keep their established shading; no asset metadata executes code.
func (m *Mesh) AssemblyShadowEnabled() bool { return m != nil && m.assemblyShadow }

// IsNativeAssembly distinguishes bounded local declarations from imported GLB.
func (m *Mesh) IsNativeAssembly() bool { return m != nil && m.nativeAssembly }

// AssemblyHighlightsEnabled reports the native material highlight setting.
func (m *Mesh) AssemblyHighlightsEnabled() bool { return m != nil && m.assemblyHighlights }
