// Package review compares two saved design projects without editing either one.
package review

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"net/url"
	"reflect"
	"slices"
	"strings"

	iso "github.com/NexusFox88/iso-topology"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/scene"
)

// Report keeps observed differences separate from diagnostic context. A
// preserved connection may have a different appearance or a different path.
type Report struct {
	Nodes         Nodes       `json:"nodes"`
	Connections   Connections `json:"connections"`
	Routes        Routes      `json:"routes"`
	ProjectFields []string    `json:"project_fields,omitempty"`
	Before        Diagnostics `json:"before"`
	After         Diagnostics `json:"after"`
}

type Diagnostics struct {
	Issues  []iso.Issue        `json:"issues,omitempty"`
	Defects []iso.ReportDefect `json:"defects,omitempty"`
}

type Nodes struct {
	Added   []string     `json:"added,omitempty"`
	Removed []string     `json:"removed,omitempty"`
	Moved   []Move       `json:"moved,omitempty"`
	Changed []NodeChange `json:"changed,omitempty"`
}

type Move struct {
	ID     string     `json:"id"`
	Before [3]float64 `json:"before"`
	After  [3]float64 `json:"after"`
}

type NodeChange struct {
	ID     string   `json:"id"`
	Fields []string `json:"fields"`
}

type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type EdgeChange struct {
	Edge
	Fields []string `json:"fields"`
}

type Connections struct {
	Added     []Edge       `json:"added,omitempty"`
	Removed   []Edge       `json:"removed,omitempty"`
	Preserved int          `json:"preserved"`
	Changed   []EdgeChange `json:"changed,omitempty"`
}

type snapshot struct {
	format      string
	doc         *iso.Document
	state       iso.LayoutState
	parts       map[string]*iso.CompositePart
	edges       map[Edge][]int
	routes      map[int]iso.ConnectorRoute
	diagnostics Diagnostics
	purpose     string
	width       float64
}

// Compare replays each project in isolation, as "design project.isotopo.json"
// would. The accepted layout is evidence, never replaced by the replay result.
func Compare(ctx context.Context, before, after []byte) (Report, error) {
	a, b, err := readPair(ctx, before, after)
	if err != nil {
		return Report{}, err
	}
	return compareSnapshots(a, b), nil
}

func readPair(ctx context.Context, before, after []byte) (snapshot, snapshot, error) {
	a, err := read(ctx, before)
	if err != nil {
		return snapshot{}, snapshot{}, fmt.Errorf("before: %w", err)
	}
	// Identical files need only one replay. Still check coverage and
	// parallel edge ambiguity, even for an otherwise empty diff.
	b := a
	if !bytes.Equal(before, after) {
		b, err = read(ctx, after)
		if err != nil {
			return snapshot{}, snapshot{}, fmt.Errorf("after: %w", err)
		}
	}
	return a, b, nil
}

func compareSnapshots(a, b snapshot) Report {
	r := Report{Before: a.diagnostics, After: b.diagnostics}
	r.ProjectFields = fields(a.doc, b.doc, "nodes")
	for _, key := range fields(a.doc.Scene(), b.doc.Scene(), "parts", "connectors") {
		r.ProjectFields = append(r.ProjectFields, "scene."+key)
	}
	for _, key := range fields(&a.state, &b.state, "positions") {
		r.ProjectFields = append(r.ProjectFields, "layout_state."+key)
	}
	r.compareNodes(a, b)
	r.compareEdges(a, b)
	return r
}

func read(ctx context.Context, data []byte) (snapshot, error) {
	return replay(ctx, data, nil)
}

func replay(ctx context.Context, data []byte, drawing *iso.DesignResult) (snapshot, error) {
	if err := ctx.Err(); err != nil {
		return snapshot{}, err
	}
	p, err := iso.ParseDesignProject(data)
	if err != nil {
		return snapshot{}, err
	}
	doc, err := iso.LoadInput(ctx, p.Format, []byte(p.Source), iso.LayoutDagre)
	if err != nil {
		return snapshot{}, err
	}
	if len(doc.Nodes) != 1 || doc.Scene() == nil || doc.Scene().Shape != "composite" {
		return snapshot{}, fmt.Errorf("review requires one composite scene")
	}
	result, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &p.State})
	if err != nil {
		return snapshot{}, err
	}
	if drawing != nil {
		*drawing = result
	}
	return observe(ctx, p, doc, result)
}

func observe(ctx context.Context, p iso.DesignProject, doc *iso.Document, result iso.DesignResult) (snapshot, error) {
	if len(result.Scene.Errors) > 0 {
		return snapshot{}, fmt.Errorf("render: %s", result.Scene.Errors[0].Message)
	}
	if err := ctx.Err(); err != nil {
		return snapshot{}, err
	}
	s := snapshot{
		doc: doc, state: p.State, format: p.Format,
		purpose: result.State.Purpose, width: result.State.DisplayWidth,
		parts:  make(map[string]*iso.CompositePart),
		edges:  make(map[Edge][]int),
		routes: make(map[int]iso.ConnectorRoute),
	}
	s.indexScene()
	for _, route := range result.Scene.Routes {
		s.routes[route.Index] = route
	}
	s.diagnostics = Diagnostics{Issues: result.Issues, Defects: result.Report.Defects}
	if p.Format != "d2" {
		s.diagnostics.Issues = append(s.diagnostics.Issues, iso.UnknownKeyIssues([]byte(p.Source))...)
	}
	return s, nil
}

