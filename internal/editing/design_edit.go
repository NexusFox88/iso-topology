package editing

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/yamledit"
)

// ApplyDesignEdit consumes the geometry the user saw. Automatic coordinates stay
// in explicit state; only an intentional source edit changes authored DSL.
func ApplyDesignEdit(format string, src []byte, op EditOp, before DesignResult) ([]byte, layout.LayoutState, error) {
	state := before.State
	state.Positions = map[string]layout.LayoutPosition{}
	for key, p := range before.State.Positions {
		state.Positions[key] = p
	}
	rollback := func(err error) ([]byte, layout.LayoutState, error) { return src, before.State, err }
	keys := map[string]string{}
	for key := range state.Positions {
		bits := strings.Split(key, "/")
		id, _ := url.PathUnescape(bits[len(bits)-1])
		keys[id] = key
	}
	// A one-axis resize must keep the other dimensions the user saw. A newly
	// authored partial geom otherwise falls back to legacy primitive dimensions.
	// A one-axis position edit likewise preserves the other displayed coordinates.
	// Materialize only the edited group, only for an explicit edit; previews and
	// unrelated edits still leave automatic geometry in the design state.
	if op.Kind == "set-field" && op.Target == "node" {
		resizing, positioning := false, false
		for _, key := range []string{"geom.w", "geom.d", "geom.h"} {
			resizing = resizing || strings.TrimSpace(op.Fields[key]) != ""
		}
		for _, key := range []string{"offset.wx", "offset.wy", "offset.wz"} {
			positioning = positioning || strings.TrimSpace(op.Fields[key]) != ""
		}
		if resizing || positioning {
			fields, e := before.Fields(format, src, "node", op.ID, 0)
			if e != nil {
				return rollback(e)
			}
			changes := map[string]string{}
			for k, v := range op.Fields {
				changes[k] = v
			}
			for _, f := range fields {
				if !(resizing && strings.HasPrefix(f.Path, "geom.")) && !(positioning && strings.HasPrefix(f.Path, "offset.")) {
					continue
				}
				if _, edited := changes[f.Path]; !edited && f.Value == "" && f.Eff != "" {
					changes[f.Path] = f.Eff
				}
			}
			op.Fields = changes
		}
	}
	var out []byte
	var err error
	switch {
	case op.Kind == "move-multi" || op.Kind == "move" && op.Target == "node":
		for _, v := range []float64{op.DWX, op.DWY, op.Snap} {
			if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > model.MaxGeomDim {
				return rollback(fmt.Errorf("invalid design move delta"))
			}
		}
		ids := []string{op.ID}
		if op.Kind == "move-multi" {
			ids = dedupIDs(op.IDs)
		}
		if len(ids) == 0 {
			return rollback(fmt.Errorf("move requires node IDs"))
		}
		selected := map[string]bool{}
		for _, id := range ids {
			if _, ok := keys[id]; !ok {
				return rollback(fmt.Errorf("move: node %q not found", id))
			}
			selected[keys[id]] = true
		}
		authored, parseErr := input.Parse(src)
		if parseErr != nil {
			return rollback(fmt.Errorf("direct design moves require YAML or JSON source: %w", parseErr))
		}
		text := string(src)
		if op.DWX == 0 && op.DWY == 0 {
			return src, state, nil
		}
		for _, id := range ids {
			key, ok := keys[id]
			if !ok {
				return rollback(fmt.Errorf("move: node %q not found", id))
			}
			ancestorMoved := false
			for parent := key; strings.Contains(parent, "/"); {
				parent = parent[:strings.LastIndex(parent, "/")]
				if selected[parent] {
					ancestorMoved = true
					break
				}
			}
			if ancestorMoved {
				continue
			}
			p := state.Positions[key]
			p.X, p.Y, p.Locked = p.X+op.DWX, p.Y+op.DWY, true
			if op.Snap > 0 {
				p.X, p.Y = math.Round(p.X/op.Snap)*op.Snap, math.Round(p.Y/op.Snap)*op.Snap
			}
			state.Positions[key] = p
			// A direct drag replaces the moved node's old source placement. It
			// never freezes the layout or writes coordinates for its siblings.
			part := scene.FindPart(authored, id)
			if part != nil && (part.Offset != nil || part.Position != nil || part.Place != nil) {
				text, err = removeDesignPlacement(format, text, id)
				if err != nil {
					return rollback(err)
				}
			}
		}
		out = []byte(text)
	case op.Kind == "move-segment":
		out, err = applyMoveSegmentResolved(format, src, op, before.document)
	case op.Kind == "arrange":
		out, err = arrange(format, src, op, &state)
	case op.Kind == "clone":
		out, err = cloneSubgraph(format, src, op, &state)
	case op.Kind == "duplicate":
		if partIsContainer(scene.FindPart(before.document, op.ID)) {
			return rollback(fmt.Errorf("duplicate: duplicate individual children, not a container with nested IDs"))
		}
		out, err = ApplyOpText(format, src, op)
		if err == nil {
			// Duplicates join automatic placement instead of baking a cold-start
			// offset unrelated to the displayed source node's location.
			if doc, e := input.Parse(out); e == nil {
				var walk func([]*model.CompositePart)
				walk = func(parts []*model.CompositePart) {
					for _, p := range parts {
						if p == nil {
							continue
						}
						if _, existed := keys[p.ID]; !existed {
							var next string
							next, err = removeDesignPlacement(format, string(out), p.ID)
							if err != nil {
								return
							}
							out = []byte(next)
						}
						walk(p.Parts)
					}
				}
				walk(doc.Scene().Parts)
			}
		}
	case op.Kind == "reparent":
		if _, ok := keys[op.ID]; ok && scene.ParentOf(before.document, op.ID) == op.Target {
			return src, state, nil
		}
		out, err = applyReparentResolved(format, src, op, before.document)
		if err == nil {
			// Reparent's preserving offset is an intentional position in the
			// new parent. Keep it in state, not in a second layout pass where
			// container padding could normalize it again.
			parsed, e := input.Parse(out)
			if e != nil {
				return rollback(e)
			}
			moved := scene.FindPart(parsed, op.ID)
			if moved == nil {
				return rollback(fmt.Errorf("reparent lost node %q", op.ID))
			}
			x, y, z := scene.PartLocalOffset(moved, parsed.Scene().GridStep)
			cleaned, e := removeDesignPlacement(format, string(out), op.ID)
			if e != nil {
				return rollback(e)
			}
			out = []byte(cleaned)
			old := keys[op.ID]
			prefix := url.PathEscape(op.ID)
			if op.Target != "" {
				prefix = keys[op.Target] + "/" + prefix
			}
			for key, p := range before.State.Positions {
				if key == old || strings.HasPrefix(key, old+"/") {
					if key == old {
						p.X, p.Y, p.Z, p.Locked = x, y, z, true
					}
					delete(state.Positions, key)
					state.Positions[prefix+strings.TrimPrefix(key, old)] = p
				}
			}
		}
	default:
		if op.Kind == "add" || op.Kind == "service" {
			copy := map[string]string{}
			for k, v := range op.Fields {
				copy[k] = v
			}
			if copy["sizing"] == "" {
				copy["sizing"] = "auto"
			}
			op.Fields = copy
		}
		out, err = ApplyOpText(format, src, op)
	}
	if err != nil {
		return rollback(err)
	}
	if err := layout.ValidateLayoutState(&model.Node{}, &state); err != nil {
		return rollback(err)
	}
	return out, state, nil
}

func removeDesignPlacement(format, text, id string) (string, error) {
	if format != "json" {
		text = yamledit.ExpandInlineParts(text)
		for _, field := range []string{"offset", "position", "place"} {
			text = yamledit.RemovePartKey(text, id, field)
		}
		return text, nil
	}
	var value map[string]any
	decoder := json.NewDecoder(bytes.NewBufferString(text))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return text, err
	}
	var walk func(any)
	walk = func(v any) {
		switch item := v.(type) {
		case map[string]any:
			if item["id"] == id {
				for _, field := range []string{"offset", "position", "place"} {
					delete(item, field)
				}
			}
			if parts, ok := item["parts"]; ok {
				walk(parts)
			}
		case []any:
			for _, p := range item {
				walk(p)
			}
		}
	}
	if nodes, ok := value["nodes"].(map[string]any); ok {
		for _, n := range nodes {
			walk(n)
		}
	}
	out, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return text, err
	}
	return string(out), nil
}
