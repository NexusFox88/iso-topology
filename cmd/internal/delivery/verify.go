// Package delivery binds the authored graph, rendered scene and saved project
// to one revision. Only explicitly requested deliveries use this contract.
package delivery

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	isotopo "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/catalog"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/routing"
)

// CheckSavedWidth prevents a retry from claiming success by fitting a larger
// display. Changing the target remains available as an explicit reflow.
func CheckSavedWidth(opts isotopo.DesignOptions, r isotopo.DesignResult) error {
	prev := opts.Previous
	if prev == nil || prev.Presentation != "reading-v3" || len(prev.Positions) == 0 || prev.DisplayWidth == 0 || opts.Reflow || r.State.DisplayWidth <= prev.DisplayWidth {
		return nil
	}
	d := r.Report.Display
	if d == nil || len(d.Targets) == 0 || d.Targets[0].MinimumEmPX*prev.DisplayWidth < 12*r.State.DisplayWidth {
		return fmt.Errorf("blocked: type would be below 12 px at the saved %.0f px width. Keep the existing target and save a separate draft", prev.DisplayWidth)
	}
	return nil
}

type Node struct {
	ID     string `json:"id"`
	Parent string `json:"parent,omitempty"`
	Label  string `json:"label,omitempty"`
	Shape  string `json:"shape"`
	Icon   string `json:"icon,omitempty"`
}
type Edge struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label,omitempty"`
	Arrow string `json:"arrow,omitempty"`
}
type Graph struct {
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
}

func Inventory(doc *isotopo.Document) Graph {
	var g Graph
	var walk func([]*model.CompositePart, string)
	walk = func(parts []*model.CompositePart, parent string) {
		for _, p := range parts {
			g.Nodes = append(g.Nodes, Node{p.ID, parent, p.Label, p.Shape, p.Icon})
			walk(p.Parts, p.ID)
		}
	}
	n := doc.Scene()
	walk(n.Parts, "")
	for _, c := range n.Connectors {
		g.Edges = append(g.Edges, Edge{c.From, c.To, c.Label, c.Arrow})
	}
	return g
}

// Compare multiplicity as well as identity. Iteration order follows the input,
// including duplicate records and the original endpoint suffixes.
func difference[T comparable](kind string, want, got []T) []error {
	counts := map[T]int{}
	for _, x := range got {
		counts[x]++
	}
	var issues []error
	for index, x := range want {
		if counts[x] == 0 {
			issues = append(issues, fmt.Errorf("missing expected %s[%d] %+v", kind, index, x))
		} else {
			counts[x]--
		}
	}
	for i := len(got) - 1; i >= 0; i-- {
		x := got[i]
		if counts[x] > 0 {
			counts[x]--
			issues = append(issues, fmt.Errorf("unexpected %s[%d] %+v", kind, i, x))
		}
	}
	return issues
}

