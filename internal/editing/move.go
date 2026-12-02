package editing

import (
	"context"
	"fmt"
	"math"
	"sort"

	"github.com/MarkovWangRR/iso-topology/internal/d2input"
	"github.com/MarkovWangRR/iso-topology/internal/input"
	"github.com/MarkovWangRR/iso-topology/internal/layout"
	scenepkg "github.com/MarkovWangRR/iso-topology/internal/scene"
	"github.com/MarkovWangRR/iso-topology/yamledit"
)

// freezeOffsets writes an explicit `offset:` for every id in offs (re-finding
// each line since a write shifts numbers), adding the world delta to nudgeID.
func freezeOffsets(out string, offs map[string][3]float64, nudgeID string, dwx, dwy float64, snap func(float64) float64) string {
	ids := make([]string, 0, len(offs))
	for id := range offs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		o := offs[id]
		wx, wy, wz := o[0], o[1], o[2]
		if id == nudgeID {
			wx, wy = snap(wx+dwx), snap(wy+dwy)
		}
		if o2, ok := yamledit.UpsertInlineKey(out, yamledit.FindPartIDLine(out, id), "offset", wx, wy, wz); ok {
			out = o2
		}
	}
	return out
}

// applyMoveNode is the node half of the move op WITHOUT the connector-reroute
// pass: it returns the text with the node's offset rewritten (freezing layout
// scenes/groups exactly as before). applyMove wraps it with a reroute so the
// single-move behaviour is unchanged; applyMoveMulti chains it across every id
// first and reroutes once at the end — mid-batch rerouting would score edges
// against partners that haven't moved yet and bake stale detours in.
func applyMoveNode(format string, src []byte, op EditOp) ([]byte, error) {
	doc, derr := input.LoadInput(context.Background(), format, src, d2input.LayoutDagre)
	if derr != nil {
		return src, derr
	}
	snap := func(v float64) float64 {
		if op.Snap > 0 {
			return math.Round(v/op.Snap) * op.Snap
		}
		return v
	}
	s := string(src)
	// A node nested in a LAYOUT-driven group: the root-only freeze below
	// never moves it (ResolveAllOffsets/SceneNeedsFreeze are root-scoped).
	// Freeze that group instead — drop its layout and pin every child to its
	// resolved offset — so the dragged child can actually move. Freeze the
	// root too if it still needs it, so the group itself stays put.
	if parent := scenepkg.ParentOf(doc, op.ID); parent != "" && layout.GroupHasLayout(doc, parent) {
		out := s
		if layout.SceneNeedsFreeze(doc) {
			out = freezeOffsets(yamledit.FreezeLayoutText(out), layout.ResolveAllOffsets(doc), "", 0, 0, snap)
		}
		out = yamledit.FreezeGroupLayoutText(out, parent)
		out = freezeOffsets(out, layout.ResolveChildOffsets(doc, parent), op.ID, op.DWX, op.DWY, snap)
		return []byte(out), nil
	}
	// drawio model: the FIRST manual move freezes the whole scene into
	// explicit coordinates and drops auto-layout, so the engine never
	// re-decides positions; later moves just nudge one node.
	if scenepkg.ParentOf(doc, op.ID) == "" && layout.SceneNeedsFreeze(doc) {
		offs := layout.ResolveAllOffsets(doc)
		out := yamledit.FreezeLayoutText(s)
		ids := make([]string, 0, len(offs))
		for id := range offs {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		for _, id := range ids {
			o := offs[id]
			wx, wy, wz := o[0], o[1], o[2]
			if id == op.ID {
				wx, wy = snap(wx+op.DWX), snap(wy+op.DWY)
			}
			var ok bool
			out, ok = yamledit.UpsertInlineKey(out, yamledit.FindPartIDLine(out, id), "offset", wx, wy, wz)
			if !ok {
				return src, fmt.Errorf("move: part %q not found after freeze", id)
			}
		}
		return []byte(out), nil
	}
	// Prefer the AUTHORED offset (read from the source text) when the part has
	// one: ResolvePartOffset returns the resolved render position, which inside
	// an autosize group folds in the slab's padding shift — baking that back
	// made a move non-idempotent (a zero-delta drag jumped the node by the
	// padding). The authored offset is the true base; fall back to resolving
	// only when the part has no offset yet (pure auto-layout).
	cx, cy, cz, authored := yamledit.ReadInlineOffset(s, yamledit.FindPartIDLine(s, op.ID))
	if !authored {
		// No authored offset — derive the part's CURRENT local offset from the
		// renderer's own resolver (world position minus its parent's child
		// origin), not ResolvePartOffset, whose solved baseline diverges from
		// what's drawn and made a move of an offset-less node non-idempotent.
		lowered := layout.ResolveLowered(doc)
		if lowered[op.ID] == nil {
			return src, fmt.Errorf("move: part %q not found", op.ID)
		}
		wx, wy, wz := scenepkg.WorldXYZ(lowered[op.ID])
		cox, coy, coz := childOrigin(doc, lowered, s, scenepkg.ParentOf(doc, op.ID))
		cx, cy, cz = wx-cox, wy-coy, wz-coz
	}
	out, ok := yamledit.UpsertInlineKey(s, yamledit.FindPartIDLine(s, op.ID), "offset", snap(cx+op.DWX), snap(cy+op.DWY), cz)
	if !ok {
		return src, fmt.Errorf("move: part %q line not found", op.ID)
	}
	return []byte(out), nil
}

// applyMoveMulti applies the SAME world delta to every node in op.IDs as one
// atomic text surgery: the moves chain on a working copy and the ORIGINAL
// source is returned untouched if any id fails (all-or-nothing, so a partial
// group move can never be persisted). Connector rerouting runs once at the
// end, against the final positions, so edges between two moved nodes are
// scored where they actually land.
func applyMoveMulti(format string, src []byte, op EditOp) ([]byte, error) {
	ids := dedupIDs(op.IDs)
	if len(ids) == 0 {
		return src, fmt.Errorf("move-multi: ids required")
	}
	out := src
	for _, id := range ids {
		sub := op
		sub.Kind, sub.Target, sub.ID, sub.IDs = "move", "node", id, nil
		var err error
		out, err = applyMoveNode(format, out, sub)
		if err != nil {
			return src, fmt.Errorf("move-multi %q: %w", id, err)
		}
	}
	for _, id := range ids {
		out = rerouteMovedConnectors(format, out, id)
	}
	return out, nil
}

func applyMove(format string, src []byte, op EditOp) ([]byte, error) {
	if op.Target == "node" {
		out, err := applyMoveNode(format, src, op)
		if err != nil {
			return src, err
		}
		return rerouteMovedConnectors(format, out, op.ID), nil
	}
	doc, derr := input.LoadInput(context.Background(), format, src, d2input.LayoutDagre)
	if derr != nil {
		return src, derr
	}
	s := string(src)
	switch op.Target {
	case "edge":
		if scene := doc.Scene(); scene != nil && op.CI >= 0 && op.CI < len(scene.Connectors) && len(scene.Connectors[op.CI].Waypoints3D) > 0 && (scene.Connectors[op.CI].Routing == "orthogonal" || scene.Connectors[op.CI].Routing == "orthogonal2") {
			return src, fmt.Errorf("move: this edge has a 3-D route; use move-segment or remove waypoints3d first")
		}
		// Per-segment waypoint edit (drawio-style) when supplied; else the
		// legacy single-corner bend accumulated from the current value.
		if len(op.Waypoints) > 0 {
			out, ok := yamledit.UpsertInlineList(s, yamledit.FindConnectorLine(s, op.CI), "waypoints", op.Waypoints)
			if !ok {
				return src, fmt.Errorf("move: connector %d not found", op.CI)
			}
			return []byte(out), nil
		}
		bx, by := layout.ConnectorBend(doc, op.CI)
		out, ok := yamledit.UpsertInlineKey(s, yamledit.FindConnectorLine(s, op.CI), "bend", bx+op.DWX, by+op.DWY, 0)
		if !ok {
			return src, fmt.Errorf("move: connector %d not found", op.CI)
		}
		return []byte(out), nil
	}
	return src, fmt.Errorf("move: target must be node|edge")
}
