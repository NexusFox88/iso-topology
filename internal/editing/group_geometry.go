package editing

import (
	"fmt"
	"math"
	"strconv"

	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/yamledit"
)

// Move a background one step among its sibling substrates. Automatic depth
// order is a different policy; never silently disable it on a user's canvas.
func orderGroup(text string, doc *model.Document, id string, forward bool, state layout.LayoutState, keys map[string]string) (string, error) {
	if doc.Canvas != nil && doc.Canvas.DepthSort {
		return text, fmt.Errorf("turn off automatic depth sorting before reordering groups")
	}
	parent := scene.ParentOf(doc, id)
	parts := doc.Scene().Parts
	if parent != "" {
		parts = scene.FindPart(doc, parent).Parts
	}
	at := -1
	var groups []string
	for _, p := range parts {
		if p == nil || !model.IsContainerShape(p.Shape) {
			continue
		}
		if p.ID == id {
			at = len(groups)
		}
		groups = append(groups, p.ID)
	}
	if at < 0 {
		return text, fmt.Errorf("select a deployment group")
	}
	next := at - 1
	if forward {
		next = at + 1
	}
	if next < 0 || next >= len(groups) {
		return text, fmt.Errorf("group is already at the edge of the stack")
	}
	other := groups[next]
	if state.Positions[keys[other]].Locked {
		return text, fmt.Errorf("locked group %s", other)
	}
	for _, key := range []string{id, other} {
		p := scene.FindPart(doc, key)
		if p.Offset == nil && p.Position == nil {
			return text, fmt.Errorf("position %s before changing the background order", key)
		}
	}
	return yamledit.SwapPartBlocks(text, id, other)
}

// Resize the group's floor plan about its own origin. Height, label type,
// line widths and port fractions stay fixed. Never materialize unrelated
// layout state, or stretch a group through a locked or fixed-size neighbor.
func scaleGroup(text string, doc *model.Document, id, raw string, state layout.LayoutState, keys map[string]string, project bool) (string, error) {
	factor, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(factor) || factor < .25 || factor > 4 {
		return text, fmt.Errorf("use a group scale between 25%% and 400%%")
	}
	if factor == 1 {
		return text, nil
	}
	root := scene.FindPart(doc, id)
	if root == nil || len(root.Parts) == 0 || !model.IsContainerShape(root.Shape) {
		return text, fmt.Errorf("select one group to resize")
	}
	changed := map[string]layout.LayoutPosition{}
	order := []string{}
	scene.WalkPartTree([]*model.CompositePart{root}, func(p *model.CompositePart) {
		if err != nil {
			return
		}
		old, ok := state.Positions[keys[p.ID]]
		if !ok || old.Locked || p.Place != nil || p.Position != nil || p.Stack != nil || p.Appearance != nil {
			err = fmt.Errorf("cannot scale %s with a lock, placement constraint, stack or model", p.ID)
			return
		}
		if p.ID != id {
			old.X *= factor
			old.Y *= factor
		}
		old.W *= factor
		old.D *= factor
		if min(old.W, old.D) < 24 || max(old.W, old.D) > model.MaxGeomDim {
			err = fmt.Errorf("scaled dimensions outside safe bounds at %s", p.ID)
			return
		}
		changed[p.ID] = old
		order = append(order, p.ID)
	})
	if err != nil {
		return text, err
	}
	for i, c := range doc.Scene().Connectors {
		_, a := changed[model.EdgeEndpointBase(c.From)]
		_, b := changed[model.EdgeEndpointBase(c.To)]
		if (a || b) && (len(c.Waypoints)+len(c.PlanWaypoints)+len(c.Waypoints3D) > 0 || c.Bend != nil) {
			return text, fmt.Errorf("remove manual bends on connection %d before scaling", i+1)
		}
	}
	siblings := doc.Scene().Parts
	parent := scene.ParentOf(doc, id)
	a := changed[id]
	if parent != "" {
		g := scene.FindPart(doc, parent)
		siblings = g.Parts
		if g.Geom != nil && (g.Geom.W > 0 && a.X+a.W > g.Geom.W || g.Geom.D > 0 && a.Y+a.D > g.Geom.D) {
			return text, fmt.Errorf("scaled group exceeds parent %s", parent)
		}
	}
	for _, p := range siblings {
		if p == nil || p.ID == id {
			continue
		}
		b := state.Positions[keys[p.ID]]
		if a.X < b.X+b.W && a.X+a.W > b.X && a.Y < b.Y+b.D && a.Y+a.D > b.Y {
			return text, fmt.Errorf("resize would overlap %s", p.ID)
		}
	}
	number := func(x float64) string { return strconv.FormatFloat(x, 'f', -1, 64) }
	data := []byte(text)
	for _, key := range order {
		p := scene.FindPart(doc, key)
		pos := changed[key]
		fields := map[string]string{"geom.w": number(pos.W), "geom.d": number(pos.D)}
		// Keep the authored origin for positioned children. Automatic project
		// children move in state only; a source-only drawing needs explicit XY.
		if key != id && (p.Offset != nil || !project) {
			x, y := pos.X, pos.Y
			if p.Offset != nil {
				x = p.Offset.WX * factor
				y = p.Offset.WY * factor
			}
			fields["offset.wx"], fields["offset.wy"] = number(x), number(y)
		}
		if p.Geom == nil || p.Geom.H == 0 {
			fields["geom.h"] = number(pos.H)
		}
		data, err = applySetField(data, EditOp{Target: "node", ID: key, Fields: fields})
		if err != nil {
			return text, err
		}
	}
	parsed, err := input.ParseYAML(data)
	if err != nil {
		return text, err
	}
	for _, key := range order {
		p := scene.FindPart(parsed, key)
		pos := changed[key]
		if p == nil || p.Geom == nil || math.Abs(p.Geom.W-pos.W)+math.Abs(p.Geom.D-pos.D) > .01 {
			return text, fmt.Errorf("failed to resize %s", key)
		}
		if key != id && p.Offset != nil && (p.Offset.WX < 0 || p.Offset.WY < 0) {
			return text, fmt.Errorf("negative child position at %s", key)
		}
	}
	if project {
		for key, pos := range changed {
			state.Positions[keys[key]] = pos
		}
	}
	return string(data), nil
}