func CheckInput(doc *isotopo.Document, expected []byte) error {
	if doc == nil || doc.Scene() == nil {
		return errors.New("missing scene")
	}
	var issues []error
	for _, issue := range isotopo.Validate(doc) {
		msg := issue.Message
		if issue.Severity != "error" && !strings.Contains(msg, "unknown anchor") {
			continue
		}
		switch {
		case strings.Contains(msg, "unknown part id"):
			ids := make([]string, 0, len(doc.Scene().Parts))
			for _, p := range doc.Scene().Parts {
				ids = append(ids, p.ID)
				if model.IsContainerShape(p.Shape) {
					for _, c := range p.Parts {
						ids = append(ids, c.ID)
					}
				}
			}
			msg += ". Available targets: " + strings.Join(ids, ", ") + ". Use group for nested services."
		case strings.Contains(msg, "unknown anchor"):
			msg += ". Use the bare child ID inside a group. Dots select anchors."
		case strings.Contains(msg, "unknown built-in icon"):
			if _, rest, found := strings.Cut(msg, "\""); found {
				uri, _, _ := strings.Cut(rest, "\"")
				match := catalog.MatchIcon(uri)
				if len(match.Values) > 0 {
					msg += ". Check " + strings.Join(match.Values, " or ")
				} else {
					msg += ". " + match.Hint
				}
			}
		case strings.Contains(msg, "unknown shape"):
			msg += ". Use rectangle for a service, cylinder for storage, or group for children."
		}
		issues = append(issues, fmt.Errorf("%s: %s", issue.Path, msg))
	}
	graph := Inventory(doc)
	for _, n := range graph.Nodes {
		if n.Parent != "" {
			continue
		}
		for _, child := range graph.Nodes {
			if child.Parent == n.ID && n.ID != "" && !model.IsContainerShape(n.Shape) {
				issues = append(issues, fmt.Errorf("part %q: use shape group or boundary to display children, refer to %q by ID", n.ID, child.ID))
				break
			}
		}
	}
	if expected != nil {
		var want Graph
		decoder := json.NewDecoder(strings.NewReader(string(expected)))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&want); err != nil {
			return fmt.Errorf("expected graph: %w", err)
		}
		if decoder.Decode(new(any)) != io.EOF || len(want.Nodes) == 0 {
			return errors.New("expected a single graph with nodes and edges")
		}
		issues = append(issues, difference("node", want.Nodes, graph.Nodes)...)
		issues = append(issues, difference("edge", want.Edges, graph.Edges)...)
	}
	return errors.Join(issues...)
}

