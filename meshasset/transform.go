package meshasset

import (
	"fmt"
	"math"
)

type matrix [16]float64 // glTF column-major
func identity() matrix  { return matrix{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1} }
func multiply(a, b matrix) (m matrix) {
	for col := 0; col < 4; col++ {
		for row := 0; row < 4; row++ {
			for k := 0; k < 4; k++ {
				m[col*4+row] += a[k*4+row] * b[col*4+k]
			}
		}
	}
	return
}
func (m matrix) point(p Vec3) Vec3 {
	return Vec3{m[0]*p[0] + m[4]*p[1] + m[8]*p[2] + m[12], m[1]*p[0] + m[5]*p[1] + m[9]*p[2] + m[13], m[2]*p[0] + m[6]*p[1] + m[10]*p[2] + m[14]}
}
func (m matrix) determinant() float64 {
	return m[0]*(m[5]*m[10]-m[9]*m[6]) - m[4]*(m[1]*m[10]-m[9]*m[2]) + m[8]*(m[1]*m[6]-m[5]*m[2])
}
func (m matrix) normal(n Vec3) Vec3 {
	// Cofactor matrix is inverse transpose times determinant. Preserve the sign
	// under reflection; triangle winding is corrected separately.
	d := m.determinant()
	return unit(Vec3{
		((m[5]*m[10]-m[9]*m[6])*n[0] + (m[9]*m[2]-m[1]*m[10])*n[1] + (m[1]*m[6]-m[5]*m[2])*n[2]) / d,
		((m[8]*m[6]-m[4]*m[10])*n[0] + (m[0]*m[10]-m[8]*m[2])*n[1] + (m[4]*m[2]-m[0]*m[6])*n[2]) / d,
		((m[4]*m[9]-m[8]*m[5])*n[0] + (m[8]*m[1]-m[0]*m[9])*n[1] + (m[0]*m[5]-m[4]*m[1])*n[2]) / d,
	})
}
func nodeMatrix(n glNode) (matrix, error) {
	m := identity()
	if len(n.Matrix) > 0 {
		if len(n.Matrix) != 16 || len(n.Translation)+len(n.Rotation)+len(n.Scale) > 0 {
			return m, fmt.Errorf("invalid matrix/TRS transform")
		}
		copy(m[:], n.Matrix)
		if m[3] != 0 || m[7] != 0 || m[11] != 0 || m[15] != 1 {
			return m, fmt.Errorf("non-affine node transform")
		}
	} else {
		if len(n.Translation) != 0 && len(n.Translation) != 3 || len(n.Scale) != 0 && len(n.Scale) != 3 || len(n.Rotation) != 0 && len(n.Rotation) != 4 {
			return m, fmt.Errorf("invalid TRS dimensions")
		}
		if len(n.Rotation) > 0 {
			x, y, z, w := n.Rotation[0], n.Rotation[1], n.Rotation[2], n.Rotation[3]
			length := x*x + y*y + z*z + w*w
			if math.Abs(length-1) > 1e-4 {
				return m, fmt.Errorf("rotation quaternion must have unit length")
			}
			m = matrix{1 - 2*(y*y+z*z), 2 * (x*y + z*w), 2 * (x*z - y*w), 0, 2 * (x*y - z*w), 1 - 2*(x*x+z*z), 2 * (y*z + x*w), 0, 2 * (x*z + y*w), 2 * (y*z - x*w), 1 - 2*(x*x+y*y), 0, 0, 0, 0, 1}
		}
		if len(n.Scale) > 0 {
			for col := 0; col < 3; col++ {
				for row := 0; row < 3; row++ {
					m[4*col+row] *= n.Scale[col]
				}
			}
		}
		if len(n.Translation) > 0 {
			copy(m[12:15], n.Translation)
		}
	}
	for _, v := range m {
		if !finite(v) {
			return m, fmt.Errorf("non-finite transform")
		}
	}
	if d := m.determinant(); !finite(d) || math.Abs(d) < 1e-15 {
		return m, fmt.Errorf("singular node transform")
	}
	return m, nil
}
func zUp(p Vec3) Vec3 { return Vec3{p[0], -p[2], p[1]} }
