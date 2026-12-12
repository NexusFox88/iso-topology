package meshasset

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
)

// Assembly is bounded declarative geometry, not executable recipe metadata.
// Dimensions describe a layout frame; physical occupancy remains the triangles.
type Assembly struct {
	Highlights *bool          `json:"highlights,omitempty" yaml:"highlights,omitempty"`
	Shadow     *bool          `json:"shadow,omitempty" yaml:"shadow,omitempty"`
	Label      string         `json:"label,omitempty" yaml:"label,omitempty"` // surface or screen
	Finish     string         `json:"finish,omitempty" yaml:"finish,omitempty"`
	Color      string         `json:"color,omitempty" yaml:"color,omitempty"`
	Accent     string         `json:"accent,omitempty" yaml:"accent,omitempty"`
	Parts      []AssemblyPart `json:"parts" yaml:"parts"`
}

// AssemblyPart is attached inside its parent's frame. Size is proportional;
// Fixed overrides individual dimensions. Align is 0=start, .5=center, 1=end.
// Inset reserves fixed margins on each axis. No values contain executable code.
type AssemblyPart struct {
	ID       string          `json:"id" yaml:"id"`
	Parent   string          `json:"parent,omitempty" yaml:"parent,omitempty"`
	Shape    string          `json:"shape,omitempty" yaml:"shape,omitempty"`
	Size     Vec3            `json:"size,omitempty" yaml:"size,omitempty"`
	Fixed    Vec3            `json:"fixed,omitempty" yaml:"fixed,omitempty"`
	Inset    Vec3            `json:"inset,omitempty" yaml:"inset,omitempty"`
	Align    Vec3            `json:"align,omitempty" yaml:"align,omitempty"`
	Rotate   float64         `json:"rotate,omitempty" yaml:"rotate,omitempty"` // degrees around local Z
	Sides    int             `json:"sides,omitempty" yaml:"sides,omitempty"`   // prism only, 3..12
	Bevel    float64         `json:"bevel,omitempty" yaml:"bevel,omitempty"`
	Color    string          `json:"color,omitempty" yaml:"color,omitempty"`
	Material string          `json:"material,omitempty" yaml:"material,omitempty"` // body, accent, inset, metal
	Repeat   *AssemblyRepeat `json:"repeat,omitempty" yaml:"repeat,omitempty"`
}

// AssemblyRepeat describes decorative copies inside equally sized local cells.
// Copies remain parts of one node and never create graph nodes or ports.
type AssemblyRepeat struct {
	Axis  string  `json:"axis" yaml:"axis"`
	Count int     `json:"count" yaml:"count"`
	Gap   float64 `json:"gap,omitempty" yaml:"gap,omitempty"`
}

func AssemblyDimensions(w, d, h float64) Vec3 {
	v := Vec3{w, d, h}
	defaults := Vec3{160, 112, 48}
	for i := range v {
		if v[i] == 0 {
			v[i] = defaults[i]
		}
	}
	return v
}