// CheckScene compares the submitted primitives to the source graph. Structural
// verification and display-width checks do not certify raster pixel visibility.
func CheckScene(graph Graph, r isotopo.DesignResult) error {
	var issues []error
	for _, issue := range r.Issues {
		if issue.Severity == "error" || strings.Contains(issue.Message, "unknown key") {
			issues = append(issues, fmt.Errorf("%s: %s", issue.Path, issue.Message))
		}
	}
	for _, def := range r.Report.Defects {
		// An authored port or a small project can use the conventional
		// renderer. Resolve concave-mask uncertainty conservatively without
		// changing that renderer, its routes, or its diagnostic output.
		if def.Kind == "iso-route-clearance-unresolved" && def.Severity == "warning" && def.Message == routing.ConcaveCoverage && len(r.Scene.Routes) == len(graph.Edges) && len(graph.Edges) >= 2 {
			full := routing.ObserveFullStrokes(r.Scene.Routes, len(graph.Nodes))
			if full.Status == "complete" && len(full.Conflicts) == 0 {
				continue
			}
		}
		if def.Severity == "error" || strings.HasPrefix(def.Kind, "iso-route-clearance") || def.Kind == "group-caption-route" {
			issues = append(issues, fmt.Errorf("%s: %s", def.Location, def.Message))
		}
	}
	if d := r.Report.Display; d == nil || d.Status != "complete" || len(d.Targets) == 0 || d.Targets[0].BelowReference > 0 {
		issues = append(issues, errors.New("type below 12 px or unmeasured; increase the intended width or split the diagram"))
	}
	m := r.Report.Readability
	if m.Tunnels+m.Overlaps+m.Occlusions+m.BodyOcclusions > 0 {
		issues = append(issues, errors.New("unresolved overlaps or hidden routes; preview a reflow"))
	}
	seen := map[string]int{}
	paths := map[int][2]string{}
	var pendingPart string
	hidden := []bool{false}
	dec := xml.NewDecoder(strings.NewReader(r.Scene.SVG))
	for {
		token, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("invalid SVG: %w", err)
		}
		if _, end := token.(xml.EndElement); end {
			hidden = hidden[:len(hidden)-1]
		}
		element, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		hidden = append(hidden, hidden[len(hidden)-1] || hiddenPaint(element))
		// A group emits an extra text-only part for its title.
		if pendingPart != "" {
			title := false
			for _, a := range element.Attr {
				if a.Name.Local == "data-face" && a.Value == "iso-text" {
					title = true
				}
			}
			if !title {
				seen[pendingPart]++
			}
			pendingPart = ""
		}
		screenLabel := false
		var from, to, idx, d string
		for _, a := range element.Attr {
			switch a.Name.Local {
			case "data-screen-label":
				screenLabel = a.Value == "1"
			case "data-part-id":
				if element.Name.Local == "g" {
					pendingPart = a.Value
				}
			case "data-from":
				from = a.Value
			case "data-to":
				to = a.Value
			case "data-connector":
				idx = a.Value
			case "d":
				d = a.Value
			}
		}
		// A screen-facing caption repeats its owner's ID for hit testing.
		if screenLabel && element.Name.Local == "g" {
			pendingPart = ""
		}
		if element.Name.Local == "path" && idx != "" {
			if hidden[len(hidden)-1] {
				return fmt.Errorf("invisible_edge connectors[%s]: hidden stroke or ancestor", idx)
			}
			i, err := strconv.Atoi(idx)
			_, exist := paths[i]
			if err != nil || exist || d == "" || i < 0 || i >= len(graph.Edges) {
				return fmt.Errorf("bad SVG path index %q", idx)
			}
			paths[i] = [2]string{from, to}
		}
	}
	for _, n := range graph.Nodes {
		if seen[n.ID] != 1 {
			issues = append(issues, fmt.Errorf("part %q: expected one rendered body, got %d", n.ID, seen[n.ID]))
		}
		delete(seen, n.ID)
	}
	var extra []string
	for k := range seen {
		extra = append(extra, k)
	}
	if len(extra) > 0 {
		sort.Strings(extra)
		issues = append(issues, fmt.Errorf("unexpected SVG parts %v", extra))
	}
	checked := map[int]bool{}
	for _, route := range r.Scene.Routes {
		i := route.Index
		if i < 0 || i >= len(graph.Edges) || checked[i] {
			return fmt.Errorf("unexpected route %d", i)
		}
		edge, d := graph.Edges[i], route.Drawing
		pair := [2]string{model.ConnectorTarget(edge.From), model.ConnectorTarget(edge.To)}
		if paths[i] != pair || route.From != pair[0] || route.To != pair[1] || d == nil || len(d.Points) < 2 || edge.Arrow == "triangle" && len(d.Arrow) != 3 {
			issues = append(issues, fmt.Errorf("connector[%d] %s → %s: missing path, arrow or wrong endpoints", i, edge.From, edge.To))
		} else if edge.Label != "" && (d.Label == nil || d.Label.Text != edge.Label) {
			issues = append(issues, fmt.Errorf("connector[%d]: missing label %q", i, edge.Label))
		}
		checked[i] = true
	}
	for i, e := range graph.Edges {
		if !checked[i] {
			issues = append(issues, fmt.Errorf("connector[%d] %s → %s missing from scene", i, e.From, e.To))
		}
	}
	return errors.Join(issues...)
}

// Inspect the emitted SVG attributes, including invisible ancestor groups.
// Geometric occlusion is measured separately by the route report.
func hiddenPaint(el xml.StartElement) bool {
	hides := func(k, v string) bool {
		v = strings.ToLower(strings.TrimSpace(v))
		switch strings.TrimSpace(k) {
		case "display":
			return v == "none"
		case "visibility":
			return v == "hidden" || v == "collapse"
		case "opacity", "stroke-width", "stroke-opacity":
			n, e := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSuffix(v, "%"), "px"), 64)
			return e == nil && n <= 0
		case "stroke":
			return el.Name.Local == "path" && (v == "none" || v == "transparent")
		}
		return false
	}
	for _, a := range el.Attr {
		if hides(a.Name.Local, a.Value) {
			return true
		}
		if a.Name.Local == "style" {
			for _, decl := range strings.Split(a.Value, ";") {
				k, v, _ := strings.Cut(decl, ":")
				if hides(k, v) {
					return true
				}
			}
		}
	}
	return false
}
