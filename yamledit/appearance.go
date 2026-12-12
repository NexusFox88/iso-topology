package yamledit

import (
	"encoding/json"
	"fmt"
	yaml "gopkg.in/yaml.v3"
	"strconv"
	"strings"
)

// SetAppearance changes the target appearance and its root resource metadata.
// Existing geometry is reused; supplied names/recipes refresh authoring data. Callers validate the asset and resulting document. YAML edits keep
// unrelated comments/fields verbatim; JSON keeps every unrelated value.
func SetAppearance(src, id, assetID, assetJSON string) (string, error) {
	if json.Valid([]byte(src)) {
		return setJSONAppearance(src, id, assetID, assetJSON)
	}
	src = ExpandInlineParts(src)
	var tree yaml.Node
	if e := yaml.Unmarshal([]byte(src), &tree); e != nil {
		return src, e
	}
	if len(tree.Content) != 1 || tree.Content[0].Kind != yaml.MappingNode {
		return src, fmt.Errorf("appearance requires a mapping document")
	}
	root := tree.Content[0]
	if root.Style&yaml.FlowStyle != 0 {
		return src, fmt.Errorf("appearance editing requires block-style YAML or JSON")
	}
	target, count := appearanceTarget(root, id)
	if count != 1 || target == nil {
		return src, fmt.Errorf("appearance target %q must identify exactly one node", id)
	}
	if target.Kind != yaml.MappingNode || target.Anchor != "" {
		return src, fmt.Errorf("appearance target is an anchored node; edit its reference explicitly")
	}
	for i := 0; i < len(target.Content); i += 2 {
		key, value := target.Content[i], target.Content[i+1]
		if key.Value == "<<" {
			return src, fmt.Errorf("appearance editing requires an explicit node without YAML merges")
		}
		if key.Value == "appearance" && (value.Anchor != "" || value.Kind == yaml.AliasNode) {
			return src, fmt.Errorf("appearance is shared by a YAML anchor; use an explicit appearance before editing")
		}
	}
	var out string
	var ok bool
	if assetID != "" {
		out, ok = SetFieldRaw(src, target.Line-1, []string{"appearance"}, `{"asset":`+strconv.Quote(assetID)+`}`)
	} else if target.Style&yaml.FlowStyle != 0 {
		out, ok = SetFieldRaw(src, target.Line-1, []string{"appearance"}, "")
	} else {
		out, ok = src, true
		for i := 0; i < len(target.Content); i += 2 {
			if target.Content[i].Value == "appearance" {
				key, value := target.Content[i], target.Content[i+1]
				if value.Anchor != "" {
					return src, fmt.Errorf("appearance is anchored; remove references before replacing it")
				}
				last := key.Line
				var end func(*yaml.Node)
				end = func(n *yaml.Node) {
					if n.Line > last {
						last = n.Line
					}
					for _, c := range n.Content {
						end(c)
					}
				}
				end(value)
				out = DeleteLineRange(src, key.Line-1, last)
				break
			}
		}
	}
	if !ok {
		return src, fmt.Errorf("appearance could not be applied to target")
	}
	if assetID == "" {
		return out, nil
	}
	// Reparse after the node edit: it may have shifted the resource block.
	if e := yaml.Unmarshal([]byte(out), &tree); e != nil {
		return src, e
	}
	root = tree.Content[0]
	for i := 0; i < len(root.Content); i += 2 {
		if root.Content[i].Value == "assets" {
			resources := root.Content[i+1]
			if resources.Kind != yaml.MappingNode || resources.Anchor != "" {
				return src, fmt.Errorf("assets must be an unaliased mapping")
			}
			for j := 0; j < len(resources.Content); j += 2 {
				if resources.Content[j].Value == assetID {
					refreshed, err := refreshAppearanceMetadata(out, assetID, assetJSON)
					if err != nil {
						return src, err
					}
					return refreshed, nil
				}
			}
			// Quote content-addressed keys: a colon inside a flow key must not be
			// interpreted as the key/value separator by tight-flow normalization.
			result, ok := SetFieldRaw(out, root.Content[i].Line-1, []string{strconv.Quote(assetID)}, assetJSON)
			if !ok {
				return src, fmt.Errorf("appearance resource could not be inserted")
			}
			return result, nil
		}
	}
	lines := strings.Split(out, "\n")
	at := root.Content[0].Line - 1
	block := "assets:\n  " + strconv.Quote(assetID) + ": " + assetJSON
	lines = append(lines[:at], append([]string{block}, lines[at:]...)...)
	return strings.Join(lines, "\n"), nil
}

