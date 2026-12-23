package editing

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/layout"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/provider"
	"github.com/NexusFox88/iso-topology/internal/scene"
	"github.com/NexusFox88/iso-topology/yamledit"
)

// Component is a snapshot, never a live reference to another project.
type Component struct {
	Version     int                  `json:"version"`
	Group       *model.CompositePart `json:"group"`
	Connections []*model.Connector   `json:"connections"`
	Inputs      []string             `json:"inputs"`
	Outputs     []string             `json:"outputs"`
	Assets      map[string]string    `json:"assets,omitempty"`
}

func ExportComponent(src []byte, id string) (Component, error) {
	var c Component
	doc, err := input.ParseYAML(src)
	if err != nil {
		return c, err
	}
	summary, err := describeClone(doc, []string{id})
	if err != nil {
		return c, err
	}
	raw, err := input.ParseAuthoredYAML(src)
	if err != nil {
		return c, err
	}
	group := scene.FindPart(raw, id)
	if group == nil || len(group.Parts) == 0 {
		return c, fmt.Errorf("select a group with children")
	}
	for _, notes := range [][]*model.Annotation{raw.Annotations, raw.Scene().Annotations} {
		for _, n := range notes {
			if summary.IDs[n.Anchor] != "" {
				return c, fmt.Errorf("component: detach scene annotations before export")
			}
		}
	}
	c = Component{Version: 1, Group: group, Assets: map[string]string{}}
	group.Offset, group.Position, group.Place = nil, nil, nil
	for _, i := range summary.Internal {
		e := raw.Scene().Connectors[i]
		if len(e.Waypoints)+len(e.Waypoints3D)+len(e.PlanWaypoints) > 0 || e.Bend != nil {
			return Component{}, fmt.Errorf("component: remove scene-specific bends on connection %d", i)
		}
		c.Connections = append(c.Connections, e)
	}
	for _, i := range summary.External {
		e := raw.Scene().Connectors[i]
		if summary.IDs[model.EdgeEndpointBase(e.From)] != "" {
			c.Outputs = append(c.Outputs, e.From)
		} else {
			c.Inputs = append(c.Inputs, e.To)
		}
	}
	scene.WalkPartTree([]*model.CompositePart{group}, func(p *model.CompositePart) {
		if doc.Canvas != nil && strings.HasPrefix(p.Icon, "cloud://") {
			c.Assets[p.Icon] = doc.Canvas.ServiceAssets[p.Icon]
		}
	})
	if err = c.validate(); err != nil {
		return Component{}, err
	}
	return c, nil
}

func (c Component) validate() error {
	if c.Version != 1 || c.Group == nil || len(c.Group.Parts) == 0 {
		return fmt.Errorf("expected a v1 group component")
	}
	ids := map[string]bool{}
	var bad error
	scene.WalkPartTree([]*model.CompositePart{c.Group}, func(p *model.CompositePart) {
		if !isCleanID(p.ID) || ids[p.ID] {
			bad = fmt.Errorf("component: invalid or repeated ID %q", p.ID)
		}
		ids[p.ID] = true
		if p.Appearance != nil || p.Icon != "" && !strings.HasPrefix(p.Icon, "cloud://") && !strings.HasPrefix(p.Icon, "iso://") && provider.ValidateEmbedded(p.Icon) != nil {
			bad = fmt.Errorf("component: use portable icons for %s", p.ID)
		}
		if strings.HasPrefix(p.Icon, "cloud://") && c.Assets[p.Icon] == "" {
			bad = fmt.Errorf("component: missing asset %s", p.Icon)
		}
	})
	if bad != nil {
		return bad
	}
	for ref, raw := range c.Assets {
		if !strings.HasPrefix(ref, "cloud://") || provider.ValidateEmbedded(raw) != nil {
			return fmt.Errorf("component: invalid resource %s", ref)
		}
	}
	for _, e := range c.Connections {
		if e == nil || !ids[model.EdgeEndpointBase(e.From)] || !ids[model.EdgeEndpointBase(e.To)] || len(e.Waypoints)+len(e.Waypoints3D)+len(e.PlanWaypoints) > 0 || e.Bend != nil {
			return fmt.Errorf("component: expected internal connections without scene-specific bends")
		}
	}
	for _, refs := range [][]string{c.Inputs, c.Outputs} {
		for _, ref := range refs {
			if !ids[model.EdgeEndpointBase(ref)] {
				return fmt.Errorf("component: unknown port %q", ref)
			}
		}
	}
	return nil
}

