package yamledit

import (
	"encoding/json"
	"fmt"
	yaml "gopkg.in/yaml.v3"
	"strconv"
	"strings"
)

// SetAppearance changes only the target appearance and (when new) one root
// resource. Callers validate the asset and resulting document. YAML edits keep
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
		out, ok = SetField(src, target.Line-1, []string{"appearance", "asset"}, assetID)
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
					return out, nil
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
		if _, ok := resources[assetID]; !ok {
			resources[assetID] = json.RawMessage(assetJSON)
		}
	}
	out, e := json.MarshalIndent(root, "", "  ")
	return string(out), e
}
