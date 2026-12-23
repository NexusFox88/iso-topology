package editing

import (
	"context"
	"fmt"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/d2input"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	scenepkg "github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/yamledit"
)

// dedupIDs returns op ids de-duplicated in first-seen order: a batch must apply
// each node's delta exactly once even if the caller lists an id twice.
func dedupIDs(ids []string) []string {
	seen := make(map[string]bool, len(ids))
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

// applyDeleteMulti deletes every node in op.IDs (each also dropping its
// connectors, exactly like a single delete) in one atomic surgery: any id that
// fails — missing, a container, an anchor donor — aborts the whole batch and
// the original source is returned unchanged.
func applyDeleteMulti(format string, src []byte, op EditOp) ([]byte, error) {
	ids := dedupIDs(op.IDs)
	if len(ids) == 0 {
		return src, fmt.Errorf("delete-multi: ids required")
	}
	out := src
	for _, id := range ids {
		var err error
		out, err = applyDelete(format, out, EditOp{Kind: "delete", Target: "node", ID: id})
		if err != nil {
			return src, fmt.Errorf("delete-multi %q: %w", id, err)
		}
	}
	return out, nil
}

// partIsContainer reports whether a part is a container — a group/boundary
// substrate or any part that actually wraps nested parts. Structural edits are
// blocked on these: duplicating one clones its children with COLLIDING ids
// (the rename touches only the container's own id), and deleting one removes a
// whole lane and its contents in a single click. Edit the YAML directly for
// those.
func partIsContainer(p *model.CompositePart) bool {
	return p != nil && (model.IsContainerShape(p.Shape) || len(p.Parts) > 0)
}

func applyDelete(format string, src []byte, op EditOp) ([]byte, error) {
	s := string(src)
	switch op.Target {
	case "node":
		if doc, derr := input.LoadInput(context.Background(), format, src, d2input.LayoutDagre); derr == nil {
			if partIsContainer(scenepkg.FindPart(doc, op.ID)) {
				return src, fmt.Errorf("delete: %q is a container — remove its nested parts first (deleting a whole lane from the canvas is disabled)", op.ID)
			}
		}
		// Refuse to delete a block that defines a YAML anchor still aliased
		// elsewhere — text deletion would strand the alias and corrupt the doc.
		if anchors := yamledit.ReferencedAnchorsInPart(s, op.ID); len(anchors) > 0 {
			return src, fmt.Errorf("delete: %q defines YAML anchor &%s still referenced elsewhere; inline or remove those references first", op.ID, strings.Join(anchors, ", &"))
		}
		out, ok := yamledit.DeletePart(s, op.ID)
		if !ok {
			return src, fmt.Errorf("delete: node %q not found", op.ID)
		}
		return updateScopeReferences([]byte(out), op.ID, "")
	case "edge":
		if start, end, found := yamledit.ConnectorItemRange(s, op.CI); found {
			return []byte(yamledit.DeleteLineRange(s, start, end)), nil
		}
		return src, fmt.Errorf("delete: connector %d not found", op.CI)
	}
	return src, fmt.Errorf("delete: target must be node|edge")
}

func applyDuplicate(format string, src []byte, op EditOp) ([]byte, error) {
	ox, oy := 40.0, 40.0
	if doc, derr := input.LoadInput(context.Background(), format, src, d2input.LayoutDagre); derr == nil {
		if partIsContainer(scenepkg.FindPart(doc, op.ID)) {
			return src, fmt.Errorf("duplicate: %q is a container — duplicating it would clone its nested parts with colliding ids; duplicate the children individually", op.ID)
		}
		if cx, cy, _, found := layout.ResolvePartOffset(doc, op.ID); found {
			ox, oy = cx+40, cy+40
		}
	}
	out, ok := yamledit.DuplicatePart(string(src), op.ID, ox, oy)
	if !ok {
		return src, fmt.Errorf("duplicate: node %q not found", op.ID)
	}
	return []byte(out), nil
}

// childOrigin returns the absolute world position at which a child of targetID
// has its local (0,0,0). It is measured EMPIRICALLY from an existing child:
// since the renderer composes child_world = childOrigin + child_offset, any
// existing child C gives childOrigin = world(C) − authoredOffset(C). This is
// correct for every container kind — authored, layout-solved, and autosize
// (whose ±sx/sy normalisation cancels out of child world positions) — without
// special-casing any of them. Falls back to the container's lowered position +
// slab height when it has no measurable child yet. Scene root → world origin.
func childOrigin(doc *model.Document, lowered map[string]*model.CompositePart, src, targetID string) (x, y, z float64) {
	if targetID == "" {
		return 0, 0, 0
	}
	if tp := scenepkg.FindPart(doc, targetID); tp != nil {
		for _, c := range tp.Parts {
			if c == nil || c.ID == "" {
				continue
			}
			cw := lowered[c.ID]
			if cw == nil {
				continue
			}
			if ox, oy, oz, ok := yamledit.ReadInlineOffset(src, yamledit.FindPartIDLine(src, c.ID)); ok {
				wx, wy, wz := scenepkg.WorldXYZ(cw)
				gx, gy := scenepkg.PartGridOffset(c, doc.Scene().GridStep)
				return wx - ox - gx, wy - oy - gy, wz - oz
			}
		}
	}
	// Fallback: no measurable existing child — derive from the container's own
	// lowered world position plus its slab height (children sit on the slab).
	tp := lowered[targetID]
	if tp == nil {
		return 0, 0, 0
	}
	x, y, z = scenepkg.WorldXYZ(tp)
	slabH := scenepkg.DefaultGroupSubstrateH
	if tp.Geom != nil && tp.Geom.H > 0 {
		slabH = tp.Geom.H
	}
	return x, y, z + slabH
}

// For a chosen design all child offsets are already parent-local. Reading
// authored offsets here would subtract a pre-normalization coordinate instead.
func resolvedChildOrigin(doc *model.Document, lowered map[string]*model.CompositePart, targetID string) (x, y, z float64) {
	if targetID == "" {
		return 0, 0, 0
	}
	if parent := scenepkg.FindPart(doc, targetID); parent != nil {
		for _, child := range parent.Parts {
			if child == nil || lowered[child.ID] == nil {
				continue
			}
			wx, wy, wz := scenepkg.WorldXYZ(lowered[child.ID])
			lx, ly, lz := scenepkg.PartLocalOffset(child, doc.Scene().GridStep)
			return wx - lx, wy - ly, wz - lz
		}
	}
	return childOrigin(doc, lowered, "", targetID)
}

// applyReparent moves a node into another group (op.Target) or to the scene
// root (op.Target == ""). It's the engine half of Studio's drag-into / drag-out
// of a group. It is POSITION-PRESERVING into ANY container: the node keeps its
// exact on-screen position, computed from the renderer's own world-coordinate
// resolver (resolveLowered), so the result can't drift from what's drawn and the
// scene bbox/viewBox — hence every other node — is unaffected.
func applyReparent(format string, src []byte, op EditOp) ([]byte, error) {
	return applyReparentResolved(format, src, op, nil)
}

func applyReparentResolved(format string, src []byte, op EditOp, resolved *model.Document) ([]byte, error) {
	doc, derr := input.LoadInput(context.Background(), format, src, d2input.LayoutDagre)
	// Capture layout-ness of the source/target groups NOW, before resolveLowered
	// runs applyLayout (which solves and clears the Layout field on the doc).
	oldParent := ""
	oldHasLayout, targetHasLayout := false, false
	var referrers []string // nodes whose place: references op.ID
	if derr == nil {
		if scenepkg.FindPart(doc, op.ID) == nil {
			return src, fmt.Errorf("reparent: node %q not found", op.ID)
		}
		oldParent = scenepkg.ParentOf(doc, op.ID)
		oldHasLayout = oldParent != "" && layout.GroupHasLayout(doc, oldParent)
		targetHasLayout = op.Target != "" && layout.GroupHasLayout(doc, op.Target)
		referrers = placeReferrers(doc, op.ID) // capture before applyLayout clears Place
		// No-op when the parent doesn't actually change, so an in-group drag
		// (which also fires a reparent to the same group) keeps its offset.
		if oldParent == op.Target {
			return src, nil
		}
		if op.Target != "" {
			if !partIsContainer(scenepkg.FindPart(doc, op.Target)) {
				return src, fmt.Errorf("reparent: target %q is not a container", op.Target)
			}
			// A container can't be moved into its own subtree (it would orphan
			// itself); refuse op.Target that lives inside op.ID.
			if moving := scenepkg.FindPart(doc, op.ID); scenepkg.ContainsPart(moving, op.Target) {
				return src, fmt.Errorf("reparent: cannot move %q into its own descendant %q", op.ID, op.Target)
			}
		}
	}
	if resolved != nil {
		// The design workflow retains siblings in explicit state. Use the actual
		// displayed geometry, without baking automatic positions into source.
		doc = resolved
		oldHasLayout, targetHasLayout = false, false
	}
	out, ok := yamledit.MovePart(string(src), op.ID, op.Target)
	if !ok {
		return src, fmt.Errorf("reparent: could not move %q into %q", op.ID, op.Target)
	}

	// Position-preserving reparent. MovePart strips the node's inline offset;
	// re-home it at the SAME world position the renderer currently draws it, so
	// it stays exactly where it was regardless of the destination's layout/
	// autosize behaviour. New offset = node world − the world origin the new
	// parent gives its children. World position is unchanged ⇒ scene bbox is
	// unchanged ⇒ no other node moves.
	if doc != nil {
		if lowered := layout.ResolveLowered(doc); lowered[op.ID] != nil {
			wx, wy, wz := scenepkg.WorldXYZ(lowered[op.ID])
			cox, coy, coz := childOrigin(doc, lowered, string(src), op.Target)
			if resolved != nil {
				cox, coy, coz = resolvedChildOrigin(doc, lowered, op.Target)
			}

			// A layout-mode group (row/col/grid) on EITHER end re-arranges its
			// children when membership changes, which would move every sibling.
			// Freeze each such group's CURRENT solved positions into explicit
			// offsets so the move is local: the siblings stay put and the
			// preserving offset written below is honoured (no solver to override
			// it). Mirrors applyMove's layout-group handling.
			ident := func(v float64) float64 { return v }
			if oldHasLayout {
				offs := layout.ResolveChildOffsets(doc, oldParent)
				delete(offs, op.ID) // it's leaving; its offset is set below
				out = yamledit.FreezeGroupLayoutText(out, oldParent)
				out = freezeOffsets(out, offs, "", 0, 0, ident)
			}
			if targetHasLayout {
				out = yamledit.FreezeGroupLayoutText(out, op.Target)
				out = freezeOffsets(out, layout.ResolveChildOffsets(doc, op.Target), "", 0, 0, ident)
			}

			// Reconcile place: references. The moved node may carry a place ref to
			// a former sibling (now dangling), and OTHER nodes may reference the
			// moved node and no longer be its siblings. For each such node freeze
			// its current position into an explicit offset and drop the place key,
			// so the reference can't error and the node stays put. (The moved
			// node's own offset is written below; just drop its place here.)
			out = yamledit.RemovePartKey(out, op.ID, "place")
			for _, ref := range referrers {
				if ref == op.ID || scenepkg.ParentOf(doc, ref) == op.Target {
					continue // still a sibling of the moved node — ref stays valid
				}
				lw := lowered[ref]
				if lw == nil {
					continue
				}
				rx, ry, rz := scenepkg.WorldXYZ(lw)
				rcox, rcoy, rcoz := childOrigin(doc, lowered, string(src), scenepkg.ParentOf(doc, ref))
				if resolved != nil {
					rcox, rcoy, rcoz = resolvedChildOrigin(doc, lowered, scenepkg.ParentOf(doc, ref))
				}
				out = yamledit.RemovePartKey(out, ref, "place")
				if line := yamledit.FindPartIDLine(out, ref); line >= 0 {
					gx, gy := scenepkg.PartGridOffset(scenepkg.FindPart(doc, ref), doc.Scene().GridStep)
					if o2, ok2 := yamledit.UpsertInlineKey(out, line, "offset", rx-rcox-gx, ry-rcoy-gy, rz-rcoz); ok2 {
						out = o2
					}
				}
			}

			// Write the moved node's preserving offset LAST so it wins over any
			// stale value a freeze pass may have written for it.
			if line := yamledit.FindPartIDLine(out, op.ID); line >= 0 {
				gx, gy := scenepkg.PartGridOffset(scenepkg.FindPart(doc, op.ID), doc.Scene().GridStep)
				if o2, ok2 := yamledit.UpsertInlineKey(out, line, "offset", wx-cox-gx, wy-coy-gy, wz-coz); ok2 {
					out = o2
				}
			}
		}
	}
	return []byte(out), nil
}

// placeReferrers returns the ids of parts whose place: relation references the
// given id (rightOf/leftOf/above/behind/inFrontOf). Captured before applyLayout
// so reparent can reconcile refs that a scope change would dangle.
func placeReferrers(doc *model.Document, id string) []string {
	if doc == nil || id == "" {
		return nil
	}
	var out []string
	var walk func(ps []*model.CompositePart)
	walk = func(ps []*model.CompositePart) {
		for _, p := range ps {
			if p == nil {
				continue
			}
			if pl := p.Place; pl != nil && p.ID != "" &&
				(pl.RightOf == id || pl.LeftOf == id || pl.Above == id || pl.Behind == id || pl.InFrontOf == id) {
				out = append(out, p.ID)
			}
			walk(p.Parts)
		}
	}
	if sc := doc.Scene(); sc != nil {
		walk(sc.Parts)
	}
	return out
}
