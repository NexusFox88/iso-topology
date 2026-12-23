package editing

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/yamledit"
)

// CloneSummary uses source indices (including parallel edges), never display labels.
type CloneSummary struct {
	Reconnected      []CloneLink       `json:"reconnected_links,omitempty"`
	Rerouted         []int             `json:"rerouted_edges,omitempty"`
	CopiedNotes      []string          `json:"copied_annotations,omitempty"`
	OutsideNotes     []string          `json:"outside_annotations,omitempty"`
	OutsidePlacement []string          `json:"outside_placement,omitempty"`
	ExcludedLinks    []CloneLink       `json:"excluded_links,omitempty"`
	IDs              map[string]string `json:"ids"`
	Internal         []int             `json:"internal_edges"`
	External         []int             `json:"excluded_edges"`
	Roots            []string          `json:"roots"`
}

type CloneLink struct {
	Index int    `json:"index"`
	From  string `json:"from"`
	To    string `json:"to"`
}

func DescribeClone(src []byte, ids []string) (CloneSummary, error) {
	return DescribeCloneLinks(src, ids, "")
}

// DescribeCloneLinks returns the plan for one immutable source revision.
// Selection is by zero-based source index, so parallel links are distinct.
func DescribeCloneLinks(src []byte, ids []string, reconnect string) (CloneSummary, error) {
	doc, err := input.ParseYAML(src)
	if err != nil {
		return CloneSummary{}, err
	}
	return clonePlan(doc, ids, reconnect)
}

func clonePlan(doc *model.Document, ids []string, reconnect string) (CloneSummary, error) {
	r, err := describeClone(doc, ids)
	if err != nil || reconnect == "" {
		return r, err
	}
	requested := map[int]bool{}
	for _, key := range strings.Split(reconnect, ",") {
		index, e := strconv.Atoi(strings.TrimSpace(key))
		if e != nil || index < 0 || requested[index] {
			return r, fmt.Errorf("clone: expected unique external edge indices, got %q", key)
		}
		requested[index] = true
	}
	external := r.ExcludedLinks
	r.External = []int{}
	r.ExcludedLinks = nil
	for _, link := range external {
		if !requested[link.Index] {
			r.External = append(r.External, link.Index)
			r.ExcludedLinks = append(r.ExcludedLinks, link)
			continue
		}
		delete(requested, link.Index)
		if r.IDs[model.EdgeEndpointBase(link.From)] != "" {
			link.From = cloneRef(link.From, r.IDs)
		} else {
			link.To = cloneRef(link.To, r.IDs)
		}
		r.Reconnected = append(r.Reconnected, link)
		c := doc.Scene().Connectors[link.Index]
		if len(c.Waypoints)+len(c.Waypoints3D)+len(c.PlanWaypoints) > 0 || c.Bend != nil {
			r.Rerouted = append(r.Rerouted, link.Index)
		}
	}
	if len(requested) > 0 {
		return r, fmt.Errorf("clone: reconnect accepts only external edge indices from this selection")
	}
	return r, nil
}

func describeClone(doc *model.Document, ids []string) (CloneSummary, error) {
	r := CloneSummary{IDs: map[string]string{}, Internal: []int{}, External: []int{}}
	if doc.Scene() == nil || len(doc.Nodes) != 1 {
		return r, fmt.Errorf("clone requires a single scene")
	}
	used := map[string]bool{}
	if doc.Canvas != nil {
		for _, scope := range doc.Canvas.Scopes {
			used[scope.ID] = true
		}
	}
	parts := map[string]bool{}
	ambiguous := false
	scene.WalkParts(doc, func(p *model.CompositePart) {
		if p.ID == "" || used[p.ID] {
			ambiguous = true
		}
		used[p.ID] = true
		parts[p.ID] = true
	})
	if ambiguous {
		return r, fmt.Errorf("clone: missing or duplicate node ID")
	}
	selected := map[string]bool{}
	for _, id := range ids {
		if id == "" || !parts[id] {
			return r, fmt.Errorf("clone: unknown part %q", id)
		}
		selected[id] = true
	}
	var roots []*model.CompositePart
	var collect func([]*model.CompositePart)
	collect = func(parts []*model.CompositePart) {
		for _, p := range parts {
			if p == nil {
				continue
			}
			if selected[p.ID] {
				roots = append(roots, p)
				r.Roots = append(r.Roots, p.ID)
			} else {
				collect(p.Parts)
			}
		}
	}
	collect(doc.Scene().Parts)
	if len(roots) == 0 {
		return r, fmt.Errorf("clone requires at least one part")
	}
	for _, root := range roots {
		if scene.ParentOf(doc, root.ID) != scene.ParentOf(doc, roots[0].ID) {
			return r, fmt.Errorf("clone: choose siblings in one parent")
		}
	}
	var invalid bool
	scene.WalkPartTree(roots, func(p *model.CompositePart) {
		if p.ID == "" || r.IDs[p.ID] != "" {
			invalid = true
			return
		}
		next := p.ID + "-copy"
		for i := 2; used[next]; i++ {
			next = fmt.Sprintf("%s-copy%d", p.ID, i)
		}
		used[next] = true
		r.IDs[p.ID] = next
	})
	if invalid {
		return r, fmt.Errorf("clone: every part needs a unique ID")
	}
	scene.WalkPartTree(roots, func(p *model.CompositePart) {
		for _, ref := range placementRefs(p.Place) {
			if *ref != "" && r.IDs[*ref] == "" {
				r.OutsidePlacement = append(r.OutsidePlacement, p.ID+" -> "+*ref)
			}
		}
	})
	for _, notes := range [][]*model.Annotation{doc.Annotations, doc.Scene().Annotations} {
		for _, a := range notes {
			if a == nil || !parts[a.Anchor] {
				return r, fmt.Errorf("clone: invalid annotation anchor")
			}
			if r.IDs[a.Anchor] != "" {
				r.CopiedNotes = append(r.CopiedNotes, a.Anchor)
			} else {
				r.OutsideNotes = append(r.OutsideNotes, a.Anchor)
			}
		}
	}
	for i, c := range doc.Scene().Connectors {
		if c == nil {
			return r, fmt.Errorf("clone: nil connector %d", i)
		}
		a, b := r.IDs[model.EdgeEndpointBase(c.From)], r.IDs[model.EdgeEndpointBase(c.To)]
		if a != "" && b != "" {
			r.Internal = append(r.Internal, i)
		} else if a != "" || b != "" {
			r.External = append(r.External, i)
			r.ExcludedLinks = append(r.ExcludedLinks, CloneLink{Index: i, From: c.From, To: c.To})
		}
	}
	return r, nil
}