func InsertComponent(src, encoded []byte, label string) ([]byte, map[string]string, error) {
	var c Component
	if err := json.Unmarshal(encoded, &c); err != nil {
		return src, nil, err
	}
	if err := c.validate(); err != nil {
		return src, nil, err
	}
	doc, err := input.ParseYAML(src)
	if err != nil {
		return src, nil, err
	}
	if len(doc.Nodes) != 1 || doc.Scene() == nil || doc.Scene().Shape != "composite" {
		return src, nil, fmt.Errorf("insert into one composite scene")
	}
	var name string
	for key := range doc.Nodes {
		name = key
	}
	state := layout.CaptureLayoutState(layout.ResolvedLayout(doc.Scene(), doc.Canvas))
	right := 0.
	for _, p := range state.Positions {
		right = math.Max(right, p.X+p.W)
	}
	if right > model.MaxGeomDim-100 {
		return src, nil, fmt.Errorf("no space for component")
	}
	group := []*model.CompositePart{c.Group}
	incoming := map[string]bool{}
	scene.WalkPartTree(group, func(p *model.CompositePart) { incoming[p.ID] = true })
	ids := instanceIDs(reservedPartIDs(doc), incoming, 1)
	if err := remapInstance(group, c.Connections, ids); err != nil {
		return src, nil, err
	}
	c.Group.Place, c.Group.Position = nil, nil
	c.Group.Offset = &model.WorldPoint{WX: right + 100}
	if label != "" {
		c.Group.Label = label
	}
	text, err := yamledit.AppendItems(string(src), []string{"nodes", name, "parts"}, group)
	if err != nil {
		return src, nil, err
	}
	if len(c.Connections) > 0 {
		text, err = yamledit.AppendItems(text, []string{"nodes", name, "connectors"}, c.Connections)
		if err != nil {
			return src, nil, err
		}
	}
	if len(c.Assets) > 0 {
		assets := c.Assets
		if doc.Canvas != nil {
			for ref, raw := range doc.Canvas.ServiceAssets {
				if a, ok := assets[ref]; ok && a != raw {
					return src, nil, fmt.Errorf("conflicting resource %s", ref)
				}
				assets[ref] = raw
			}
		}
		merged, e := embedServices("yaml", []byte(text), assets)
		if e != nil {
			return src, nil, e
		}
		text = string(merged)
	}
	final, err := input.ParseYAML([]byte(text))
	if err != nil {
		return src, nil, err
	}
	for _, issue := range diagnostics.Validate(final) {
		if issue.Severity == model.SeverityError {
			return src, nil, fmt.Errorf("component %s: %s", issue.Path, issue.Message)
		}
	}
	return []byte(text), ids, nil
}

// Allocate one suffix for a whole instance. Components always receive a
// suffix. A template on a fresh canvas keeps the IDs from its guide.
func instanceIDs(used, incoming map[string]bool, first int) map[string]string {
	ids := map[string]string{}
	for i := first; ; i++ {
		collision := false
		for id := range incoming {
			next := id
			if i > 0 {
				next = fmt.Sprintf("%s-%d", id, i)
			}
			if used[next] {
				collision = true
				break
			}
			ids[id] = next
		}
		if !collision {
			return ids
		}
	}
}

func remapInstance(group []*model.CompositePart, edges []*model.Connector, ids map[string]string) error {
	var err error
	scene.WalkPartTree(group, func(p *model.CompositePart) {
		p.ID = ids[p.ID]
		if p.Place != nil {
			for _, r := range placementRefs(p.Place) {
				if *r != "" {
					if ids[*r] == "" {
						err = fmt.Errorf("external placement %s", *r)
						return
					}
					*r = ids[*r]
				}
			}
		}
	})
	if err != nil {
		return err
	}
	for _, e := range edges {
		e.From, e.To = cloneRef(e.From, ids), cloneRef(e.To, ids)
	}
	return nil
}
