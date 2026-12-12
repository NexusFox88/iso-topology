package isotopo

import "github.com/NexusFox88/iso-topology/meshasset"

// Appearance selects a portable model without changing node semantics, IDs,
// labels or connections. Asset references a key in Document.Assets.
type Appearance struct {
	Asset    string              `yaml:"asset" json:"asset"`
	Assembly *meshasset.Assembly `yaml:"assembly,omitempty" json:"assembly,omitempty"`
	mesh     *meshasset.Mesh
}

// AppearanceMesh exposes immutable resolved data to lower geometry consumers.
// It is deliberately not a facade export or serialized project field.
func AppearanceMesh(a *Appearance) *meshasset.Mesh {
	if a != nil && a.Assembly != nil {
		return AppearanceMeshAt(a, 0, 0, 0)
	}
	if a == nil || a.mesh == nil || a.Asset != "sha256:"+a.mesh.SHA256 {
		return nil
	}
	return a.mesh
}

// WithAppearanceMesh returns a resolved copy; clones sharing an appearance
// cannot observe a half-updated binding when a source edit is being validated.
func WithAppearanceMesh(a *Appearance, m *meshasset.Mesh) *Appearance {
	if a == nil {
		return nil
	}
	copy := *a
	copy.mesh = m
	return &copy
}

// AppearanceMeshAt rebuilds only the bounded native declaration. Saved external
// recipes remain inert; imported GLB bindings keep their original semantics.
func AppearanceMeshAt(a *Appearance, w, d, h float64) *meshasset.Mesh {
	if a == nil {
		return nil
	}
	if a.Assembly == nil {
		return AppearanceMesh(a)
	}
	if a.Asset != "" {
		return nil
	}
	dimensions := meshasset.AssemblyDimensions(w, d, h)
	if key, err := meshasset.AssemblyHash(a.Assembly, dimensions); err == nil && a.mesh != nil && a.mesh.SHA256 == key {
		return a.mesh
	}
	mesh, err := meshasset.BuildAssembly(a.Assembly, dimensions)
	if err != nil {
		return nil
	}
	return mesh
}