func placementRefs(p *model.Place) []*string {
	if p == nil {
		return nil
	}
	return []*string{&p.RightOf, &p.LeftOf, &p.InFrontOf, &p.Behind, &p.Above}
}

func cloneRef(ref string, ids map[string]string) string {
	base := model.EdgeEndpointBase(ref)
	id, a, _ := model.SplitConnectorRef(ref)
	return model.ConnectorRef(ids[base]+strings.TrimPrefix(id, base), a)
}

func cloneSubgraph(format string, src []byte, op EditOp, state *layout.LayoutState) ([]byte, error) {
	if format != "yaml" && format != "yml" {
		return src, fmt.Errorf("clone supports YAML source and YAML projects")
	}
	if op.Target != "" && op.Target != "node" {
		return src, fmt.Errorf("clone: destination must be the same parent")
	}
	doc, err := input.ParseAuthoredYAML(src)
	if err != nil {
		return src, err
	}
	ids := op.IDs
	if len(ids) == 0 {
		ids = []string{op.ID}
	}
	summary, err := clonePlan(doc, ids, op.Fields["reconnect"])
	if err != nil {
		return src, err
	}
	if len(summary.OutsidePlacement) > 0 {
		return src, fmt.Errorf("clone: include external place dependencies %s", strings.Join(summary.OutsidePlacement, ", "))
	}
	n := doc.Scene()
	var name string
	for k := range doc.Nodes {
		name = k
	}
	path := []string{"nodes", name}
	parent := scene.ParentOf(doc, summary.Roots[0])
	partPath, err := childListPath(doc, path, parent)
	if err != nil {
		return src, fmt.Errorf("clone: %w", err)
	}
	snapshot := layout.CaptureLayoutState(layout.ResolvedLayout(n, doc.Canvas))
	if state != nil {
		snapshot = *state
	}
	keys := map[string]string{}
	for key := range snapshot.Positions {
		fields := strings.Split(key, "/")
		id, _ := url.PathUnescape(fields[len(fields)-1])
		keys[id] = key
	}
	siblings := n.Parts
	if parent != "" {
		siblings = scene.FindPart(doc, parent).Parts
	}
	left, right := math.Inf(1), math.Inf(-1)
	for _, p := range siblings {
		if p == nil {
			continue
		}
		pos, ok := snapshot.Positions[keys[p.ID]]
		if !ok {
			return src, fmt.Errorf("clone: part %q has no resolved position", p.ID)
		}
		if summary.IDs[p.ID] != "" {
			left = math.Min(left, pos.X)
		}
		right = math.Max(right, pos.X+pos.W)
	}
	dx, dy := op.DWX, op.DWY
	if dx == 0 && dy == 0 {
		dx = right - left + 80
	}
	if math.IsNaN(dx+dy) || math.IsInf(dx+dy, 0) || math.Abs(dx) > model.MaxGeomDim || math.Abs(dy) > model.MaxGeomDim {
		return src, fmt.Errorf("clone: invalid offset")
	}
	var copies []*model.CompositePart
	for _, id := range summary.Roots {
		p := scene.FindPart(doc, id)
		pos := snapshot.Positions[keys[id]]
		x, y := pos.X+dx, pos.Y+dy
		for _, q := range siblings {
			if q == nil {
				continue
			}
			b := snapshot.Positions[keys[q.ID]]
			if x < b.X+b.W && x+pos.W > b.X && y < b.Y+b.D && y+pos.D > b.Y {
				return src, fmt.Errorf("clone: %q would overlap %q", id, q.ID)
			}
		}
		if parent != "" {
			g := scene.FindPart(doc, parent)
			if g.Geom != nil && (g.Geom.W > 0 && (x < 0 || x+pos.W > g.Geom.W) || g.Geom.D > 0 && (y < 0 || y+pos.D > g.Geom.D)) {
				return src, fmt.Errorf("clone: no space inside %q", parent)
			}
		}
		copies = append(copies, p)
	}
	// Mutate only our fresh parse. Source and previously accepted scene stay immutable.
	scene.WalkPartTree(copies, func(p *model.CompositePart) {
		id := p.ID
		p.ID = summary.IDs[id]
		for _, ref := range placementRefs(p.Place) {
			if *ref != "" {
				*ref = summary.IDs[*ref]
			}
		}
		if model.Contains(summary.Roots, id) && p.Place == nil {
			pos := snapshot.Positions[keys[id]]
			// Explicit positions are relative to the authored parent. Its
			// layout padding is applied again when we render the new copy.
			if p.Offset != nil || p.Position != nil {
				step := n.GridStep
				if step == 0 && doc.Canvas != nil {
					step = doc.Canvas.GridStep
				}
				pos.X, pos.Y, pos.Z = scene.PartLocalOffset(p, step)
			}
			p.Position = nil
			p.Offset = &model.WorldPoint{WX: pos.X + dx, WY: pos.Y + dy, WZ: pos.Z}
		}
	})
	text, err := yamledit.AppendItems(string(src), partPath, copies)
	if err != nil {
		return src, err
	}
	var edges []*model.Connector
	for _, i := range summary.Internal {
		c := n.Connectors[i]
		c.From, c.To = cloneRef(c.From, summary.IDs), cloneRef(c.To, summary.IDs)
		for _, points := range [][]model.WorldPoint{c.Waypoints, c.Waypoints3D, c.PlanWaypoints} {
			for j := range points {
				points[j].WX += dx
				points[j].WY += dy
			}
		}
		edges = append(edges, c)
	}
	// Only one end moves on a reconnected edge. Absolute bends no longer
	// describe its route. Preserve them on the original, never on the new link.
	for _, link := range summary.Reconnected {
		c := *n.Connectors[link.Index]
		c.From, c.To = link.From, link.To
		c.Waypoints, c.Waypoints3D, c.PlanWaypoints, c.Bend = nil, nil, nil, nil
		edges = append(edges, &c)
	}
	if len(edges) > 0 {
		text, err = yamledit.AppendItems(text, append(path, "connectors"), edges)
		if err != nil {
			return src, err
		}
	}
	for _, set := range []struct {
		path  []string
		items []*model.Annotation
	}{{[]string{"annotations"}, doc.Annotations}, {append(path, "annotations"), n.Annotations}} {
		var notes []*model.Annotation
		for _, a := range set.items {
			if a != nil && summary.IDs[a.Anchor] != "" {
				a.Anchor = summary.IDs[a.Anchor]
				notes = append(notes, a)
			}
		}
		if len(notes) > 0 {
			text, err = yamledit.AppendItems(text, set.path, notes)
			if err != nil {
				return src, err
			}
		}
	}
	check, err := input.ParseYAML([]byte(text))
	if err != nil {
		return src, err
	}
	for _, issue := range diagnostics.Validate(check) {
		if issue.Severity == model.SeverityError {
			return src, fmt.Errorf("clone: %s: %s", issue.Path, issue.Message)
		}
	}
	if state != nil {
		for id := range summary.IDs {
			key := keys[id]
			pos := snapshot.Positions[key]
			bits := strings.Split(key, "/")
			for j, s := range bits {
				old, _ := url.PathUnescape(s)
				if mapped, ok := summary.IDs[old]; ok {
					bits[j] = url.PathEscape(mapped)
				}
			}
			if model.Contains(summary.Roots, id) {
				pos.X += dx
				pos.Y += dy
			}
			state.Positions[strings.Join(bits, "/")] = pos
		}
	}
	return []byte(text), nil
}

func childListPath(doc *model.Document, path []string, parent string) ([]string, error) {
	var ancestry []string
	for id := parent; id != ""; id = scene.ParentOf(doc, id) {
		if model.Contains(ancestry, id) {
			return nil, fmt.Errorf("cyclic ancestry")
		}
		ancestry = append(ancestry, id)
	}
	partPath := append([]string{}, path...)
	for i := len(ancestry) - 1; i >= 0; i-- {
		partPath = append(partPath, "parts", "@"+ancestry[i])
	}
	partPath = append(partPath, "parts")

	return partPath, nil
}
