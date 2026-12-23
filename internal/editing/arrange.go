package editing

import (
	"fmt"
	"math"
	"net/url"
	"sort"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/yamledit"
)

// Arrange sibling footprints in their parent's coordinates. Validate the
// entire proposal before moving any node. The first selected item is the
// reference for alignment, and distribution keeps both extremes fixed.
func arrange(format string, src []byte, op EditOp, previous *layout.LayoutState) ([]byte, error) {
	if format != "yaml" {
		return src, fmt.Errorf("arrange requires YAML")
	}
	doc, err := input.ParseYAML(src)
	if err != nil {
		return src, err
	}
	if doc.Scene() == nil || len(doc.Nodes) != 1 {
		return src, fmt.Errorf("choose one scene")
	}
	ids := dedupIDs(op.IDs)
	if len(ids) == 0 {
		return src, fmt.Errorf("select sibling nodes")
	}
	state := layout.CaptureLayoutState(layout.ResolvedLayout(doc.Scene(), doc.Canvas))
	if previous != nil {
		state = *previous
	}
	keys := map[string]string{}
	for key := range state.Positions {
		id, _ := url.PathUnescape(key[strings.LastIndex(key, "/")+1:])
		keys[id] = key
	}
	parent := scene.ParentOf(doc, ids[0])
	selected := map[string]bool{}
	positions := map[string]layout.LayoutPosition{}
	for _, id := range ids {
		p, ok := state.Positions[keys[id]]
		if !ok || scene.ParentOf(doc, id) != parent || p.Locked {
			return src, fmt.Errorf("choose unlocked siblings: %s", id)
		}
		selected[id] = true
		positions[id] = p
	}
	action := op.Fields["action"]
	text := yamledit.ExpandInlineParts(string(src))
	check := func(out string) ([]byte, error) {
		after, e := input.ParseYAML([]byte(out))
		if e != nil {
			return src, e
		}
		if after.Scene() == nil || len(after.Scene().Connectors) != len(doc.Scene().Connectors) {
			return src, fmt.Errorf("arrangement would drop a connector")
		}
		for _, issue := range diagnostics.Validate(after) {
			if issue.Severity == model.SeverityError {
				return src, fmt.Errorf("%s: %s", issue.Path, issue.Message)
			}
		}
		return []byte(out), nil
	}
	if action == "scale" || action == "raise" || action == "lower" {
		if len(ids) != 1 {
			return src, fmt.Errorf("select a single group")
		}
		if action == "scale" {
			text, err = scaleGroup(text, doc, ids[0], op.Fields["scale"], state, keys, previous != nil)
		} else {
			text, err = orderGroup(text, doc, ids[0], action == "raise", state, keys)
		}
		if err != nil {
			return src, err
		}
		return check(text)
	}
	if action == "group" || action == "ungroup" {
		group := op.ID
		if action == "group" {
			if !isCleanID(group) || scene.FindPart(doc, group) != nil || len(ids) < 2 {
				return src, fmt.Errorf("choose a new group ID and at least two nodes")
			}
			var name string
			for k := range doc.Nodes {
				name = k
			}
			path := []string{"nodes", name, "parts"}
			if parent != "" {
				for _, bit := range strings.Split(keys[parent], "/") {
					id, _ := url.PathUnescape(bit)
					path = append(path, "@"+id, "parts")
				}
			}
			x, y := math.Inf(1), math.Inf(1)
			for _, p := range positions {
				x = math.Min(x, p.X)
				y = math.Min(y, p.Y)
			}
			label := strings.TrimSpace(op.Fields["label"])
			if label == "" {
				label = group
			}
			item := &model.CompositePart{ID: group, Label: label, Shape: "boundary", Offset: &model.WorldPoint{WX: x - 40, WY: y - 40}}
			text, err = yamledit.AppendItems(text, path, []*model.CompositePart{item})
			if err != nil {
				return src, err
			}
		} else {
			if len(ids) != 1 || group != ids[0] {
				return src, fmt.Errorf("select one group")
			}
			root := scene.FindPart(doc, group)
			if root == nil || len(root.Parts) == 0 {
				return src, fmt.Errorf("empty group")
			}
			for _, a := range append(doc.Annotations, doc.Scene().Annotations...) {
				if model.EdgeEndpointBase(a.Anchor) == group {
					return src, fmt.Errorf("detach group annotations first")
				}
			}
			if len(placeReferrers(doc, group)) > 0 {
				return src, fmt.Errorf("group has placement dependencies")
			}
			ids = nil
			for _, p := range root.Parts {
				if state.Positions[keys[p.ID]].Locked {
					return src, fmt.Errorf("locked child %s", p.ID)
				}
				ids = append(ids, p.ID)
			}
		}
		dest := group
		if action == "ungroup" {
			dest = parent
		}
		for _, id := range ids {
			data, e := applyReparent(format, []byte(text), EditOp{Kind: "reparent", ID: id, Target: dest})
			if e != nil {
				return src, e
			}
			text = string(data)
		}
		if action == "ungroup" {
			var ok bool
			text, ok = yamledit.DeletePart(text, group)
			if !ok {
				return src, fmt.Errorf("could not remove empty container")
			}
		}
		for _, id := range ids {
			if yamledit.FindPartIDLine(text, id) < 0 {
				return src, fmt.Errorf("missing child %s", id)
			}
		}
		return check(text)
	}
	if len(ids) < 2 {
		return src, fmt.Errorf("select at least two nodes")
	}
	vertical := strings.HasSuffix(action, "-y")
	start := func(p layout.LayoutPosition) float64 {
		if vertical {
			return p.Y
		}
		return p.X
	}
	size := func(p layout.LayoutPosition) float64 {
		if vertical {
			return p.D
		}
		return p.W
	}
	target := start(positions[ids[0]])
	gap := 0.
	switch action {
	case "align-x", "align-y":
	case "distribute-x", "distribute-y":
		if len(ids) < 3 {
			return src, fmt.Errorf("select three or more nodes")
		}
		sort.SliceStable(ids, func(i, j int) bool { return start(positions[ids[i]]) < start(positions[ids[j]]) })
		target = start(positions[ids[0]])
		last := positions[ids[len(ids)-1]]
		available := start(last) + size(last) - target
		for _, id := range ids {
			available -= size(positions[id])
		}
		if available < 0 {
			return src, fmt.Errorf("not enough room to distribute")
		}
		gap = available / float64(len(ids)-1)
	default:
		return src, fmt.Errorf("unknown arrangement %q", action)
	}
	for _, id := range ids {
		p := positions[id]
		if vertical {
			p.Y = target
		} else {
			p.X = target
		}
		positions[id] = p
		if strings.HasPrefix(action, "distribute") {
			target += size(p) + gap
		}
	}
	siblings := doc.Scene().Parts
	if parent != "" {
		siblings = scene.FindPart(doc, parent).Parts
	}
	for _, id := range ids {
		a := positions[id]
		for _, q := range siblings {
			if id == q.ID {
				continue
			}
			b := state.Positions[keys[q.ID]]
			if selected[q.ID] {
				b = positions[q.ID]
			}
			if a.X < b.X+b.W-1e-6 && a.X+a.W > b.X+1e-6 && a.Y < b.Y+b.D-1e-6 && a.Y+a.D > b.Y+1e-6 {
				return src, fmt.Errorf("arrangement would overlap %s and %s", id, q.ID)
			}
		}
	}
	for _, id := range ids {
		p, b := positions[id], state.Positions[keys[id]]
		if previous != nil {
			text, err = removeDesignPlacement(format, text, id)
			if err != nil {
				return src, err
			}
			previous.Positions[keys[id]] = p
		} else {
			data, e := applyMoveNode(format, []byte(text), EditOp{Kind: "move", Target: "node", ID: id, DWX: p.X - b.X, DWY: p.Y - b.Y})
			if e != nil {
				return src, e
			}
			text = string(data)
		}
	}
	return check(text)
}
