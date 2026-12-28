package handoff

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/engine"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"gopkg.in/yaml.v3"
)

// AudienceSpec is a selection and presentation overlay. It cannot supply new
// connections. Each projection starts from the same original project bytes.
type AudienceSpec struct {
	Name       string                      `yaml:"name"`
	Title      string                      `yaml:"title"`
	Projection string                      `yaml:"projection"`
	Include    []string                    `yaml:"include"`
	Hide       []string                    `yaml:"hide"`
	Collapse   map[string]string           `yaml:"collapse"`
	Labels     map[string]string           `yaml:"labels"`
	Positions  map[string]model.WorldPoint `yaml:"positions"`
	Styles     map[string]model.Style      `yaml:"styles"`
}

type AudienceView struct {
	View
	Title       string            `json:"title"`
	Projection  string            `json:"projection"`
	Collapse    map[string]string `json:"collapse,omitempty"`
	SourceEdges []int             `json:"source_edges"`
	Hidden      []string          `json:"hidden,omitempty"`
	Issues      []iso.Issue       `json:"issues,omitempty"`
}

var safeViewName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)

func (b *Bundle) audiences(ctx context.Context, p iso.DesignProject, data []byte) error {
	if len(data) > 256<<10 {
		return fmt.Errorf("views file exceeds 256 KiB")
	}
	var spec struct {
		Version int
		Views   []AudienceSpec
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&spec); err != nil {
		return err
	}
	if decoder.Decode(new(any)) != io.EOF || spec.Version != 1 || len(spec.Views) < 1 || len(spec.Views) > 12 {
		return fmt.Errorf("expected one version 1 file with 1–12 named views")
	}
	b.Manifest.Audiences = map[string]AudienceView{}
	for _, v := range spec.Views {
		if err := ctx.Err(); err != nil {
			return err
		}
		if _, ok := b.Manifest.Audiences[v.Name]; ok || !safeViewName.MatchString(v.Name) {
			return fmt.Errorf("use unique lowercase view names with letters, digits and hyphens: %q", v.Name)
		}
		view, svg, err := v.build(ctx, p)
		if err != nil {
			return fmt.Errorf("view %s: %w", v.Name, err)
		}
		b.Manifest.Audiences[v.Name] = view
		b.Files["view-"+v.Name+".svg"] = []byte(svg)
	}
	b.Files["views.yaml"] = data
	return nil
}

func (v AudienceSpec) build(ctx context.Context, p iso.DesignProject) (AudienceView, string, error) {
	view := AudienceView{Title: v.Title, Projection: v.Projection, Collapse: v.Collapse, SourceEdges: []int{}}
	if v.Projection != "iso" && v.Projection != "top" {
		return view, "", fmt.Errorf("choose projection iso or top")
	}
	if strings.TrimSpace(v.Title) == "" {
		view.Title = v.Name
	}
	doc, err := iso.LoadInput(ctx, p.Format, []byte(p.Source), iso.LayoutDagre)
	if err != nil {
		return view, "", err
	}
	if err = v.selectParts(doc, &view); err != nil {
		return view, "", err
	}
	view.Inventory = inventory(doc)
	drawing, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &p.State})
	if err != nil {
		return view, "", err
	}
	view.Issues = drawing.Issues
	scene, report := engine.PreviewDesignWithReport(drawing, v.Projection)
	if len(scene.Errors) > 0 || scene.SVG == "" {
		return view, "", fmt.Errorf("render failed: %v", scene.Errors)
	}
	resolved := editing.DesignViewDocument(drawing, v.Projection)
	if err = checkRoutes(v.Projection, resolved, scene, view.Inventory); err != nil {
		return view, "", err
	}
	view.Defects = report.Defects
	return view, scene.SVG, nil
}

