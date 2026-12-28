// Package handoff produces a matched pair of views from one saved project.
package handoff

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/engine"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/render"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

type Edge struct {
	Index int    `json:"index"`
	From  string `json:"from"`
	To    string `json:"to"`
}
type Inventory struct {
	Nodes  []string          `json:"nodes"`
	Labels map[string]string `json:"labels"`
	Edges  []Edge            `json:"connections"`
}
type View struct {
	Inventory
	Defects []iso.ReportDefect `json:"defects"`
}
type Manifest struct {
	Audiences map[string]AudienceView `json:"audiences,omitempty"`
	Schema    int                     `json:"schema"`
	Tool      string                  `json:"isotopo"`
	Input     string                  `json:"input_sha256"`
	Files     map[string]string       `json:"sha256"`
	Views     map[string]View         `json:"views"`
	Issues    []iso.Issue             `json:"issues"`
	Path      []int                   `json:"highlight,omitempty"`
	Note      string                  `json:"note,omitempty"`
}

type Bundle struct {
	Manifest Manifest
	Files    map[string][]byte
}

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }
func (b *Bundle) Seal() error {
	b.Manifest.Files = map[string]string{}
	for name, data := range b.Files {
		if name != "manifest.json" {
			b.Manifest.Files[name] = digest(data)
		}
	}
	data, err := json.MarshalIndent(b.Manifest, "", "  ")
	if err == nil {
		b.Files["manifest.json"] = append(data, '\n')
	}
	return err
}
func inventory(doc *iso.Document) Inventory {
	root := doc.Scene()
	a := Inventory{Labels: map[string]string{}, Nodes: []string{}, Edges: []Edge{}}
	scene.WalkPartTree(root.Parts, func(p *model.CompositePart) {
		if p.ID != "" {
			a.Nodes = append(a.Nodes, p.ID)
			if p.Label != "" {
				a.Labels[p.ID] = p.Label
			}
		}
	})
	slices.Sort(a.Nodes)
	for i, c := range root.Connectors {
		a.Edges = append(a.Edges, Edge{i, c.From, c.To})
	}
	return a
}

// Check the submitted routes against authored endpoints, including port names.
// A missing route cannot be inferred from a visually similar connector.
func checkRoutes(mode string, doc *iso.Document, s render.SceneResult, want Inventory) error {
	got := inventory(doc)
	if !slices.Equal(want.Nodes, got.Nodes) || !slices.Equal(want.Edges, got.Edges) {
		return fmt.Errorf("%s: topology changed", mode)
	}
	actual := make(map[int]Edge)
	if mode == "top" {
		_, _, paths := render.BuildPlanModel(doc.Scene(), doc.Theme, doc.Canvas)
		for _, p := range paths {
			if p.C != nil && len(p.Pts) >= 2 {
				actual[p.Ci] = Edge{p.Ci, p.C.From, p.C.To}
			}
		}
	} else {
		for _, p := range s.Routes {
			if d := p.Drawing; d != nil {
				actual[p.Index] = Edge{p.Index, d.SourceRef, d.TargetRef}
			}
		}
	}
	for _, e := range want.Edges {
		if actual[e.Index] != e {
			return fmt.Errorf("%s: cannot verify edge %d (%s → %s)", mode, e.Index, e.From, e.To)
		}
	}
	if len(actual) != len(want.Edges) {
		return fmt.Errorf("%s: unexpected route", mode)
	}
	return nil
}

type Options struct {
	Views     []byte
	Version   string
	Note      string
	Selection Selection
}

