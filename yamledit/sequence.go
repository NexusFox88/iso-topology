package yamledit

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"

	"gopkg.in/yaml.v3"
)

// EditSequence rewrites just the requested YAML sequence, including its item
// comments. Anchor donors and aliases may belong to another field, so leave
// those untouched and require an explicit edit by the author.
func EditSequence(src []byte, path []string, edit func(*yaml.Node) error) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return src, err
	}
	if len(doc.Content) != 1 || len(path) == 0 {
		return src, fmt.Errorf("expected a sequence path")
	}
	seq := doc.Content[0]
	for _, key := range path {
		if seq.Kind != yaml.MappingNode || seq.Anchor != "" {
			return src, fmt.Errorf("expected unaliased mapping before %s", key)
		}
		var field *yaml.Node
		for i := 0; i < len(seq.Content); i += 2 {
			if seq.Content[i].Value == key {
				field = seq.Content[i+1]
				break
			}
		}
		if field == nil {
			return src, fmt.Errorf("missing sequence path %q", key)
		}
		seq = field
	}
	if seq.Kind != yaml.SequenceNode {
		return src, fmt.Errorf("%q must be a sequence", path)
	}
	last := seq.Line
	var verify func(*yaml.Node) error
	verify = func(n *yaml.Node) error {
		if n.Anchor != "" || n.Kind == yaml.AliasNode {
			return fmt.Errorf("cannot rewrite an anchored or aliased sequence")
		}
		last = max(last, n.Line)
		for _, child := range n.Content {
			if err := verify(child); err != nil {
				return err
			}
		}
		return nil
	}
	if err := verify(seq); err != nil {
		return src, err
	}
	lines := bytes.Split(src, []byte("\n"))
	start := 0
	for _, line := range lines[:seq.Line-1] {
		start += len(line) + 1
	}
	indent := seq.Column - 1
	line := lines[seq.Line-1]
	if indent > utf8.RuneCount(line) {
		return src, fmt.Errorf("invalid list indentation")
	}
	start += len(string([]rune(string(line))[:indent]))
	end := start
	sep := "\n"
	if bytes.Contains(src, []byte("\r\n")) {
		sep = "\r\n"
	}
	if seq.Style&yaml.FlowStyle != 0 {
		if start >= len(src) || src[start] != '[' {
			return src, fmt.Errorf("unsupported flow sequence prefix")
		}
		for n := seq.Line; n < last; n++ {
			end += bytes.IndexByte(src[end:], '\n') + 1
		}
		for attempts := 0; ; attempts++ {
			next := bytes.IndexByte(src[end:], ']')
			if next < 0 || attempts == 128 {
				return src, fmt.Errorf("cannot isolate inline sequence")
			}
			end += next + 1
			var test yaml.Node
			if yaml.Unmarshal(src[start:end], &test) == nil && len(test.Content) == 1 && len(test.Content[0].Content) == len(seq.Content) {
				break
			}
		}
	} else {
		if indentOf(string(line)) != indent || start >= len(src) || src[start] != '-' {
			return src, fmt.Errorf("unsupported block sequence prefix")
		}
		// Exclude the newline and any comments belonging to the next field.
		n := last
		for n < len(lines) {
			raw := string(lines[n])
			s := strings.TrimSpace(raw)
			if s != "" && !strings.HasPrefix(s, "#") && indentOf(raw) <= indent {
				break
			}
			n++
		}
		for n > last && (len(bytes.TrimSpace(lines[n-1])) == 0 || bytes.HasPrefix(bytes.TrimSpace(lines[n-1]), []byte("#"))) {
			n--
		}
		end = 0
		for _, l := range lines[:n] {
			end += len(l) + 1
		}
		end--
		if end > 0 && src[end-1] == '\r' {
			end--
		}
	}
	// Parse only the content being replaced. The original tree may attach
	// comments from outside this range to the first or last item.
	var isolated yaml.Node
	if err := yaml.Unmarshal(append(bytes.Repeat([]byte(" "), indent), src[start:end]...), &isolated); err != nil {
		return src, err
	}
	if len(isolated.Content) != 1 || isolated.Content[0].Kind != yaml.SequenceNode {
		return src, fmt.Errorf("could not isolate sequence")
	}
	seq = isolated.Content[0]
	if err := edit(seq); err != nil {
		return src, err
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(seq); err != nil {
		return src, err
	}
	if err := enc.Close(); err != nil {
		return src, err
	}
	text := strings.ReplaceAll(strings.TrimSuffix(buf.String(), "\n"), "\n", sep+strings.Repeat(" ", indent))
	out := append(bytes.Clone(src[:start]), text...)
	out = append(out, src[end:]...)
	var check yaml.Node
	if err := yaml.Unmarshal(out, &check); err != nil {
		return src, err
	}
	return out, nil
}

// SwapPartBlocks exchanges two non-overlapping sibling blocks verbatim.
// The caller checks the resolved parent and protects automatic layouts.
func SwapPartBlocks(src, first, second string) (string, error) {
	a, b, ok := findPartItemRange(src, first)
	c, d, ok2 := findPartItemRange(src, second)
	if a > c {
		a, b, c, d = c, d, a, b
	}
	lines := strings.Split(src, "\n")
	if !ok || !ok2 || b > c || indentOf(lines[a]) != indentOf(lines[c]) {
		return src, fmt.Errorf("expected separate sibling blocks")
	}
	// Leave spacing at the original boundaries, including the final newline.
	for b > a+1 && strings.TrimSpace(lines[b-1]) == "" {
		b--
	}
	for d > c+1 && strings.TrimSpace(lines[d-1]) == "" {
		d--
	}
	out := append([]string{}, lines[:a]...)
	out = append(out, lines[c:d]...)
	out = append(out, lines[b:c]...)
	out = append(out, lines[a:b]...)
	out = append(out, lines[d:]...)
	return strings.Join(out, "\n"), nil
}
