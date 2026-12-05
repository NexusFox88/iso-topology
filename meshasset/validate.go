package meshasset

import (
	"fmt"
	"math"
)

// Validate protects renderers accepting programmatically constructed meshes as
// well as imported assets. It does not repair or mutate authored geometry.
func (m *Mesh) Validate() error {
	if m == nil {
		return fmt.Errorf("node model is missing")
	}
	l := DefaultLimits()
	if len(m.Positions) == 0 || len(m.Positions) > l.Vertices || len(m.Normals) != len(m.Positions) || len(m.Triangles) == 0 || len(m.Triangles) > l.Triangles || len(m.Materials) == 0 {
		return fmt.Errorf("invalid model geometry counts")
	}
	for i, p := range m.Positions {
		for k, v := range p {
			if !finite(v) || math.Abs(v) > 1e12 || !finite(m.Normals[i][k]) {
				return fmt.Errorf("invalid model position or normal")
			}
		}
	}
	for _, t := range m.Triangles {
		for _, i := range t.Vertices {
			if i < 0 || i >= len(m.Positions) {
				return fmt.Errorf("invalid triangle vertex")
			}
		}
		if t.Material < 0 || t.Material >= len(m.Materials) {
			return fmt.Errorf("invalid triangle material")
		}
	}
	for _, m := range m.Materials {
		for _, v := range []float64{m.BaseColor[0], m.BaseColor[1], m.BaseColor[2], m.BaseColor[3], m.Metallic, m.Roughness, m.Emissive[0], m.Emissive[1], m.Emissive[2]} {
			if !finite(v) || v < 0 || v > 1 {
				return fmt.Errorf("invalid material factor")
			}
		}
		if m.BaseColor[3] != 1 {
			return fmt.Errorf("only opaque model materials are supported")
		}
	}
	for k, v := range m.Size() {
		if !finite(v) || v < 0 || !finite(m.Min[k]) || !finite(m.Max[k]) {
			return fmt.Errorf("invalid model bounds")
		}
	}
	for _, t := range m.Triangles {
		for _, i := range t.Vertices {
			for k, v := range m.Positions[i] {
				if v < m.Min[k] || v > m.Max[k] {
					return fmt.Errorf("model bounds exclude a triangle")
				}
			}
		}
	}
	return nil
}
