package editing

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/input"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/routing"
	scenepkg "github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/yamledit"
	yaml "gopkg.in/yaml.v3"
)

// foldIconColor returns op.Fields with the synthetic "@iconColor" key resolved
// into a concrete `icon` write: the tint lives in the icon-ref suffix
// (iso://glyph|si/<name>/RRGGBB), not a YAML key. The base ref is the icon set
// in this same op if present, else the node's current icon. Non-node targets and
// non-glyph icons can't be tinted → the key is just dropped. The caller's map is
// never mutated.
func foldIconColor(src []byte, op EditOp) map[string]string {
	hex, ok := op.Fields["@iconColor"]
	if !ok {
		return op.Fields
	}
	out := make(map[string]string, len(op.Fields))
	for k, v := range op.Fields {
		if k != "@iconColor" {
			out[k] = v
		}
	}
	if op.Target == "node" {
		base := op.Fields["icon"]
		if base == "" {
			var root map[string]interface{}
			if yaml.Unmarshal(src, &root) == nil {
				if nm := yamledit.FindNodeMap(root, op.ID); nm != nil {
					base, _ = nm["icon"].(string)
				}
			}
		}
		if spliced := spliceIconColor(base, hex); spliced != "" {
			out["icon"] = spliced
		}
	}
	return out
}

func checkEditEndpoint(doc *model.Document, ref, anchor string) error {
	id := model.ConnectorTarget(ref)
	p := scenepkg.FindPart(doc, model.EdgeEndpointBase(ref))
	if p == nil {
		return fmt.Errorf("add-edge: endpoint %q not found", ref)
	}
	if id != p.ID {
		suffix := strings.TrimPrefix(id, p.ID+"~")
		n, err := strconv.Atoi(suffix)
		if err != nil || n < 1 || p.Stack == nil || n >= p.Stack.Count || strconv.Itoa(n) != suffix {
			return fmt.Errorf("add-edge: instance %q not found", id)
		}
	}
	if _, suffix, explicit := model.SplitConnectorRef(ref); explicit {
		if anchor != "" {
			return fmt.Errorf("add-edge: endpoint %q already specifies an anchor", ref)
		}
		anchor = suffix
	}
	if _, fixed := routing.FixedPortSide(anchor); anchor != "" && !model.Contains(model.AnchorNames, anchor) && !fixed {
		return fmt.Errorf("add-edge: unknown anchor %q", anchor)
	}
	if _, fixed := routing.FixedPortSide(anchor); fixed && !routing.HasPortBody(p.Shape) {
		return fmt.Errorf("add-edge: %q has no body for a fixed contour port; use a legacy anchor", ref)
	}
	return nil
}

