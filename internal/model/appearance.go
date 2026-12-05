package isotopo

import "github.com/NexusFox88/iso-topology/meshasset"

// Appearance selects a portable model without changing node semantics, IDs,
// labels or connections. Asset references a key in Document.Assets.
type Appearance struct {
	Asset string `yaml:"asset" json:"asset"`
	mesh  *meshasset.Mesh
}

// AppearanceMesh exposes immutable resolved data to lower geometry consumers.
// It is deliberately not a facade export or serialized project field.
func AppearanceMesh(a *Appearance) *meshasset.Mesh {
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