func appearanceTarget(root *yaml.Node, id string) (*yaml.Node, int) {
	var found *yaml.Node
	count := 0
	var field func(*yaml.Node, string) *yaml.Node
	field = func(n *yaml.Node, key string) *yaml.Node {
		if n.Kind != yaml.MappingNode {
			return nil
		}
		for i := 0; i < len(n.Content); i += 2 {
			if n.Content[i].Value == key {
				return n.Content[i+1]
			}
		}
		return nil
	}
	var walk func(*yaml.Node)
	walk = func(n *yaml.Node) {
		if n.Kind != yaml.MappingNode {
			return
		}
		if v := field(n, "id"); v != nil && v.Value == id {
			found = n
			count++
		}
		if parts := field(n, "parts"); parts != nil && parts.Kind == yaml.SequenceNode {
			for _, p := range parts.Content {
				walk(p)
			}
		}
	}
	if nodes := field(root, "nodes"); nodes != nil && nodes.Kind == yaml.MappingNode {
		for i := 0; i < len(nodes.Content); i += 2 {
			n := nodes.Content[i+1]
			if nodes.Content[i].Value == id {
				found = n
				count++
			}
			if parts := field(n, "parts"); parts != nil && parts.Kind == yaml.SequenceNode {
				for _, p := range parts.Content {
					walk(p)
				}
			}
		}
	}
	return found, count
}

func setJSONAppearance(src, id, assetID, assetJSON string) (string, error) {
	var root map[string]interface{}
	dec := json.NewDecoder(strings.NewReader(src))
	dec.UseNumber()
	if e := dec.Decode(&root); e != nil {
		return src, e
	}
	// Resolve through diagram nodes/parts only, never through unrelated metadata.
	var found map[string]interface{}
	count := 0
	var walk func(map[string]interface{})
	walk = func(n map[string]interface{}) {
		if v, _ := n["id"].(string); v == id {
			found = n
			count++
		}
		if parts, ok := n["parts"].([]interface{}); ok {
			for _, p := range parts {
				if m, ok := p.(map[string]interface{}); ok {
					walk(m)
				}
			}
		}
	}
	if nodes, ok := root["nodes"].(map[string]interface{}); ok {
		for key, v := range nodes {
			if n, ok := v.(map[string]interface{}); ok {
				if key == id {
					found = n
					count++
				}
				if parts, ok := n["parts"].([]interface{}); ok {
					for _, p := range parts {
						if m, ok := p.(map[string]interface{}); ok {
							walk(m)
						}
					}
				}
			}
		}
	}
	if count != 1 {
		return src, fmt.Errorf("appearance target %q must identify exactly one node", id)
	}
	if assetID == "" {
		delete(found, "appearance")
	} else {
		found["appearance"] = map[string]interface{}{"asset": assetID}
		resources, ok := root["assets"].(map[string]interface{})
		if !ok {
			if root["assets"] != nil {
				return src, fmt.Errorf("assets must be a mapping")
			}
			resources = map[string]interface{}{}
			root["assets"] = resources
		}
		if existing, ok := resources[assetID].(map[string]interface{}); ok {
			updates, err := appearanceMetadata(assetJSON)
			if err != nil {
				return src, err
			}
			for key, value := range updates {
				existing[key] = value
			}
		} else {
			resources[assetID] = json.RawMessage(assetJSON)
		}
	}
	out, e := json.MarshalIndent(root, "", "  ")
	return string(out), e
}

// Missing metadata in an imported/older asset must not erase an editable recipe.
func appearanceMetadata(raw string) (map[string]json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &fields); err != nil {
		return nil, err
	}
	updates := map[string]json.RawMessage{}
	for _, key := range []string{"name", "recipe"} {
		v := fields[key]
		if len(v) != 0 && string(v) != "null" && string(v) != `""` {
			updates[key] = v
		}
	}
	return updates, nil
}

