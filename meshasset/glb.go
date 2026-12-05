package meshasset

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
)

// Limits bound bytes and expanded scene geometry, not just the source mesh.
// Zero values use defaults; negative values are invalid.
type Limits struct{ Bytes, Vertices, Triangles, Nodes, Depth int }

func DefaultLimits() Limits { return Limits{16 << 20, 100000, 100000, 2048, 64} }
func (l Limits) resolved() (Limits, error) {
	d := DefaultLimits()
	targets := []*int{&l.Bytes, &l.Vertices, &l.Triangles, &l.Nodes, &l.Depth}
	defaults := []int{d.Bytes, d.Vertices, d.Triangles, d.Nodes, d.Depth}
	for i, p := range targets {
		if *p < 0 {
			return l, fmt.Errorf("negative model limit")
		}
		if *p == 0 {
			*p = defaults[i]
		}
	}
	return l, nil
}

type glNode struct {
	Mesh        *int                       `json:"mesh"`
	Children    []int                      `json:"children"`
	Matrix      []float64                  `json:"matrix"`
	Translation []float64                  `json:"translation"`
	Rotation    []float64                  `json:"rotation"`
	Scale       []float64                  `json:"scale"`
	Skin        *int                       `json:"skin"`
	Extensions  map[string]json.RawMessage `json:"extensions"`
}
type glPrimitive struct {
	Attributes map[string]int             `json:"attributes"`
	Indices    *int                       `json:"indices"`
	Material   *int                       `json:"material"`
	Mode       *int                       `json:"mode"`
	Targets    []json.RawMessage          `json:"targets"`
	Extensions map[string]json.RawMessage `json:"extensions"`
}
type glAccessor struct {
	BufferView    *int            `json:"bufferView"`
	ByteOffset    int             `json:"byteOffset"`
	ComponentType int             `json:"componentType"`
	Count         int             `json:"count"`
	Type          string          `json:"type"`
	Normalized    bool            `json:"normalized"`
	Sparse        json.RawMessage `json:"sparse"`
}
type glView struct {
	Buffer     int `json:"buffer"`
	ByteOffset int `json:"byteOffset"`
	ByteLength int `json:"byteLength"`
	ByteStride int `json:"byteStride"`
}
type glMaterial struct {
	Name string `json:"name"`
	PBR  struct {
		BaseColor    []float64       `json:"baseColorFactor"`
		Metallic     *float64        `json:"metallicFactor"`
		Roughness    *float64        `json:"roughnessFactor"`
		BaseTexture  json.RawMessage `json:"baseColorTexture"`
		MetalTexture json.RawMessage `json:"metallicRoughnessTexture"`
	} `json:"pbrMetallicRoughness"`
	Emissive         []float64                  `json:"emissiveFactor"`
	AlphaMode        string                     `json:"alphaMode"`
	DoubleSided      bool                       `json:"doubleSided"`
	NormalTexture    json.RawMessage            `json:"normalTexture"`
	EmissiveTexture  json.RawMessage            `json:"emissiveTexture"`
	OcclusionTexture json.RawMessage            `json:"occlusionTexture"`
	Extensions       map[string]json.RawMessage `json:"extensions"`
}
type glDocument struct {
	Asset struct {
		Version    string `json:"version"`
		MinVersion string `json:"minVersion"`
	} `json:"asset"`
	Buffers []struct {
		URI        string `json:"uri"`
		ByteLength int    `json:"byteLength"`
	} `json:"buffers"`
	BufferViews []glView     `json:"bufferViews"`
	Accessors   []glAccessor `json:"accessors"`
	Materials   []glMaterial `json:"materials"`
	Meshes      []struct {
		Primitives []glPrimitive `json:"primitives"`
		Weights    []float64     `json:"weights"`
	} `json:"meshes"`
	Nodes  []glNode `json:"nodes"`
	Scenes []struct {
		Nodes []int `json:"nodes"`
	} `json:"scenes"`
	Scene              *int                       `json:"scene"`
	Animations         []json.RawMessage          `json:"animations"`
	Skins              []json.RawMessage          `json:"skins"`
	Images             []json.RawMessage          `json:"images"`
	ExtensionsRequired []string                   `json:"extensionsRequired"`
	Extensions         map[string]json.RawMessage `json:"extensions"`
}
type decoder struct {
	doc    glDocument
	bin    []byte
	limits Limits
	out    *Mesh
}

