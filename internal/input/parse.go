package input

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/style"
	yaml "gopkg.in/yaml.v3"
)

// ParseYAML decodes a Document from YAML bytes.
func ParseYAML(data []byte) (*model.Document, error) {
	return parseYAML(data, true)
}

// ParseAuthoredYAML preserves symbolic bindings when duplicating authored parts.
// Use ParseYAML for validation and rendering.
func ParseAuthoredYAML(data []byte) (*model.Document, error) { return parseYAML(data, false) }
func parseYAML(data []byte, resolve bool) (*model.Document, error) {
	doc := &model.Document{}
	if err := yaml.Unmarshal([]byte(normalizeFlowColons(string(data))), doc); err != nil {
		return nil, fmt.Errorf("isotopo: yaml parse: %w", err)
	}
	return finishYAML(doc, data, resolve)
}

// ParseKnownYAML combines the strict field check and the rendering parse
// when both decoders would see identical bytes. A nil result tells a preview
// caller to use the regular parser and lint the original spelling separately.
func ParseKnownYAML(data []byte) *model.Document {
	if normalizeFlowColons(string(data)) != string(data) {
		return nil
	}
	doc := &model.Document{}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if dec.Decode(doc) != nil {
		return nil
	}
	resolved, err := finishYAML(doc, data, true)
	if err != nil {
		return nil
	}
	return resolved
}

func finishYAML(doc *model.Document, data []byte, resolve bool) (*model.Document, error) {
	normalizeDoc(doc)
	rememberEmptyIcons(doc, data)
	if !resolve {
		return doc, nil
	}
	if strings.Contains(string(data), "cloud://") {
		if err := ResolveServices(doc); err != nil {
			return nil, err
		}
	}
	if err := ResolveAssets(doc); err != nil {
		return nil, fmt.Errorf("isotopo: models: %w", err)
	}
	return doc, nil
}

// normalizeFlowColons makes the renderer read a TIGHT flow mapping the way a
// user means it: `{wx:30,wy:30}` is, per the YAML spec, the single null-valued
// key "wx:30,wy:30" — so yaml.v3 silently dropped tight offsets to zero while
// the editor's text surgery read 30, the two diverging. Inside flow mappings
// (and never inside quotes) it inserts the missing space after a key colon, so
// both readers agree. Guards: skip `://` (URLs like iso://…), and `:` already
// followed by space or a flow delimiter.
func normalizeFlowColons(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 16)
	depth := 0
	var inSQ, inDQ, esc bool
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		b.WriteRune(c)
		if esc { // previous char was a backslash inside a double-quoted string
			esc = false
			continue
		}
		switch {
		case inSQ:
			if c == '\'' {
				inSQ = false
			}
		case inDQ:
			if c == '\\' {
				esc = true // skip the escaped char so \" doesn't close the string
			} else if c == '"' {
				inDQ = false
			}
		case c == '\'':
			inSQ = true
		case c == '"':
			inDQ = true
		case c == '{':
			depth++
		case c == '}':
			if depth > 0 {
				depth--
			}
		case c == ':' && depth > 0 && i+1 < len(rs):
			if nx := rs[i+1]; nx != ' ' && nx != '\t' && nx != '\n' && nx != '/' && nx != ',' && nx != '}' && nx != ':' {
				b.WriteRune(' ')
			}
		}
	}
	return b.String()
}

// ParseJSON decodes a Document from JSON bytes.
func ParseJSON(data []byte) (*model.Document, error) {
	doc := &model.Document{}
	if err := json.Unmarshal(data, doc); err != nil {
		return nil, fmt.Errorf("isotopo: json parse: %w", err)
	}
	normalizeDoc(doc)
	rememberEmptyIcons(doc, data)
	if strings.Contains(string(data), "cloud://") {
		if err := ResolveServices(doc); err != nil {
			return nil, err
		}
	}
	if err := ResolveAssets(doc); err != nil {
		return nil, fmt.Errorf("isotopo: models: %w", err)
	}
	return doc, nil
}