func (v AudienceSpec) selectParts(doc *iso.Document, view *AudienceView) error {
	root := doc.Scene()
	all := map[string]*model.CompositePart{}
	parent := map[string]string{}
	var visit func([]*model.CompositePart, string) error
	visit = func(parts []*model.CompositePart, owner string) error {
		for _, p := range parts {
			if p == nil || p.ID == "" || all[p.ID] != nil {
				return fmt.Errorf("named views need unique, nonempty part IDs")
			}
			all[p.ID], parent[p.ID] = p, owner
			if err := visit(p.Parts, p.ID); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(root.Parts, ""); err != nil {
		return err
	}
	include, hidden := map[string]bool{}, map[string]bool{}
	for _, list := range []struct {
		ids []string
		set map[string]bool
	}{{v.Include, include}, {v.Hide, hidden}} {
		for _, id := range list.ids {
			if all[id] == nil || list.set[id] {
				return fmt.Errorf("unknown or repeated part %q", id)
			}
			list.set[id] = true
		}
	}
	visible := map[string]bool{}
	for id := range all {
		yes := len(include) == 0
		for cur := id; cur != ""; cur = parent[cur] {
			if hidden[cur] {
				yes = false
				break
			}
			yes = yes || include[cur]
		}
		if yes {
			for cur := id; cur != ""; cur = parent[cur] {
				visible[cur] = true
			}
		}
	}
	for id := range include {
		if !visible[id] {
			return fmt.Errorf("included part %q is hidden", id)
		}
	}
	for from, to := range v.Collapse {
		if !visible[from] || !visible[to] || from == to || v.Collapse[to] != "" || len(all[from].Parts) > 0 || parent[from] != parent[to] {
			return fmt.Errorf("collapse %q into a visible sibling that remains in the view", from)
		}
	}
	for id := range v.Collapse {
		delete(visible, id)
	}
	for id := range all {
		if !visible[id] {
			view.Hidden = append(view.Hidden, id)
		}
	}
	slices.Sort(view.Hidden)
	if len(visible) == 0 {
		return fmt.Errorf("empty view")
	}
	for id, text := range v.Labels {
		if !visible[id] {
			return fmt.Errorf("label refers to missing part %q", id)
		}
		all[id].Label = text
	}
	for id, pos := range v.Positions {
		if !visible[id] {
			return fmt.Errorf("position refers to missing part %q", id)
		}
		all[id].Offset = &pos
		all[id].Position = nil
	}
	for id, style := range v.Styles {
		if !visible[id] {
			return fmt.Errorf("style refers to missing part %q", id)
		}
		all[id].Style = iso.MergeStyle(all[id].Style, &style)
	}
	prune := func(parts []*model.CompositePart) []*model.CompositePart {
		return slices.DeleteFunc(parts, func(p *model.CompositePart) bool { return !visible[p.ID] })
	}
	root.Parts = prune(root.Parts)
	for _, p := range all {
		p.Parts = prune(p.Parts)
	}
	// Preserve the association with each original connection, including
	// parallel cables. Never infer a shortcut across an excluded node.
	endpoint := func(ref string) string {
		id := model.EdgeEndpointBase(ref)
		if target := v.Collapse[id]; target != "" {
			_, anchor, _ := model.SplitConnectorRef(ref)
			return model.ConnectorRef(target, anchor)
		}
		if !visible[id] {
			return ""
		}
		return ref
	}
	var kept []*model.Connector
	for i, c := range root.Connectors {
		a, b := endpoint(c.From), endpoint(c.To)
		if a == "" || b == "" {
			continue
		}
		if a != c.From || b != c.To {
			if model.ConnectorTarget(a) == model.ConnectorTarget(b) {
				continue
			}
			c.Bend, c.Waypoints, c.PlanWaypoints, c.Waypoints3D = nil, nil, nil, nil
			c.From, c.To = a, b
		}
		view.SourceEdges = append(view.SourceEdges, i)
		kept = append(kept, c)
	}
	root.Connectors = kept
	drop := func(a *model.Annotation) bool { return a != nil && !visible[model.EdgeEndpointBase(a.Anchor)] }
	doc.Annotations = slices.DeleteFunc(doc.Annotations, drop)
	root.Annotations = slices.DeleteFunc(root.Annotations, drop)
	return nil
}
