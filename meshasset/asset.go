package meshasset

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"sort"
)

// Asset is a portable, content-addressed model resource. Data contains only an
// embedded GLB, never a filesystem path or URL. References use its ID; human
// names are descriptive metadata and do not determine identity.
type Asset struct {
	Format string        `json:"format" yaml:"format"`
	Data   string        `json:"data" yaml:"data"`
	SHA256 string        `json:"sha256" yaml:"sha256"`
	Name   string        `json:"name,omitempty" yaml:"name,omitempty"`
	Recipe *RecipeSource `json:"recipe,omitempty" yaml:"recipe,omitempty"`
}

// NewAsset validates an uploaded/generated GLB before it enters a project.
func NewAsset(data []byte, name string, limits Limits) (Asset, error) {
	m, e := DecodeGLB(data, limits)
	if e != nil {
		return Asset{}, e
	}
	return Asset{Format: "glb", Data: base64.StdEncoding.EncodeToString(data), SHA256: m.SHA256, Name: name}, nil
}
func (a Asset) ID() string { return "sha256:" + a.SHA256 }

// Decode checks integrity and budgets before any model allocation. An exported
// project is self-contained; restoring it never fetches a missing resource.
func (a Asset) Decode(limits Limits) (*Mesh, error) {
	l, e := limits.resolved()
	if e != nil {
		return nil, e
	}
	if err := a.Recipe.validate(); err != nil {
		return nil, err
	}
	if a.Format != "glb" {
		return nil, fmt.Errorf("unsupported node model format %q", a.Format)
	}
	sum, e := hex.DecodeString(a.SHA256)
	if e != nil || len(sum) != 32 {
		return nil, fmt.Errorf("invalid model content digest")
	}
	// Avoid overflow in EncodedLen for caller-supplied large limits. The decoded
	// length is an upper bound and may include up to two padding bytes.
	if len(a.Data)/4 > l.Bytes/3+1 {
		return nil, fmt.Errorf("model exceeds encoded byte limit")
	}
	data, e := base64.StdEncoding.Strict().DecodeString(a.Data)
	if e != nil {
		return nil, fmt.Errorf("invalid embedded model encoding")
	}
	if base64.StdEncoding.EncodeToString(data) != a.Data {
		return nil, fmt.Errorf("embedded model must use canonical base64 encoding")
	}
	if len(data) > l.Bytes {
		return nil, fmt.Errorf("model exceeds byte limit")
	}
	actual := sha256.Sum256(data)
	if hex.EncodeToString(actual[:]) != a.SHA256 {
		return nil, fmt.Errorf("node model content digest mismatch")
	}
	return DecodeGLB(data, l)
}

// Library is a project's reusable model resource table. Editing a node changes
// its reference, so previous geometry stays available. Explicit same-geometry
// imports may refresh names and recipes; undo restores the complete source.
type Library map[string]Asset

// Decode validates the entire library atomically. Byte and expanded-geometry
// limits apply to the aggregate, preventing many individually-small models from
// bypassing the project budget. Output is returned only when all assets pass.
func (lib Library) Decode(limits Limits) (map[string]*Mesh, error) {
	l, e := limits.resolved()
	if e != nil {
		return nil, e
	}
	if len(lib) > l.Nodes {
		return nil, fmt.Errorf("model library exceeds resource count limit")
	}
	ids := make([]string, 0, len(lib))
	for id := range lib {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	recipeBytes := 0
	for _, id := range ids {
		if err := lib[id].Recipe.validate(); err != nil {
			return nil, fmt.Errorf("model %s: %w", id, err)
		}
		recipeBytes += lib[id].Recipe.byteSize()
		if recipeBytes > MaxLibraryRecipeBytes {
			return nil, fmt.Errorf("model library exceeds recipe byte limit")
		}
	}
	bytesLeft, verticesLeft, trianglesLeft := l.Bytes, l.Vertices, l.Triangles
	out := make(map[string]*Mesh, len(lib))
	for _, id := range ids {
		a := lib[id]
		if id != a.ID() {
			return nil, fmt.Errorf("model library key does not match content digest")
		}
		if bytesLeft <= 0 || verticesLeft <= 0 || trianglesLeft <= 0 {
			return nil, fmt.Errorf("model library exceeds resource budget")
		}
		m, e := a.Decode(Limits{Bytes: bytesLeft, Vertices: verticesLeft, Triangles: trianglesLeft, Nodes: l.Nodes, Depth: l.Depth})
		if e != nil {
			return nil, fmt.Errorf("model %s: %w", id, e)
		}
		// The asset has passed strict base64 decoding; compute its byte length
		// without a second allocation.
		n := len(a.Data) / 4 * 3
		if len(a.Data) > 0 && a.Data[len(a.Data)-1] == '=' {
			n--
		}
		if len(a.Data) > 1 && a.Data[len(a.Data)-2] == '=' {
			n--
		}
		bytesLeft -= n
		verticesLeft -= len(m.Positions)
		trianglesLeft -= len(m.Triangles)
		out[id] = m
	}
	return out, nil
}