func Build(ctx context.Context, data []byte, opts Options) (*Bundle, error) {
	p, err := iso.ParseDesignProject(data)
	if err != nil {
		return nil, err
	}
	if len(opts.Note) > 2048 {
		return nil, fmt.Errorf("keep the handoff note under 2048 bytes")
	}
	portable, err := editing.PortableServiceSource(p.Format, []byte(p.Source))
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(portable, []byte(p.Source)) {
		return nil, fmt.Errorf("embed cloud icons first by exporting a project from Studio")
	}
	doc, err := iso.LoadInput(ctx, p.Format, portable, iso.LayoutDagre)
	if err != nil {
		return nil, err
	}
	if len(doc.Nodes) != 1 || doc.Scene() == nil || doc.Scene().Shape != "composite" {
		return nil, fmt.Errorf("expected a single composite scene")
	}
	want := inventory(doc)
	path, err := want.Resolve(opts.Selection)
	if err != nil {
		return nil, err
	}
	edges := map[int]bool{}
	nodes := map[string]bool{}
	for _, i := range path {
		edges[i] = true
		e := want.Edges[i]
		for _, ref := range []string{e.From, e.To} {
			nodes[model.ConnectorTarget(ref)] = true
			nodes[model.EdgeEndpointBase(ref)] = true
		}
	}
	drawing, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &p.State})
	if err != nil {
		return nil, err
	}
	b := &Bundle{Files: map[string][]byte{"project.isotopo.json": data}, Manifest: Manifest{
		Schema: 1, Tool: opts.Version, Input: digest(data), Views: map[string]View{}, Issues: drawing.Issues, Note: strings.TrimSpace(opts.Note), Path: path,
	}}
	for _, mode := range []string{"top", "iso"} {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		s, report := engine.PreviewDesignWithReport(drawing, mode)
		if len(s.Errors) > 0 || s.SVG == "" {
			return nil, fmt.Errorf("%s view failed: %v", mode, s.Errors)
		}
		view := editing.DesignViewDocument(drawing, mode)
		if err := checkRoutes(mode, view, s, want); err != nil {
			return nil, err
		}
		b.Manifest.Views[mode] = View{Inventory: want, Defects: report.Defects}
		b.Files[mode+".svg"] = []byte(s.SVG)
		if len(path) > 0 {
			svg := s.SVG
			if mode == "top" {
				svg = render.ReviewPlan(view)
			}
			focused, err := render.FocusSVG(svg, s, nodes, edges)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", mode, err)
			}
			b.Files[mode+"-focus.svg"] = []byte(focused)
		}
	}
	if err := b.locator(editing.DesignViewDocument(drawing, "iso"), nodes, edges); err != nil {
		return nil, err
	}
	b.Files["README.txt"] = []byte(b.Manifest.summary())
	if b.Files["views.html"] != nil {
		b.Files["README.txt"] = append(b.Files["README.txt"], []byte("\nOpen views.html offline. Select an object, then press the left or right arrow to follow it.\n")...)
	}
	if opts.Views != nil {
		if err := b.audiences(ctx, p, opts.Views); err != nil {
			return nil, err
		}
		b.Files["README.txt"] = append(b.Files["README.txt"], []byte("\nAudience views are generated from views.yaml. The full project and original drawings are included. Share individual SVGs separately if appropriate.\n")...)
	}
	return b, b.Seal()
}

func (m Manifest) summary() string {
	var s strings.Builder
	fmt.Fprintf(&s, "Architecture handoff · iso-topology %s\n\n", m.Tool)
	if m.Note != "" {
		fmt.Fprintf(&s, "%s\n\n", m.Note)
	}
	s.WriteString("Open top.svg to follow the wiring or iso.svg to see the layout.\nReopen locally with: isotopo studio project.isotopo.json\n\n")
	v := m.Views["top"]
	if len(m.Path) > 0 {
		s.WriteString("Follow the selected route in top-focus.svg or iso-focus.svg.\n")
		for _, i := range m.Path {
			e := v.Edges[i]
			fmt.Fprintf(&s, "  %d  %s → %s\n", i, e.From, e.To)
		}
		s.WriteString("\n")
	}
	fmt.Fprintf(&s, "%d objects, %d connections\n", len(v.Nodes), len(v.Edges))
	for _, e := range v.Edges {
		fmt.Fprintf(&s, "  %d  %s → %s\n", e.Index, e.From, e.To)
	}
	s.WriteString("\nConnections describe the model. Live reachability, permissions and execution order are untested.\n")
	fmt.Fprintf(&s, "Review manifest.json for %d project issue(s), %d top and %d iso finding(s).\n", len(m.Issues), len(v.Defects), len(m.Views["iso"].Defects))
	return s.String()
}