func refreshAppearanceMetadata(src, id, raw string) (string, error) {
	updates, err := appearanceMetadata(raw)
	if err != nil {
		return src, err
	}
	out := src
	for _, field := range []string{"name", "recipe"} {
		value, exists := updates[field]
		if !exists {
			continue
		}
		// Reparse between edits because the preceding field may change line counts.
		var tree yaml.Node
		if err := yaml.Unmarshal([]byte(out), &tree); err != nil {
			return src, err
		}
		root := tree.Content[0]
		var resourcesKey, assetKey, asset *yaml.Node
		for i := 0; i < len(root.Content); i += 2 {
			if root.Content[i].Value != "assets" {
				continue
			}
			resourcesKey = root.Content[i]
			resources := root.Content[i+1]
			for j := 0; j < len(resources.Content); j += 2 {
				if resources.Content[j].Value == id {
					assetKey, asset = resources.Content[j], resources.Content[j+1]
					break
				}
			}
		}
		if asset == nil || asset.Kind != yaml.MappingNode || asset.Anchor != "" {
			return src, fmt.Errorf("appearance resource metadata requires an unaliased mapping")
		}
		var safe func(*yaml.Node) bool
		safe = func(n *yaml.Node) bool {
			if n.Anchor != "" || n.Kind == yaml.AliasNode {
				return false
			}
			for _, c := range n.Content {
				if !safe(c) {
					return false
				}
			}
			return true
		}
		if !safe(asset) {
			return src, fmt.Errorf("appearance resource metadata contains YAML anchors")
		}
		start, path := assetKey.Line-1, []string{field}
		if resourcesKey.Line == assetKey.Line {
			start, path = resourcesKey.Line-1, []string{strconv.Quote(id), field}
		}
		replaced := false
		if asset.Style&yaml.FlowStyle == 0 {
			for i := 0; i < len(asset.Content); i += 2 {
				key := asset.Content[i]
				if key.Value != field {
					continue
				}
				lines := strings.Split(out, "\n")
				first, last := key.Line-1, key.Line
				indent := indentOf(lines[first])
				// Replace the entire edited field, including multiline recipe/code values.
				// Comments at the next field's indentation stay outside the changed span.
				for last < len(lines) {
					if strings.TrimSpace(lines[last]) != "" && indentOf(lines[last]) <= indent {
						break
					}
					last++
				}
				for last > first+1 && strings.TrimSpace(lines[last-1]) == "" {
					last--
				}
				replacement := strings.Repeat(" ", indent) + field + ": " + string(value)
				comment := asset.Content[i+1].LineComment
				if comment == "" {
					comment = key.LineComment
				}
				if comment != "" {
					replacement += " " + comment
				}
				lines = append(lines[:first], append([]string{replacement}, lines[last:]...)...)
				out = strings.Join(lines, "\n")
				replaced = true
				break
			}
		}
		if !replaced {
			var ok bool
			out, ok = SetFieldRaw(out, start, path, string(value))
			if !ok {
				return src, fmt.Errorf("appearance resource metadata could not be updated")
			}
		}
	}
	return out, nil
}

// SetAssembly replaces only a node's opt-in appearance. Source comments outside
// that field remain byte-identical, and the old asset library remains for undo.
func SetAssembly(src, id, declaration string) (string, error) {
	out, err := SetAppearance(src, id, "", "")
	if err != nil {
		return src, err
	}
	var raw json.RawMessage = []byte(declaration)
	if !json.Valid(raw) {
		return src, fmt.Errorf("invalid assembly JSON")
	}
	if json.Valid([]byte(out)) {
		var root map[string]interface{}
		dec := json.NewDecoder(strings.NewReader(out))
		dec.UseNumber()
		if err := dec.Decode(&root); err != nil {
			return src, err
		}
		node := FindNodeMap(root, id)
		if node == nil {
			return src, fmt.Errorf("assembly target not found")
		}
		node["appearance"] = map[string]interface{}{"assembly": raw}
		encoded, err := json.MarshalIndent(root, "", "  ")
		return string(encoded), err
	}
	var tree yaml.Node
	if err := yaml.Unmarshal([]byte(out), &tree); err != nil {
		return src, err
	}
	node, count := appearanceTarget(tree.Content[0], id)
	if count != 1 || node == nil {
		return src, fmt.Errorf("assembly target not found")
	}
	result, ok := SetFieldRaw(out, node.Line-1, []string{"appearance"}, `{"assembly":`+declaration+`}`)
	if !ok {
		return src, fmt.Errorf("assembly could not be applied")
	}
	return result, nil
}