// DecodeGLB resolves a static, self-contained GLB 2 scene into Z-up geometry.
// It performs no file, network or runtime calls. Unsupported visual features
// fail explicitly rather than silently changing the submitted appearance.
func DecodeGLB(data []byte, limits Limits) (*Mesh, error) {
	l, err := limits.resolved()
	if err != nil {
		return nil, err
	}
	if len(data) > l.Bytes {
		return nil, fmt.Errorf("model exceeds %d byte limit", l.Bytes)
	}
	if len(data) < 20 || binary.LittleEndian.Uint32(data) != 0x46546c67 || binary.LittleEndian.Uint32(data[4:]) != 2 || uint64(binary.LittleEndian.Uint32(data[8:])) != uint64(len(data)) {
		return nil, fmt.Errorf("invalid GLB 2 header")
	}
	var js, bin []byte
	chunks := 0
	for off := 12; off < len(data); {
		if len(data)-off < 8 {
			return nil, fmt.Errorf("truncated GLB chunk")
		}
		size := uint64(binary.LittleEndian.Uint32(data[off:]))
		kind := binary.LittleEndian.Uint32(data[off+4:])
		off += 8
		if size%4 != 0 || size > uint64(len(data)-off) {
			return nil, fmt.Errorf("invalid GLB chunk length")
		}
		payload := data[off : off+int(size)]
		off += int(size)
		if chunks == 0 && kind != 0x4e4f534a {
			return nil, fmt.Errorf("GLB JSON must be first")
		}
		switch kind {
		case 0x4e4f534a:
			if js != nil {
				return nil, fmt.Errorf("duplicate JSON chunk")
			}
			js = payload
		case 0x004e4942:
			if bin != nil || chunks != 1 {
				return nil, fmt.Errorf("invalid BIN chunk order")
			}
			bin = payload
		}
		chunks++
	}
	d := decoder{bin: bin, limits: l, out: &Mesh{}}
	if err := json.Unmarshal(js, &d.doc); err != nil {
		return nil, fmt.Errorf("model JSON: %w", err)
	}
	g := &d.doc
	if g.Asset.Version != "2.0" || (g.Asset.MinVersion != "" && g.Asset.MinVersion != "2.0") {
		return nil, fmt.Errorf("unsupported glTF version")
	}
	if len(g.ExtensionsRequired) > 0 || len(g.Extensions) > 0 {
		return nil, fmt.Errorf("unsupported glTF extensions")
	}
	if len(g.Animations) > 0 || len(g.Skins) > 0 {
		return nil, fmt.Errorf("animated or skinned models are not supported")
	}
	if len(g.Images) > 0 {
		return nil, fmt.Errorf("textured models are not supported")
	}
	if len(g.Buffers) != 1 || g.Buffers[0].URI != "" {
		return nil, fmt.Errorf("model must contain one embedded buffer; external resources are not allowed")
	}
	n := g.Buffers[0].ByteLength
	if n <= 0 || n > len(bin) || len(bin)-n > 3 {
		return nil, fmt.Errorf("invalid embedded buffer length")
	}
	d.bin = bin[:n]
	if len(g.Nodes) == 0 || len(g.Nodes) > l.Nodes {
		return nil, fmt.Errorf("invalid node count or node limit exceeded")
	}
	if err := d.materials(); err != nil {
		return nil, err
	}
	if err := d.scene(); err != nil {
		return nil, err
	}
	if len(d.out.Triangles) == 0 {
		return nil, fmt.Errorf("model has no non-degenerate triangles")
	}
	d.out.Min = Vec3{math.Inf(1), math.Inf(1), math.Inf(1)}
	d.out.Max = Vec3{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	// Only drawable vertices contribute to bounds; unused accessor elements must
	// not shrink the visible object when it is normalized into a node footprint.
	for _, t := range d.out.Triangles {
		for _, i := range t.Vertices {
			for a, v := range d.out.Positions[i] {
				d.out.Min[a] = math.Min(d.out.Min[a], v)
				d.out.Max[a] = math.Max(d.out.Max[a], v)
			}
		}
	}
	sum := sha256.Sum256(data)
	d.out.SHA256 = hex.EncodeToString(sum[:])
	return d.out, nil
}

func (d *decoder) materials() error {
	for i, m := range d.doc.Materials {
		if len(m.PBR.BaseTexture)+len(m.PBR.MetalTexture)+len(m.NormalTexture)+len(m.EmissiveTexture)+len(m.OcclusionTexture) > 0 {
			return fmt.Errorf("material %d: textures are not supported", i)
		}
		if len(m.Extensions) > 0 {
			return fmt.Errorf("material %d: extensions are not supported", i)
		}
		if m.AlphaMode != "" && m.AlphaMode != "OPAQUE" {
			return fmt.Errorf("material %d: transparent materials are not supported", i)
		}
		out := Material{Name: m.Name, BaseColor: [4]float64{1, 1, 1, 1}, Metallic: 1, Roughness: 1, DoubleSided: m.DoubleSided}
		if len(m.PBR.BaseColor) > 0 {
			if len(m.PBR.BaseColor) != 4 {
				return fmt.Errorf("invalid material color")
			}
			copy(out.BaseColor[:], m.PBR.BaseColor)
		}
		if m.PBR.Metallic != nil {
			out.Metallic = *m.PBR.Metallic
		}
		if m.PBR.Roughness != nil {
			out.Roughness = *m.PBR.Roughness
		}
		if len(m.Emissive) > 0 {
			if len(m.Emissive) != 3 {
				return fmt.Errorf("invalid emissive color")
			}
			copy(out.Emissive[:], m.Emissive)
		}
		values := append([]float64{out.Metallic, out.Roughness}, out.BaseColor[:]...)
		values = append(values, out.Emissive[:]...)
		for _, v := range values {
			if !finite(v) || v < 0 || v > 1 {
				return fmt.Errorf("material %d: factor outside [0,1]", i)
			}
		}
		// OPAQUE ignores the alpha factor, per glTF 2.0.
		out.BaseColor[3] = 1
		d.out.Materials = append(d.out.Materials, out)
	}
	d.out.Materials = append(d.out.Materials, Material{BaseColor: [4]float64{1, 1, 1, 1}, Metallic: 1, Roughness: 1})
	return nil
}

func (d *decoder) scene() error {
	g := &d.doc
	parents := make([]int, len(g.Nodes))
	for _, n := range g.Nodes {
		for _, c := range n.Children {
			if c < 0 || c >= len(g.Nodes) {
				return fmt.Errorf("invalid child node")
			}
			parents[c]++
			if parents[c] > 1 {
				return fmt.Errorf("node has multiple parents")
			}
		}
	}
	var roots []int
	if len(g.Scenes) > 0 {
		s := 0
		if g.Scene != nil {
			s = *g.Scene
		}
		if s < 0 || s >= len(g.Scenes) {
			return fmt.Errorf("invalid default scene")
		}
		roots = g.Scenes[s].Nodes
	} else {
		if g.Scene != nil {
			return fmt.Errorf("default scene has no scenes")
		}
		for i, n := range parents {
			if n == 0 {
				roots = append(roots, i)
			}
		}
	}
	if len(roots) == 0 {
		return fmt.Errorf("model scene has no roots")
	}
	seen := make([]bool, len(g.Nodes))
	var visit func(int, matrix, int) error
	visit = func(i int, parent matrix, depth int) error {
		if i < 0 || i >= len(g.Nodes) {
			return fmt.Errorf("invalid scene node")
		}
		if depth > d.limits.Depth {
			return fmt.Errorf("model hierarchy exceeds depth limit")
		}
		if seen[i] {
			return fmt.Errorf("cyclic or repeated node in scene")
		}
		seen[i] = true
		n := g.Nodes[i]
		if n.Skin != nil || len(n.Extensions) > 0 {
			return fmt.Errorf("unsupported node deformation or extension")
		}
		local, err := nodeMatrix(n)
		if err != nil {
			return fmt.Errorf("node %d: %w", i, err)
		}
		world := multiply(parent, local)
		for _, v := range world {
			if !finite(v) || math.Abs(v) > 1e12 {
				return fmt.Errorf("node transform exceeds numeric range")
			}
		}
		if det := world.determinant(); !finite(det) || math.Abs(det) < 1e-15 {
			return fmt.Errorf("degenerate world transform")
		}
		if n.Mesh != nil {
			mi := *n.Mesh
			if mi < 0 || mi >= len(g.Meshes) {
				return fmt.Errorf("invalid mesh reference")
			}
			if len(g.Meshes[mi].Weights) > 0 {
				return fmt.Errorf("morph weights are not supported")
			}
			for _, p := range g.Meshes[mi].Primitives {
				if err := d.primitive(p, world, i+1); err != nil {
					return fmt.Errorf("node %d: %w", i, err)
				}
			}
		}
		for _, c := range n.Children {
			if err := visit(c, world, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	for _, r := range roots {
		if r < 0 || r >= len(parents) || parents[r] != 0 {
			return fmt.Errorf("invalid scene root")
		}
		if err := visit(r, identity(), 1); err != nil {
			return err
		}
	}
	return nil
}

// accessor returns an already range-checked view. Arithmetic is checked against
// actual slice lengths before multiplication, including on 32-bit/WASM builds.
func (d *decoder) accessor(index int, kind string, components int) (glAccessor, []byte, int, error) {
	fail := func(s string) (glAccessor, []byte, int, error) {
		return glAccessor{}, nil, 0, fmt.Errorf("accessor: %s", s)
	}
	if index < 0 || index >= len(d.doc.Accessors) {
		return fail("invalid index")
	}
	a := d.doc.Accessors[index]
	if a.Type != kind || a.Count <= 0 || a.Normalized || len(a.Sparse) > 0 {
		return fail("unsupported type, sparse data, normalization or count")
	}
	if a.BufferView == nil || *a.BufferView < 0 || *a.BufferView >= len(d.doc.BufferViews) {
		return fail("invalid buffer view")
	}
	v := d.doc.BufferViews[*a.BufferView]
	size := 0
	switch a.ComponentType {
	case 5121:
		size = 1
	case 5123:
		size = 2
	case 5125, 5126:
		size = 4
	default:
		return fail("unsupported component type")
	}
	if v.Buffer != 0 || v.ByteOffset < 0 || v.ByteLength <= 0 || v.ByteOffset > len(d.bin) || v.ByteLength > len(d.bin)-v.ByteOffset {
		return fail("buffer view outside embedded data")
	}
	width := components * size
	stride := v.ByteStride
	if stride == 0 {
		stride = width
	} else if stride < width || stride > 252 || stride%4 != 0 {
		return fail("invalid byte stride")
	}
	if a.ByteOffset < 0 || a.ByteOffset%size != 0 || v.ByteOffset%size != 0 || a.ByteOffset > v.ByteLength || width > v.ByteLength-a.ByteOffset {
		return fail("invalid element offset")
	}
	if a.Count-1 > (v.ByteLength-a.ByteOffset-width)/stride {
		return fail("elements exceed buffer view")
	}
	start := v.ByteOffset + a.ByteOffset
	return a, d.bin[start : v.ByteOffset+v.ByteLength], stride, nil
}
func (d *decoder) vectors(index int) ([]Vec3, error) {
	a, data, stride, err := d.accessor(index, "VEC3", 3)
	if err != nil {
		return nil, err
	}
	if a.ComponentType != 5126 {
		return nil, fmt.Errorf("positions/normals must use float32")
	}
	if a.Count > d.limits.Vertices-len(d.out.Positions) {
		return nil, fmt.Errorf("expanded model exceeds vertex limit")
	}
	out := make([]Vec3, a.Count)
	for i := range out {
		for j := range out[i] {
			v := float64(math.Float32frombits(binary.LittleEndian.Uint32(data[i*stride+j*4:])))
			if !finite(v) || math.Abs(v) > 1e12 {
				return nil, fmt.Errorf("non-finite or excessive vertex value")
			}
			out[i][j] = v
		}
	}
	return out, nil
}
func (d *decoder) primitive(p glPrimitive, world matrix, instance int) error {
	if p.Mode != nil && *p.Mode != 4 || len(p.Targets) > 0 || len(p.Extensions) > 0 {
		return fmt.Errorf("only static triangle primitives are supported")
	}
	for name := range p.Attributes {
		if name != "POSITION" && name != "NORMAL" && name != "TEXCOORD_0" {
			return fmt.Errorf("unsupported vertex attribute %q", name)
		}
	}
	pi, ok := p.Attributes["POSITION"]
	if !ok {
		return fmt.Errorf("primitive has no positions")
	}
	pos, err := d.vectors(pi)
	if err != nil {
		return err
	}
	var normals []Vec3
	if ni, ok := p.Attributes["NORMAL"]; ok {
		normals, err = d.vectors(ni)
		if err != nil {
			return err
		}
		if len(normals) != len(pos) {
			return fmt.Errorf("normal count differs from position count")
		}
	}
	indices := make([]int, 0)
	if p.Indices != nil {
		a, data, stride, err := d.accessor(*p.Indices, "SCALAR", 1)
		if err != nil {
			return err
		}
		if a.ComponentType == 5126 {
			return fmt.Errorf("indices must be unsigned integers")
		}
		if d.doc.BufferViews[*a.BufferView].ByteStride != 0 {
			return fmt.Errorf("index buffer must not have byte stride")
		}
		if a.Count%3 != 0 || a.Count/3 > d.limits.Triangles-len(d.out.Triangles) {
			return fmt.Errorf("invalid triangle count or triangle limit exceeded")
		}
		indices = make([]int, a.Count)
		for i := range indices {
			var v uint32
			switch a.ComponentType {
			case 5121:
				v = uint32(data[i*stride])
			case 5123:
				v = uint32(binary.LittleEndian.Uint16(data[i*stride:]))
			case 5125:
				v = binary.LittleEndian.Uint32(data[i*stride:])
			}
			if uint64(v) >= uint64(len(pos)) {
				return fmt.Errorf("index exceeds position count")
			}
			indices[i] = int(v)
		}
	} else {
		if len(pos)%3 != 0 || len(pos)/3 > d.limits.Triangles-len(d.out.Triangles) {
			return fmt.Errorf("invalid triangle count or triangle limit exceeded")
		}
		indices = make([]int, len(pos))
		for i := range indices {
			indices[i] = i
		}
	}
	mat := len(d.out.Materials) - 1
	if p.Material != nil {
		mat = *p.Material
		if mat < 0 || mat >= len(d.doc.Materials) {
			return fmt.Errorf("invalid material reference")
		}
	}
	base := len(d.out.Positions)
	for i, v := range pos {
		pos[i] = zUp(world.point(v))
		for _, x := range pos[i] {
			if !finite(x) || math.Abs(x) > 1e12 {
				return fmt.Errorf("transformed vertex exceeds numeric range")
			}
		}
	}
	// Generate geometric normals when absent. This follows authored shared
	// vertices; exporters can split vertices to request flat shading.
	if normals == nil {
		normals = make([]Vec3, len(pos))
		for i := 0; i < len(indices); i += 3 {
			a, b, c := indices[i], indices[i+1], indices[i+2]
			if world.determinant() < 0 {
				b, c = c, b
			}
			n := cross(sub(pos[b], pos[a]), sub(pos[c], pos[a]))
			for _, v := range []int{a, b, c} {
				for k := 0; k < 3; k++ {
					normals[v][k] += n[k]
				}
			}
		}
		for i := range normals {
			normals[i] = unit(normals[i])
		}
	} else {
		for i, n := range normals {
			normals[i] = zUp(world.normal(n))
			if normals[i] == (Vec3{}) {
				return fmt.Errorf("zero vertex normal")
			}
		}
	}
	d.out.Positions = append(d.out.Positions, pos...)
	d.out.Normals = append(d.out.Normals, normals...)
	for i := 0; i < len(indices); i += 3 {
		a, b, c := indices[i], indices[i+1], indices[i+2]
		if world.determinant() < 0 {
			b, c = c, b
		}
		if cross(sub(pos[b], pos[a]), sub(pos[c], pos[a])) == (Vec3{}) {
			continue
		}
		d.out.Triangles = append(d.out.Triangles, Triangle{Instance: instance, Vertices: [3]int{base + a, base + b, base + c}, Material: mat})
	}
	return nil
}