// DesignScene validates that part IDs are unique across the scene. Path
// segments follow the layout state convention, including escaped slashes.
func (s *snapshot) indexScene() {
	root := s.doc.Scene()
	parents := make(map[*iso.CompositePart]string)
	paths := make(map[string]string)
	scene.WalkPartTree(root.Parts, func(part *iso.CompositePart) {
		key := parents[part] + url.PathEscape(part.ID)
		s.parts[key] = part
		paths[part.ID] = key
		for _, child := range part.Parts {
			parents[child] = key + "/"
		}
	})
	endpoint := func(ref string) string {
		id, port, _ := model.SplitConnectorRef(ref)
		// A literal ID can itself contain a tilde. Only fall back to
		// stripping a stack instance suffix when no exact ID exists.
		if path, ok := paths[id]; ok {
			id = path
		} else if base := model.EdgeEndpointBase(ref); paths[base] != "" {
			id = paths[base] + strings.TrimPrefix(id, base)
		}
		return model.ConnectorRef(id, port)
	}
	for i, c := range root.Connectors {
		k := Edge{endpoint(c.From), endpoint(c.To)}
		s.edges[k] = append(s.edges[k], i)
	}
}

// Report field names only. In particular, never dump embedded logos, meshes
// or entire source strings into a CI log. Children have their own identities.
func fields[T any](a, b *T, exclude ...string) []string {
	x, y := reflect.ValueOf(a).Elem(), reflect.ValueOf(b).Elem()
	var changed []string
	for i := 0; i < x.NumField(); i++ {
		field := x.Type().Field(i)
		key, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if !field.IsExported() || key == "" || key == "-" || slices.Contains(exclude, key) {
			continue
		}
		if !reflect.DeepEqual(x.Field(i).Interface(), y.Field(i).Interface()) {
			changed = append(changed, key)
		}
	}
	return changed
}

func (r *Report) compareNodes(a, b snapshot) {
	for _, key := range slices.Sorted(maps.Keys(a.parts)) {
		if b.parts[key] == nil {
			r.Nodes.Removed = append(r.Nodes.Removed, key)
			continue
		}
		changed := fields(a.parts[key], b.parts[key], "parts")
		x, hasX := a.state.Positions[key]
		y, hasY := b.state.Positions[key]
		if hasX != hasY {
			changed = append(changed, "saved_position")
		} else if hasX {
			from, to := [3]float64{x.X, x.Y, x.Z}, [3]float64{y.X, y.Y, y.Z}
			if from != to {
				r.Nodes.Moved = append(r.Nodes.Moved, Move{key, from, to})
			}
			for _, field := range fields(&x, &y, "x", "y", "z") {
				changed = append(changed, "saved_"+field)
			}
		}
		if len(changed) > 0 {
			r.Nodes.Changed = append(r.Nodes.Changed, NodeChange{key, changed})
		}
	}
	for _, key := range slices.Sorted(maps.Keys(b.parts)) {
		if a.parts[key] == nil {
			r.Nodes.Added = append(r.Nodes.Added, key)
		}
	}
}

func (r *Report) compareEdges(a, b snapshot) {
	all := maps.Clone(a.edges)
	maps.Copy(all, b.edges)
	keys := slices.SortedFunc(maps.Keys(all), func(x, y Edge) int {
		if x.From != y.From {
			return strings.Compare(x.From, y.From)
		}
		return strings.Compare(x.To, y.To)
	})
	for _, key := range keys {
		x, y := a.edges[key], b.edges[key]
		for i := len(x); i < len(y); i++ {
			r.Connections.Added = append(r.Connections.Added, key)
		}
		for i := len(y); i < len(x); i++ {
			r.Connections.Removed = append(r.Connections.Removed, key)
		}
		n := min(len(x), len(y))
		if n == 0 {
			continue
		}
		r.Connections.Preserved += n
		// An index is local to one render. Never pair parallel edges by order.
		if len(x) != 1 || len(y) != 1 {
			r.Routes.Unverified = append(r.Routes.Unverified, Unverified{key, n, "ambiguous parallel connections"})
			continue
		}
		old, newEdge := a.doc.Scene().Connectors[x[0]], b.doc.Scene().Connectors[y[0]]
		if changed := fields(old, newEdge, "from", "to"); len(changed) > 0 {
			r.Connections.Changed = append(r.Connections.Changed, EdgeChange{key, changed})
		}
		if a.width != b.width || a.purpose != b.purpose {
			r.Routes.Unverified = append(r.Routes.Unverified, Unverified{key, 1, "different design purposes or display widths"})
			continue
		}
		r.Routes.compare(key, a.routes[x[0]], b.routes[y[0]])
	}
}