// normalizeDoc strips the nil pointers the YAML/JSON decoders leave behind for
// empty values — `scene:` with no body yields a nil *Node, a blank `-` list
// item a nil *CompositePart/*Connector/*Annotation. None are representable in a
// rendered scene, and every walk over the tree (Validate, render, edit ops)
// would nil-deref on them. Stripping once here collapses a whole class of panics
// into a clean "empty" instead of guarding dozens of call sites.
func normalizeDoc(doc *model.Document) {
	if doc == nil {
		return
	}
	for id, n := range doc.Nodes {
		if n == nil {
			delete(doc.Nodes, id)
			continue
		}
		n.Parts = cleanParts(n.Parts)
		n.Connectors = cleanConnectors(n.Connectors)
		n.Annotations = cleanAnnotations(n.Annotations)
	}
	doc.Annotations = cleanAnnotations(doc.Annotations)
	// Named-theme resolution + the theme's sizing rhythm happen at parse time
	// so every consumer (render, validate, evaluate, edit ops) sees the same
	// resolved document; unknown `use:` names are left for Validate to report.
	style.ResolveThemeUse(doc)
	style.ApplyRoleDefaults(doc)
}

func cleanParts(parts []*model.CompositePart) []*model.CompositePart {
	if parts == nil {
		return nil
	}
	out := parts[:0]
	for _, p := range parts {
		if p == nil {
			continue
		}
		p.Parts = cleanParts(p.Parts)
		out = append(out, p)
	}
	return out
}

func cleanConnectors(cs []*model.Connector) []*model.Connector {
	if cs == nil {
		return nil
	}
	out := cs[:0]
	for _, c := range cs {
		if c != nil {
			out = append(out, c)
		}
	}
	return out
}

func cleanAnnotations(as []*model.Annotation) []*model.Annotation {
	if as == nil {
		return nil
	}
	out := as[:0]
	for _, a := range as {
		if a != nil {
			out = append(out, a)
		}
	}
	return out
}

// Parse picks YAML or JSON by sniffing the leading non-whitespace byte:
// '{' or '[' → JSON, anything else → YAML.
func Parse(data []byte) (*model.Document, error) {
	trimmed := strings.TrimLeft(string(data), " \t\r\n")
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		return ParseJSON(data)
	}
	return ParseYAML(data)
}

// Only the opt-in reading presentation distinguishes an explicit empty
// icon from an omitted icon. Preserve that distinction without changing
// the exported field type or normal decoding and error behavior.
func rememberEmptyIcons(d *model.Document, data []byte) {
	if !bytes.Contains(data, []byte("icon")) || !(bytes.Contains(data, []byte(`""`)) || bytes.Contains(data, []byte("''"))) {
		return
	}
	type part struct {
		ID    string  `yaml:"id"`
		Icon  *string `yaml:"icon"`
		Parts []part  `yaml:"parts"`
	}
	var src struct {
		Nodes map[string]part `yaml:"nodes"`
	}
	if yaml.Unmarshal([]byte(normalizeFlowColons(string(data))), &src) != nil {
		return
	}
	var visit func([]part, []*model.CompositePart)
	visit = func(src []part, parts []*model.CompositePart) {
		byID := make(map[string]part, len(src))
		for _, s := range src {
			byID[s.ID] = s
		}
		for _, p := range parts {
			if p == nil {
				continue
			}
			s, ok := byID[p.ID]
			if !ok {
				continue
			}
			if s.Icon != nil && *s.Icon == "" {
				*model.NoReadingMark(p) = true
			}
			if len(s.Parts) > 0 {
				visit(s.Parts, p.Parts)
			}
		}
	}
	for id, n := range d.Nodes {
		if n != nil {
			visit(src.Nodes[id].Parts, n.Parts)
		}
	}
}
