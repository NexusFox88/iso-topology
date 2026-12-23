package yamledit

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// AppendItems locates a sequence by mapping keys and @part-id selectors.
// Only new items are encoded. Existing comments, spelling and unrelated
// mappings remain verbatim. Reject ambiguous positions rather than guessing.
func AppendItems(src string, path []string, items any) (string, error) {
	var root yaml.Node
	if err := yaml.Unmarshal([]byte(src), &root); err != nil {
		return src, err
	}
	if len(root.Content) != 1 {
		return src, fmt.Errorf("expected one document")
	}
	var node yaml.Node
	if err := node.Encode(items); err != nil {
		return src, err
	}
	if node.Kind != yaml.SequenceNode || len(node.Content) == 0 {
		return src, fmt.Errorf("expected items")
	}
	cur := root.Content[0]
	var parent *yaml.Node
	for depth, key := range path {
		var found *yaml.Node
		switch cur.Kind {
		case yaml.MappingNode:
			for i := 0; i < len(cur.Content); i += 2 {
				if cur.Content[i].Value == key {
					found = cur.Content[i+1]
				}
			}
		case yaml.SequenceNode:
			for _, item := range cur.Content {
				if item.Kind != yaml.MappingNode {
					continue
				}
				for i := 0; i < len(item.Content); i += 2 {
					if item.Content[i].Value == "id" && "@"+item.Content[i+1].Value == key {
						found = item
					}
				}
			}
		}
		if found == nil && depth == len(path)-1 && cur.Kind == yaml.MappingNode && cur.Anchor == "" && len(cur.Content) > 0 && cur.Style&yaml.FlowStyle == 0 {
			// A scene with no wires often omits the connectors key entirely.
			// Insert a new field at the existing mapping indentation.
			lines := strings.Split(src, "\n")
			start := cur.Line - 1
			indent := cur.Column - 1
			if indentOf(lines[start]) != indent {
				return src, fmt.Errorf("unsupported mapping indentation")
			}
			node.Style = yaml.FlowStyle
			field := yaml.Node{Kind: yaml.MappingNode, Content: []*yaml.Node{{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, &node}}
			raw, err := yaml.Marshal(&field)
			if err != nil {
				return src, err
			}
			sep := "\n"
			if strings.Contains(src, "\r\n") {
				sep = "\r\n"
			}
			prefix := strings.Repeat(" ", indent)
			lines[start] = prefix + strings.ReplaceAll(strings.TrimSuffix(string(raw), "\n"), "\n", sep+prefix) + sep + lines[start]
			return strings.Join(lines, "\n"), nil
		}
		if found == nil {
			return src, fmt.Errorf("sequence path missing %q", key)
		}
		parent, cur = cur, found
	}
	if cur.Kind != yaml.SequenceNode || cur.Anchor != "" {
		return src, fmt.Errorf("expected an unaliased list at %v", path)
	}
	lines := strings.Split(src, "\n")
	start := cur.Line - 1
	if cur.Style&yaml.FlowStyle != 0 {
		r := []rune(lines[start])
		if cur.Column > len(r) || r[cur.Column-1] != '[' {
			return src, fmt.Errorf("unsupported sequence prefix")
		}
		// Start a block list for a standalone empty field. Subsequent
		// source edits need to address the first item independently.
		beforeKey := string(r[:cur.Column-1])
		tail := string(r[cur.Column-1:])
		if parent != nil && parent.Kind == yaml.MappingNode && parent.Style&yaml.FlowStyle == 0 && len(cur.Content) == 0 && strings.HasPrefix(tail, "[]") && strings.TrimSpace(beforeKey) == path[len(path)-1]+":" {
			comment := tail[2:]
			text, err := blockItems(&node, indentOf(beforeKey)+2, src)
			if err != nil {
				return src, err
			}
			lines[start] = strings.TrimRight(beforeKey, " ") + comment + "\n" + text
			if strings.HasSuffix(comment, "\r") {
				lines[start] += "\r"
			}
			return strings.Join(lines, "\n"), nil
		}
		node.Style = yaml.FlowStyle
		raw, err := yaml.Marshal(&node)
		if err != nil {
			return src, err
		}
		value := strings.TrimSpace(string(raw))
		if !strings.HasPrefix(value, "[") || !strings.HasSuffix(value, "]") {
			return src, fmt.Errorf("could not insert flow sequence")
		}
		text := value[1 : len(value)-1]
		// Locate the closing bracket by decoding a candidate sequence. A
		// bracket inside a quoted scalar, nested sequence or comment
		// cannot complete the containing YAML sequence.
		before := string(r[:cur.Column-1])
		rest := string(r[cur.Column-1:]) + strings.Join(append([]string{""}, lines[start+1:]...), "\n")
		last := cur.Line
		if len(cur.Content) > 0 {
			last = cur.Content[len(cur.Content)-1].Line
		}
		offset := 0
		for line := cur.Line; line < last; line++ {
			offset += strings.IndexByte(rest[offset:], '\n') + 1
		}
		for trials := 0; trials < 128; trials++ {
			end := strings.IndexByte(rest[offset:], ']')
			if end < 0 {
				break
			}
			end += offset
			offset = end + 1
			var seq yaml.Node
			if yaml.Unmarshal([]byte(rest[:offset]), &seq) != nil || len(seq.Content) != 1 || len(seq.Content[0].Content) != len(cur.Content) {
				continue
			}
			// Try both normal and trailing-comma forms.
			for _, sep := range []string{", ", ""} {
				if len(cur.Content) == 0 && sep != "" {
					continue
				}
				candidate := rest[:end] + sep + text + rest[end:]
				var check yaml.Node
				if yaml.Unmarshal([]byte(candidate[:offset+len(sep)+len(text)]), &check) != nil || len(check.Content) != 1 || len(check.Content[0].Content) != len(cur.Content)+len(node.Content) {
					continue
				}
				return strings.Join(append(lines[:start], before+candidate), "\n"), nil
			}
			break
		}
		return src, fmt.Errorf("expand inline sequence %v to block form before appending", path)
	}
	indent := cur.Column - 1
	if indentOf(lines[start]) != indent || !strings.HasPrefix(strings.TrimSpace(lines[start]), "-") {
		return src, fmt.Errorf("unsupported sequence indentation")
	}
	end := start + 1
	for ; end < len(lines); end++ {
		s := strings.TrimSpace(lines[end])
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		n := indentOf(lines[end])
		if n < indent || (n == indent && s != "-" && !strings.HasPrefix(s, "- ")) {
			break
		}
	}
	for end > start+1 && (strings.TrimSpace(lines[end-1]) == "" || strings.HasPrefix(strings.TrimSpace(lines[end-1]), "#")) {
		end--
	}
	text, err := blockItems(&node, indent, src)
	if err != nil {
		return src, err
	}
	sep := "\n"
	if strings.Contains(src, "\r\n") {
		sep = "\r\n"
	}
	before := strings.Join(lines[:end], "\n")
	if end < len(lines) {
		return before + "\n" + text + sep + strings.Join(lines[end:], "\n"), nil
	}
	return before + sep + text, nil
}

func blockItems(node *yaml.Node, indent int, src string) (string, error) {
	var buf strings.Builder
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(node); err != nil {
		return "", err
	}
	if err := enc.Close(); err != nil {
		return "", err
	}

	sep := "\n"
	if strings.Contains(src, "\r\n") {
		sep = "\r\n"
	}
	prefix := strings.Repeat(" ", indent)
	return prefix + strings.ReplaceAll(strings.TrimSuffix(buf.String(), "\n"), "\n", sep+prefix), nil
}
