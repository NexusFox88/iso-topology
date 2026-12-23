package editing

import (
	"bytes"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/input"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/yamledit"
	"gopkg.in/yaml.v3"
)

func applyScope(format string, src []byte, op EditOp) ([]byte, error) {
	if format != "yaml" {
		return src, fmt.Errorf("scope editing requires YAML")
	}
	doc, err := input.ParseAuthoredYAML(src)
	if err != nil {
		return src, err
	}
	var scopes []model.Scope
	if doc.Canvas != nil {
		scopes = doc.Canvas.Scopes
	}
	pos := slices.IndexFunc(scopes, func(s model.Scope) bool { return s.ID == op.ID })
	action := op.Fields["action"]
	if action == "create" {
		if !isCleanID(op.ID) || pos != -1 {
			return src, fmt.Errorf("choose a new scope ID")
		}
		scopes = append(scopes, model.Scope{ID: op.ID, Label: strings.TrimSpace(op.Fields["label"]), Members: dedupIDs(op.IDs), Color: op.Fields["color"]})
	} else {
		if pos < 0 {
			return src, fmt.Errorf("unknown scope %q", op.ID)
		}
		switch action {
		case "remove":
			scopes = slices.Delete(scopes, pos, pos+1)
		case "show", "hide":
			scopes[pos].Hidden = action == "hide"
		case "raise", "lower":
			dest := pos + 1
			if action == "lower" {
				dest = pos - 1
			}
			if dest < 0 || dest >= len(scopes) {
				return src, fmt.Errorf("scope is already at the edge of the stack")
			}
			scopes[pos], scopes[dest] = scopes[dest], scopes[pos]
		case "update":
			if label, ok := op.Fields["label"]; ok {
				scopes[pos].Label = strings.TrimSpace(label)
			}
			if color, ok := op.Fields["color"]; ok {
				scopes[pos].Color = color
			}
			if len(op.IDs) > 0 {
				scopes[pos].Members = dedupIDs(op.IDs)
			}
		default:
			return src, fmt.Errorf("unknown scope action %q", action)
		}
	}
	return writeScopes(src, scopes)
}

// Preserve unrelated canvas fields, including embedded assets. Reuse mapping
// nodes by ID so reordering layers carries their comments with them.
func writeScopes(src []byte, scopes []model.Scope) ([]byte, error) {
	var original map[string]any
	if err := yaml.Unmarshal(src, &original); err != nil {
		return src, err
	}
	canvas, _ := original["canvas"].(map[string]any)
	base := src
	if _, ok := canvas["scopes"]; !ok {
		sep := "\n"
		if bytes.Contains(src, []byte("\r\n")) {
			sep = "\r\n"
		}
		text := strings.ReplaceAll(string(src), sep, "\n")
		if canvas == nil {
			marker := ""
			if strings.HasPrefix(text, "---\n") {
				marker = "---\n"
			}
			text = marker + "canvas: {}\n" + strings.TrimPrefix(text, marker)
		}
		line := yamledit.FindCanvasLine(text)
		next, ok := yamledit.SetFieldRaw(text, line, []string{"scopes"}, "[]")
		if !ok {
			return src, fmt.Errorf("could not initialize canvas.scopes")
		}
		base = []byte(strings.ReplaceAll(next, "\n", sep))
	}
	out, err := replaceScopes(base, scopes)
	if err != nil {
		return src, err
	}
	// ParseYAML reads a single document. Check the rest of the submitted
	// source too, so a misplaced document marker cannot discard the scene.
	var result map[string]any
	if err := yaml.Unmarshal(out, &result); err != nil {
		return src, err
	}
	for _, document := range []map[string]any{original, result} {
		if c, ok := document["canvas"].(map[string]any); ok {
			delete(c, "scopes")
			if len(c) == 0 {
				delete(document, "canvas")
			}
		}
	}
	if !reflect.DeepEqual(original, result) {
		return src, fmt.Errorf("scope edit would change unrelated fields")
	}
	final, err := input.ParseYAML(out)
	if err != nil {
		return src, err
	}
	if final.Canvas == nil || !slices.EqualFunc(final.Canvas.Scopes, scopes, func(a, b model.Scope) bool {
		return a.ID == b.ID && a.Hidden == b.Hidden && a.Color == b.Color && a.Label == b.Label && slices.Equal(a.Members, b.Members)
	}) {
		return src, fmt.Errorf("scope edit did not round trip")
	}
	for _, issue := range diagnostics.Validate(final) {
		if issue.Severity == model.SeverityError && strings.HasPrefix(issue.Path, "canvas.scopes") {
			return src, fmt.Errorf("%s: %s", issue.Path, issue.Message)
		}
	}
	return out, nil
}

func replaceScopes(src []byte, scopes []model.Scope) ([]byte, error) {
	return yamledit.EditSequence(src, []string{"canvas", "scopes"}, func(seq *yaml.Node) error {
		byID := map[string]*yaml.Node{}
		for _, item := range seq.Content {
			var s model.Scope
			if err := item.Decode(&s); err != nil {
				return err
			}
			byID[s.ID] = item
		}
		seq.Content = nil
		for _, s := range scopes {
			item := byID[s.ID]
			if item == nil {
				item = &yaml.Node{Kind: yaml.MappingNode, Style: yaml.FlowStyle}
			}
			// Existing fields keep their spelling and comments when unchanged.
			for _, f := range []struct {
				key   string
				value any
				omit  bool
			}{{"id", s.ID, false}, {"label", s.Label, false}, {"members", s.Members, false}, {"color", s.Color, s.Color == ""}, {"hidden", s.Hidden, !s.Hidden}} {
				var node yaml.Node
				if e := node.Encode(f.value); e != nil {
					return e
				}
				if node.Kind == yaml.SequenceNode {
					node.Style = yaml.FlowStyle
				}
				found := false
				for i := 0; i < len(item.Content); i += 2 {
					if item.Content[i].Value != f.key {
						continue
					}
					found = true
					old := item.Content[i+1]
					if f.omit && f.key == "color" {
						item.Content = slices.Delete(item.Content, i, i+2)
						break
					}
					var a, b any
					_ = old.Decode(&a)
					_ = node.Decode(&b)
					if !reflect.DeepEqual(a, b) || old.Tag != node.Tag {
						node.HeadComment, node.LineComment, node.FootComment = old.HeadComment, old.LineComment, old.FootComment
						item.Content[i+1] = &node
					}
					break
				}
				if !found && !f.omit {
					item.Content = append(item.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: f.key}, &node)
				}
			}
			seq.Content = append(seq.Content, item)
		}
		return nil
	})
}

func updateScopeReferences(src []byte, oldID, newID string) ([]byte, error) {
	if !bytes.Contains(src, []byte("scopes")) {
		return src, nil
	}
	doc, err := input.ParseAuthoredYAML(src)
	if err != nil || doc.Canvas == nil {
		return src, err
	}
	var result []model.Scope
	changed := false
	for _, s := range doc.Canvas.Scopes {
		if s.ID == newID {
			return src, fmt.Errorf("ID %q belongs to an existing scope", newID)
		}
		for i := len(s.Members) - 1; i >= 0; i-- {
			if s.Members[i] != oldID {
				continue
			}
			changed = true
			if newID == "" {
				s.Members = slices.Delete(s.Members, i, i+1)
			} else {
				s.Members[i] = newID
			}
		}
		if len(s.Members) > 0 {
			result = append(result, s)
		}
	}
	if !changed {
		return src, nil
	}
	return writeScopes(src, result)
}