// BuildAssembly resolves constraints in dependency order and emits immutable
// geometry in one bounded pass. It never changes the authored part graph.
func BuildAssembly(a *Assembly, dimensions Vec3) (*Mesh, error) {
	if a == nil || len(a.Parts) == 0 || len(a.Parts) > 32 {
		return nil, fmt.Errorf("assembly requires 1..32 parts")
	}
	for _, v := range dimensions {
		if !finite(v) || v <= 0 || v > 100000 {
			return nil, fmt.Errorf("assembly dimensions must be finite and in (0,100000]")
		}
	}
	if a.Label != "" && a.Label != "surface" && a.Label != "screen" {
		return nil, fmt.Errorf("assembly label must be surface or screen")
	}
	finish := a.Finish
	if finish == "" {
		finish = "matte"
	}
	if finish != "matte" && finish != "soft" {
		return nil, fmt.Errorf("assembly finish must be matte or soft")
	}
	base := a.Color
	if base == "" {
		if finish == "soft" {
			base = "#D7DFE6"
		} else {
			base = "#AAB9C5"
		}
	}
	for _, color := range []string{base, a.Accent} {
		if color != "" {
			if _, err := assemblyMaterial(color, finish); err != nil {
				return nil, err
			}
		}
	}
	index := map[string]int{}
	for i, p := range a.Parts {
		if p.ID == "" {
			return nil, fmt.Errorf("assembly part requires an id")
		}
		if _, ok := index[p.ID]; ok {
			return nil, fmt.Errorf("duplicate assembly part %q", p.ID)
		}
		index[p.ID] = i
	}
	type frame struct {
		origin, size Vec3
		depth        int
		angle        float64
	}
	frames := make([]frame, len(a.Parts))
	state := make([]uint8, len(a.Parts))
	m := &Mesh{Min: Vec3{}, Max: dimensions, nativeAssembly: true, assemblyShadow: a.Shadow == nil || *a.Shadow, assemblyHighlights: a.Highlights == nil || *a.Highlights}
	var resolve func(int, int) error
	resolve = func(i, depth int) error {
		if depth > 16 {
			return fmt.Errorf("assembly nesting exceeds 16")
		}
		if state[i] == 2 {
			return nil
		}
		if state[i] == 1 {
			return fmt.Errorf("assembly dependency cycle at %q", a.Parts[i].ID)
		}
		state[i] = 1
		p := a.Parts[i]
		parent := frame{size: dimensions}
		if p.Parent != "" {
			j, ok := index[p.Parent]
			if !ok {
				return fmt.Errorf("part %q has missing parent %q", p.ID, p.Parent)
			}
			if err := resolve(j, depth+1); err != nil {
				return err
			}
			if a.Parts[j].Repeat != nil && a.Parts[j].Repeat.Count > 1 {
				return fmt.Errorf("part %q cannot attach to repeated parent %q", p.ID, p.Parent)
			}
			parent = frames[j]
		}
		f := frame{depth: parent.depth + 1, angle: parent.angle + p.Rotate*math.Pi/180}
		if !finite(p.Rotate) || math.Abs(p.Rotate) > 360 {
			return fmt.Errorf("part %q rotate must be in [-360,360]", p.ID)
		}
		if f.depth > 16 {
			return fmt.Errorf("assembly nesting exceeds 16")
		}
		repeatAxis, copies, repeatStep := -1, 1, 0.0
		if r := p.Repeat; r != nil {
			switch r.Axis {
			case "x":
				repeatAxis = 0
			case "y":
				repeatAxis = 1
			case "z":
				repeatAxis = 2
			default:
				return fmt.Errorf("part %q repeat axis must be x, y or z", p.ID)
			}
			if r.Count < 1 || r.Count > 16 || !finite(r.Gap) || r.Gap < 0 {
				return fmt.Errorf("part %q repeat requires count 1..16 and finite nonnegative gap", p.ID)
			}
			copies = r.Count
		}
		for k := 0; k < 3; k++ {
			fraction := p.Size[k]
			if fraction == 0 {
				fraction = 1
			}
			for _, v := range []float64{fraction, p.Fixed[k], p.Inset[k], p.Align[k]} {
				if !finite(v) || v < 0 {
					return fmt.Errorf("part %q has invalid dimensions", p.ID)
				}
			}
			if fraction > 1 || p.Align[k] > 1 {
				return fmt.Errorf("part %q size and align must be in [0,1]", p.ID)
			}
			available := parent.size[k] - 2*p.Inset[k]
			if k == repeatAxis {
				available = (available - float64(copies-1)*p.Repeat.Gap) / float64(copies)
				repeatStep = available + p.Repeat.Gap
			}
			f.size[k] = available * fraction
			if p.Fixed[k] > 0 {
				f.size[k] = p.Fixed[k]
			}
			if available <= 0 || f.size[k] <= 0 || f.size[k] > available+1e-9 {
				return fmt.Errorf("part %q cannot fit parent on axis %d", p.ID, k)
			}
			f.origin[k] = p.Inset[k] + (available-f.size[k])*p.Align[k]
		}
		// Rotation must fit the allocated cell, not merely the root bounding box.
		// This keeps nested mounts from silently escaping their declared parent.
		localAngle := p.Rotate * math.Pi / 180
		rotatedW := math.Abs(math.Cos(localAngle))*f.size[0] + math.Abs(math.Sin(localAngle))*f.size[1]
		rotatedD := math.Abs(math.Sin(localAngle))*f.size[0] + math.Abs(math.Cos(localAngle))*f.size[1]
		for k, extent := range []float64{rotatedW, rotatedD} {
			limit := parent.size[k] - p.Inset[k]
			if k == repeatAxis {
				limit = p.Inset[k] + repeatStep - p.Repeat.Gap
			}
			center := f.origin[k] + f.size[k]/2
			if center-extent/2 < p.Inset[k]-1e-8 || center+extent/2 > limit+1e-8 {
				return fmt.Errorf("part %q rotation cannot fit parent on axis %d", p.ID, k)
			}
		}
		// Resolve placement in the parent's frame. Rotation is around the
		// child's centre, and descendants inherit that same local transform.
		localX, localY := f.origin[0]+f.size[0]/2, f.origin[1]+f.size[1]/2
		c, sn := math.Cos(parent.angle), math.Sin(parent.angle)
		centerX, centerY := parent.origin[0]+c*localX-sn*localY, parent.origin[1]+sn*localX+c*localY
		cc, ss := math.Cos(f.angle), math.Sin(f.angle)
		f.origin = Vec3{centerX - cc*f.size[0]/2 + ss*f.size[1]/2, centerY - ss*f.size[0]/2 - cc*f.size[1]/2, parent.origin[2] + f.origin[2]}
		if !finite(p.Bevel) || p.Bevel < 0 || p.Bevel*2 >= math.Min(f.size[0], math.Min(f.size[1], f.size[2])) && p.Bevel != 0 {
			return fmt.Errorf("part %q bevel does not fit dimensions", p.ID)
		}
		shape := p.Shape
		if shape == "" {
			shape = "box"
		}
		if shape != "box" && shape != "cylinder" && shape != "prism" {
			return fmt.Errorf("part %q shape must be box, cylinder or prism", p.ID)
		}
		sides := p.Sides
		if shape == "prism" {
			if sides == 0 {
				sides = 6
			}
			if sides < 3 || sides > 12 {
				return fmt.Errorf("part %q prism sides must be 3..12", p.ID)
			}
		} else if sides != 0 {
			return fmt.Errorf("part %q sides requires prism", p.ID)
		}
		color := p.Color
		if p.Material != "" && p.Material != "body" && p.Material != "accent" && p.Material != "inset" && p.Material != "metal" {
			return fmt.Errorf("part %q has unknown material", p.ID)
		}
		if color == "" {
			color = base
			switch p.Material {
			case "accent":
				color = a.Accent
				if color == "" {
					color = "#426B85"
					if finish == "soft" {
						color = "#849D8D"
					}
				}
			case "inset":
				color = "#35434F"
			case "metal":
				color = "#BAC4CC"
			}
		}
		material, err := assemblyMaterial(color, finish)
		if err != nil {
			return fmt.Errorf("part %q: %w", p.ID, err)
		}
		if p.Material == "metal" {
			material.Metallic = .65
			material.Roughness = .36
		}
		material.Name = p.ID
		m.Materials = append(m.Materials, material)
		mat := len(m.Materials) - 1
		for copyIndex := 0; copyIndex < copies; copyIndex++ {
			origin := f.origin
			shift := float64(copyIndex) * repeatStep
			switch repeatAxis {
			case 0:
				origin[0] += c * shift
				origin[1] += sn * shift
			case 1:
				origin[0] -= sn * shift
				origin[1] += c * shift
			case 2:
				origin[2] += shift
			}
			addAssemblySolid(m, origin, f.size, p.Bevel, f.angle, shape, sides, mat, i+copyIndex*len(a.Parts))
		}
		frames[i] = f
		state[i] = 2
		return nil
	}
	for i := range a.Parts {
		if err := resolve(i, 0); err != nil {
			return nil, err
		}
	}
	m.SHA256, _ = AssemblyHash(a, dimensions)
	for i := range m.Positions {
		for k, v := range m.Positions[i] {
			if v < 0 && v > -1e-8 {
				m.Positions[i][k] = 0
			}
			if v > dimensions[k] && v < dimensions[k]+1e-8 {
				m.Positions[i][k] = dimensions[k]
			}
		}
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return m, nil
}

func assemblyMaterial(color, finish string) (Material, error) {
	if len(color) != 7 || color[0] != '#' {
		return Material{}, fmt.Errorf("assembly color must be #RRGGBB")
	}
	v, err := strconv.ParseUint(color[1:], 16, 24)
	if err != nil {
		return Material{}, fmt.Errorf("assembly color must be #RRGGBB")
	}
	m := Material{BaseColor: [4]float64{0, 0, 0, 1}, Roughness: .78}
	if finish == "soft" {
		m.Roughness = .94
	}
	for k := 0; k < 3; k++ {
		s := float64((v>>uint(16-8*k))&255) / 255
		if s <= .04045 {
			m.BaseColor[k] = s / 12.92
		} else {
			m.BaseColor[k] = math.Pow((s+.055)/1.055, 2.4)
		}
	}
	return m, nil
}

func addAssemblySolid(m *Mesh, origin, size Vec3, b, angle float64, shape string, sides, material, instance int) {
	// Rings have a consistent CCW order seen from above. Separate normals on
	// each band preserve a restrained chamfer instead of smearing the silhouette.
	ring := func(z, inset float64) []Vec3 {
		var out []Vec3
		if shape == "cylinder" || shape == "prism" {
			n := sides
			if shape == "cylinder" {
				n = 32
			}
			for i := 0; i < n; i++ {
				a := 2 * math.Pi * float64(i) / float64(n)
				out = append(out, Vec3{size[0]/2 + (size[0]/2-inset)*math.Cos(a), size[1]/2 + (size[1]/2-inset)*math.Sin(a), z})
			}
		} else {
			out = []Vec3{{inset, inset, z}, {size[0] - inset, inset, z}, {size[0] - inset, size[1] - inset, z}, {inset, size[1] - inset, z}}
		}
		for i := range out {
			x, y := out[i][0], out[i][1]
			out[i][0] = math.Cos(angle)*x - math.Sin(angle)*y
			out[i][1] = math.Sin(angle)*x + math.Cos(angle)*y
			for k := 0; k < 3; k++ {
				out[i][k] += origin[k]
			}
		}
		return out
	}
	face := func(vertices ...Vec3) {
		normal := unit(cross(sub(vertices[1], vertices[0]), sub(vertices[2], vertices[0])))
		start := len(m.Positions)
		for _, v := range vertices {
			m.Positions = append(m.Positions, v)
			m.Normals = append(m.Normals, normal)
		}
		for j := 1; j+1 < len(vertices); j++ {
			m.Triangles = append(m.Triangles, Triangle{Instance: instance, Vertices: [3]int{start, start + j, start + j + 1}, Material: material})
		}
	}
	rings := [][]Vec3{ring(0, b)}
	if b > 0 {
		rings = append(rings, ring(b, 0), ring(size[2]-b, 0))
	}
	rings = append(rings, ring(size[2], b))
	bottom := append([]Vec3(nil), rings[0]...)
	for i, j := 0, len(bottom)-1; i < j; i, j = i+1, j-1 {
		bottom[i], bottom[j] = bottom[j], bottom[i]
	}
	face(bottom...)
	for r := 0; r+1 < len(rings); r++ {
		lo, hi := rings[r], rings[r+1]
		for i := range lo {
			j := (i + 1) % len(lo)
			face(lo[i], lo[j], hi[j], hi[i])
		}
	}
	face(rings[len(rings)-1]...)
}

// AssemblyHash identifies every authored parameter and resolved dimension. It
// lets readers reuse immutable geometry without trusting mutable pointer identity.
func AssemblyHash(a *Assembly, dimensions Vec3) (string, error) {
	payload, err := json.Marshal(struct {
		Assembly   *Assembly
		Dimensions Vec3
	}{a, dimensions})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:]), nil
}
