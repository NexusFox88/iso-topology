package meshasset

import (
	"fmt"
	"math"
	"sort"
)

// Volume certifies a closed, consistently oriented triangle boundary. Each
// GLB instance uses its oriented boundary (including inner cavities);
// independently placed instances form a union.
// An open mesh can still be drawn, but it cannot certify interior collisions.
type Volume struct {
	triangles  [][3]Vec3
	components [][]int
	instances  []int
	signs      []int
	min, max   Vec3
}

func NewVolume(m *Mesh) (*Volume, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}
	v := &Volume{min: m.Min, max: m.Max, triangles: make([][3]Vec3, len(m.Triangles))}
	type vertex struct {
		instance int
		p        Vec3
	}
	vertices := map[vertex]int{}
	type edge struct{ a, b int }
	type occurrence struct{ triangle, direction, count int }
	edges := map[edge]occurrence{}
	parent := make([]int, len(m.Triangles))
	for i := range parent {
		parent[i] = i
	}
	var root func(int) int
	root = func(i int) int {
		for parent[i] != i {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	for i, t := range m.Triangles {
		var ids [3]int
		for k, n := range t.Vertices {
			p := m.Positions[n]
			v.triangles[i][k] = p
			key := vertex{t.Instance, p}
			id, ok := vertices[key]
			if !ok {
				id = len(vertices)
				vertices[key] = id
			}
			ids[k] = id
		}
		if ids[0] == ids[1] || ids[1] == ids[2] || ids[0] == ids[2] || cross(sub(v.triangles[i][1], v.triangles[i][0]), sub(v.triangles[i][2], v.triangles[i][0])) == (Vec3{}) {
			return nil, fmt.Errorf("degenerate model boundary")
		}
		for k, a := range ids {
			b := ids[(k+1)%3]
			dir := 1
			if a > b {
				a, b = b, a
				dir = -1
			}
			e := edge{a, b}
			old, ok := edges[e]
			if !ok {
				edges[e] = occurrence{i, dir, 1}
				continue
			}
			if old.count != 1 || old.direction == dir {
				return nil, fmt.Errorf("non-manifold or inconsistently oriented model boundary")
			}
			parent[root(i)] = root(old.triangle)
			old.count++
			edges[e] = old
		}
	}
	for _, e := range edges {
		if e.count != 2 {
			return nil, fmt.Errorf("open model boundary")
		}
	}
	components := map[int]int{}
	for i := range parent {
		r := root(i)
		ci, ok := components[r]
		if !ok {
			ci = len(v.components)
			components[r] = ci
			v.components = append(v.components, nil)
		}
		v.components[ci] = append(v.components[ci], i)
	}
	for _, component := range v.components {
		v.instances = append(v.instances, m.Triangles[component[0]].Instance)
		origin := v.triangles[component[0]][0]
		signed := 0.0
		for _, i := range component {
			f := v.triangles[i]
			signed += dot(sub(f[0], origin), cross(sub(f[1], origin), sub(f[2], origin)))
		}
		if signed == 0 || !finite(signed) {
			return nil, fmt.Errorf("model boundary has no finite oriented volume")
		}
		sign := 1
		if signed < 0 {
			sign = -1
		}
		v.signs = append(v.signs, sign)
	}
	return v, nil
}

func dot(a, b Vec3) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }
func length(a Vec3) float64 { return math.Sqrt(dot(a, a)) }