// isCleanID reports whether s is a usable part id: a non-empty run of letters,
// digits, '_' or '-'. Excludes '.' (the partID.anchor separator), '~' (stack
// instance), whitespace, and flow punctuation that would dangle refs or corrupt
// the YAML.
func isCleanID(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

func applySetField(src []byte, op EditOp) ([]byte, error) {
	return setFieldOnDocument(src, op, nil)
}

// PreviewFieldEdit reuses the accepted project for the target lookup and
// returns a parsed document with no unknown keys. The caller must have matched
// the exact YAML project. Use the regular edit path for any other case,
// including failures, so it can report the original diagnostic.
func PreviewFieldEdit(src string, op EditOp, before DesignResult, maxBytes int) ([]byte, *model.Document) {
	if op.Kind != "set-field" || before.document == nil || len(op.Fields) == 0 {
		return nil, nil
	}
	// Only captions and connector endpoints leave the layout state intact.
	switch op.Target {
	case "node":
		if len(op.Fields) != 1 || op.Fields["label"] == "" {
			return nil, nil
		}
	case "edge":
		for key, value := range op.Fields {
			if value == "" || (key != "from" && key != "to" && key != "label") {
				return nil, nil
			}
		}
	default:
		return nil, nil
	}
	if yamledit.ExpandInlineParts(src) != src {
		return nil, nil
	}
	next, err := setFieldOnDocument([]byte(src), op, before.document)
	if err != nil || len(next) > maxBytes {
		return nil, nil
	}
	next = PreservePlainLabel(src, next, op)
	parsed := input.ParseKnownYAML(next)
	if parsed == nil {
		return nil, nil
	}
	if op.Target == "node" {
		if part := scenepkg.FindPart(parsed, op.ID); part == nil || part.Label != op.Fields["label"] {
			return nil, nil
		}
	} else {
		root := parsed.Scene()
		if root == nil || op.CI < 0 || op.CI >= len(root.Connectors) || root.Connectors[op.CI] == nil {
			return nil, nil
		}
		c := root.Connectors[op.CI]
		for key, got := range map[string]string{"from": c.From, "to": c.To, "label": c.Label} {
			if want, changed := op.Fields[key]; changed && got != want {
				return nil, nil
			}
		}
	}
	return next, parsed
}

func setFieldOnDocument(src []byte, op EditOp, known *model.Document) ([]byte, error) {
	out := string(src)
	// Work on a private copy — foldIconColor may return op.Fields itself, and we
	// mutate (delete "id") below.
	fields := map[string]string{}
	for k, v := range foldIconColor(src, op) {
		fields[k] = v
	}

	// Only validate changed contour ports. Legacy free-form endpoints keep
	// their historical edit behavior when updating unrelated attributes.
	if op.Target == "edge" {
		for _, key := range []string{"from", "to"} {
			ref := fields[key]
			if _, anchor, explicit := model.SplitConnectorRef(ref); explicit && strings.HasPrefix(anchor, "port-") {
				if known == nil {
					var err error
					known, err = input.Parse(src)
					if err != nil {
						return src, err
					}
				}
				if err := checkEditEndpoint(known, ref, ""); err != nil {
					return src, fmt.Errorf("set-field %s: %w", key, err)
				}
			}
		}
	}
	// Guard: the node target must exist (an id-only rename otherwise no-ops
	// silently, unlike every other op which reports "not found").
	if op.Target == "node" {
		if known == nil {
			if doc, err := input.Parse(src); err == nil {
				known = doc
			}
		}
		if known != nil && scenepkg.FindPart(known, op.ID) == nil {
			return src, fmt.Errorf("set-field: target %q not found", op.ID)
		}
	}
	// Guard: an id must be a clean identifier. Empty, whitespace, a dot (the
	// partID.anchor separator), or flow punctuation would dangle references or
	// produce an unrenderable/unparseable doc. Reserved words like "null" are
	// allowed (RenamePart quotes them).
	if newID, ok := fields["id"]; ok && op.Target == "node" && newID != op.ID {
		if !isCleanID(newID) {
			return src, fmt.Errorf("set-field: invalid id %q — use letters, digits, '_' or '-' (no dots, spaces, or punctuation)", newID)
		}
		// And it must not collide with an existing part (silent duplicate).
		if doc, err := input.Parse(src); err == nil && scenepkg.FindPart(doc, newID) != nil {
			return src, fmt.Errorf("set-field: id %q is already in use", newID)
		}
	}
	// Guard: demoting a populated container (group/boundary) to a non-container
	// shape would silently orphan its children (the renderer drops them). Refuse.
	if newShape, ok := fields["shape"]; ok && op.Target == "node" {
		if doc, err := input.Parse(src); err == nil {
			if p := scenepkg.FindPart(doc, op.ID); p != nil && len(p.Parts) > 0 && !model.IsContainerShape(newShape) {
				return src, fmt.Errorf("set-field: cannot change %q to non-container shape %q while it holds %d nested part(s); reparent or delete them first", op.ID, newShape, len(p.Parts))
			}
		}
	}

	// Editing the canvas when no `canvas:` block exists yet: create an empty
	// one at the top so the writes below have somewhere to land.
	if op.Target == "canvas" && yamledit.FindCanvasLine(out) < 0 {
		out = "canvas: {}\n" + out
	}

	// An id rename is handled LAST and specially — via RenamePart, which also
	// rewrites every connector/place/annotation reference (a plain SetField
	// would change only the key and strand the references). Pull it out so the
	// other field writes still resolve the target by the original op.ID.
	newID, renameID := "", false
	if v, ok := fields["id"]; ok && op.Target == "node" && v != "" && v != op.ID {
		newID, renameID = v, true
		delete(fields, "id")
	}

	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys) // deterministic regardless of map order
	for _, key := range keys {
		line, ok := targetLine(out, op)
		if !ok {
			return src, fmt.Errorf("set-field: target must be node|edge|canvas")
		}
		if line < 0 {
			return src, fmt.Errorf("set-field: target %q not found in source", op.ID)
		}
		// Re-find the target each write: a write can shift line numbers.
		// Boolean-typed fields are written BARE (faceSplit: true, not "true"),
		// since a quoted reserved word would fail to parse back into *bool.
		if boolFieldPaths[key] {
			out, _ = yamledit.SetFieldRaw(out, line, strings.Split(key, "."), fields[key])
		} else {
			out, _ = yamledit.SetField(out, line, strings.Split(key, "."), fields[key])
		}
	}
	if renameID {
		out = yamledit.RenamePart(out, op.ID, newID)
		return updateScopeReferences([]byte(out), op.ID, newID)
	}
	return []byte(out), nil // ApplyOpText applies the universal unparseable-guard
}

// targetLine resolves an op's edit target to the source line its block starts
// on (node id / connector index / canvas block).
func targetLine(src string, op EditOp) (int, bool) {
	switch op.Target {
	case "node":
		return yamledit.FindPartIDLine(src, op.ID), true
	case "edge":
		return yamledit.FindConnectorLine(src, op.CI), true
	case "canvas":
		return yamledit.FindCanvasLine(src), true
	}
	return -1, false
}

// boolFieldPaths are the detail-editor fields whose YAML value is a typed
// boolean (effects bools). They're written bare via SetFieldRaw so the value
// round-trips as a bool, not the quoted string "true". Keep in sync with the
// "bool"-typed fields declared in fields.go.
var boolFieldPaths = map[string]bool{
	"appearance.assembly.highlights": true,
	"appearance.assembly.shadow":     true,
	"style.effects.faceSplit":        true,
	"style.effects.wireframe":        true,
}