// Intervals returns positive-length intervals strictly inside the model along
// a+t*(b-a). Surface contact and tangency are excluded. Work exhaustion is an
// explicit error, never an empty/collision-free verdict.
func (v *Volume) Intervals(a, b Vec3) ([][2]float64, error) {
	if v == nil {
		return nil, fmt.Errorf("unverified model volume")
	}
	for k := range a {
		if !finite(a[k]) || !finite(b[k]) {
			return nil, fmt.Errorf("non-finite volume query")
		}
	}
	delta := sub(b, a)
	if delta == (Vec3{}) {
		return nil, nil
	}
	lo, hi := 0., 1.
	for k, d := range delta {
		if d == 0 {
			if a[k] <= v.min[k] || a[k] >= v.max[k] {
				return nil, nil
			}
			continue
		}
		u, w := (v.min[k]-a[k])/d, (v.max[k]-a[k])/d
		if u > w {
			u, w = w, u
		}
		lo, hi = math.Max(lo, u), math.Min(hi, w)
	}
	if hi <= lo {
		return nil, nil
	}
	cuts := []float64{lo, hi}
	work := 4000000
	for _, tri := range v.triangles {
		if t, ok := segmentTriangle(a, delta, tri); ok && t > lo && t < hi {
			cuts = append(cuts, t)
		}
	}
	sort.Float64s(cuts)
	unique := cuts[:0]
	for _, t := range cuts {
		if len(unique) == 0 || t > unique[len(unique)-1] {
			unique = append(unique, t)
		}
	}
	var out [][2]float64
	for i := 1; i < len(unique); i++ {
		low, high := unique[i-1], unique[i]
		if high <= low {
			continue
		}
		mid := low + (high-low)/2
		if mid == low || mid == high {
			return nil, fmt.Errorf("model interval exceeds floating-point resolution")
		}
		p := Vec3{a[0] + delta[0]*mid, a[1] + delta[1]*mid, a[2] + delta[2]*mid}
		inside, err := v.contains(p, &work)
		if err != nil {
			return nil, err
		}
		if inside {
			if len(out) > 0 && out[len(out)-1][1] == low {
				out[len(out)-1][1] = high
			} else {
				out = append(out, [2]float64{low, high})
			}
		}
	}
	return out, nil
}
func segmentTriangle(origin, direction Vec3, t [3]Vec3) (float64, bool) {
	e1, e2 := sub(t[1], t[0]), sub(t[2], t[0])
	p := cross(direction, e2)
	det := dot(e1, p)
	if det == 0 {
		return 0, false
	}
	s := sub(origin, t[0])
	u := dot(s, p) / det
	if u < -1e-14 || u > 1+1e-14 {
		return 0, false
	}
	q := cross(s, e1)
	w := dot(direction, q) / det
	if w < -1e-14 || u+w > 1+1e-14 {
		return 0, false
	}
	// Shared-edge intersections must produce the same parameter regardless
	// of which adjacent triangle was visited. Canonical edge ordering avoids
	// artificial one-ULP slivers without merging distinct thin features.
	if math.Abs(u) < 1e-14 {
		if at, ok := edgeParameter(origin, direction, t[0], t[2]); ok {
			return at, true
		}
	}
	if math.Abs(w) < 1e-14 {
		if at, ok := edgeParameter(origin, direction, t[0], t[1]); ok {
			return at, true
		}
	}
	if math.Abs(1-u-w) < 1e-14 {
		if at, ok := edgeParameter(origin, direction, t[1], t[2]); ok {
			return at, true
		}
	}
	return dot(e2, q) / det, true
}
func (v *Volume) contains(p Vec3, work *int) (bool, error) {
	const machineEpsilon = 2.220446049250313e-16
	type rangeCount struct{ low, high, boundaries int }
	counts := map[int]rangeCount{}
	for ci, component := range v.components {
		winding := 0.
		boundary := false
		for _, i := range component {
			*work--
			if *work < 0 {
				return false, fmt.Errorf("model volume query exceeds work budget")
			}
			tri := v.triangles[i]
			a, b, c := sub(tri[0], p), sub(tri[1], p), sub(tri[2], p)
			n := cross(sub(tri[1], tri[0]), sub(tri[2], tri[0]))
			nl := length(n)
			planeDistance := dot(a, n)
			planeError := 32 * machineEpsilon * (math.Abs(a[0]*n[0]) + math.Abs(a[1]*n[1]) + math.Abs(a[2]*n[2]))
			if planeDistance != 0 && math.Abs(planeDistance) <= planeError {
				return false, fmt.Errorf("uncertain model surface contact")
			}
			if planeDistance == 0 {
				// A coplanar point on the triangle is contact, not open interior.
				u := dot(cross(a, b), n)
				w := dot(cross(b, c), n)
				z := dot(cross(c, a), n)
				tol := 32 * machineEpsilon * nl * math.Max(length(cross(a, b)), math.Max(length(cross(b, c)), length(cross(c, a))))
				if u >= -tol && w >= -tol && z >= -tol {
					boundary = true
					break
				}
			}
			la, lb, lc := length(a), length(b), length(c)
			winding += 2 * math.Atan2(dot(a, cross(b, c)), la*lb*lc+dot(a, b)*lc+dot(b, c)*la+dot(c, a)*lb)
		}
		count := counts[v.instances[ci]]
		if boundary {
			if v.signs[ci] > 0 {
				count.high++
			} else {
				count.low--
			}
			count.boundaries++
		} else {
			turns := winding / (4 * math.Pi)
			rounded := math.Round(turns)
			if math.Abs(turns-rounded) > 1e-5 {
				return false, fmt.Errorf("uncertain model winding")
			}
			count.low += int(rounded)
			count.high += int(rounded)
		}
		counts[v.instances[ci]] = count
	}
	uncertain := false
	for _, count := range counts {
		if count.low > 0 || count.high < 0 {
			return true, nil
		}
		if count.low != count.high && count.boundaries > 1 {
			uncertain = true
		}
	}
	if uncertain {
		return false, fmt.Errorf("ambiguous coincident model boundaries")
	}
	return false, nil
}

func edgeParameter(origin, direction, a, b Vec3) (float64, bool) {
	for k := 0; k < 3; k++ {
		if a[k] == b[k] {
			continue
		}
		if a[k] > b[k] {
			a, b = b, a
		}
		break
	}
	e, q := sub(b, a), sub(a, origin)
	best := 0.
	parameter := 0.
	for i := 0; i < 3; i++ {
		for j := i + 1; j < 3; j++ {
			den := direction[i]*e[j] - direction[j]*e[i]
			if math.Abs(den) > best {
				best = math.Abs(den)
				parameter = (q[i]*e[j] - q[j]*e[i]) / den
			}
		}
	}
	return parameter, best > 0
}
