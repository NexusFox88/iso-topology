package diagnostics

import (
	"fmt"
	"sort"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
)

// Requirements are independent of layout and inferred appearance. IDs identify
// roles in the brief. Bindings and aliases may resolve to different source IDs.
type RequirementNode struct {
	ID      string   `json:"id" yaml:"id"`
	Label   string   `json:"label,omitempty" yaml:"label,omitempty"`
	Parent  string   `json:"parent,omitempty" yaml:"parent,omitempty"`
	Shape   string   `json:"shape,omitempty" yaml:"shape,omitempty"`
	Aliases []string `json:"aliases,omitempty" yaml:"aliases,omitempty"`
}
type RequirementEdge struct {
	From  string `json:"from" yaml:"from"`
	To    string `json:"to" yaml:"to"`
	Label string `json:"label,omitempty" yaml:"label,omitempty"`
	Kind  string `json:"kind,omitempty" yaml:"kind,omitempty"` // direct, optional, forbid, path, unreachable
	Via   string `json:"via,omitempty" yaml:"via,omitempty"`
	Flow  string `json:"flow,omitempty" yaml:"flow,omitempty"`
}
type Requirements struct {
	Nodes []RequirementNode `json:"nodes" yaml:"nodes"`
	Edges []RequirementEdge `json:"edges" yaml:"edges"`
}
type RequirementFinding struct {
	Code   string `json:"code"`
	Item   string `json:"item"`
	Detail string `json:"detail"`
}
type FlowSummary struct {
	Flow       string     `json:"flow,omitempty"`
	Entries    []string   `json:"entries,omitempty"`
	Reachable  []string   `json:"reachable,omitempty"`
	Terminals  []string   `json:"terminals,omitempty"`
	Cycle      []string   `json:"cycle,omitempty"`
	Components [][]string `json:"components,omitempty"`
}
type RequirementReport struct {
	Flows    []FlowSummary        `json:"flows,omitempty"`
	Required int                  `json:"required"`
	Matched  int                  `json:"matched"`
	Problems []RequirementFinding `json:"problems,omitempty"`
	Notices  []RequirementFinding `json:"notices,omitempty"`
	Bindings map[string]string    `json:"bindings"`
	// -1 denotes an unmet requirement or a non-edge constraint.
	Paths     map[int][]string `json:"paths,omitempty"`
	Instances []int            `json:"instances"`
}

func (r *RequirementReport) problem(code, item, detail string) {
	r.Problems = append(r.Problems, RequirementFinding{code, item, detail})
}

func (q Requirements) Validate() error {
	ids := map[string]RequirementNode{}
	for _, n := range q.Nodes {
		if n.ID == "" || strings.TrimSpace(n.ID) != n.ID {
			return fmt.Errorf("invalid role %q", n.ID)
		}
		if _, ok := ids[n.ID]; ok {
			return fmt.Errorf("duplicate role %q", n.ID)
		}
		ids[n.ID] = n
	}
	if len(ids) == 0 {
		return fmt.Errorf("provide the requested nodes before checking links")
	}
	for _, n := range q.Nodes {
		for p, i := n.Parent, 0; p != ""; i++ {
			if i >= len(ids) {
				return fmt.Errorf("parent cycle at %q", n.ID)
			}
			v, ok := ids[p]
			if !ok {
				return fmt.Errorf("unknown parent %q of %q", p, n.ID)
			}
			p = v.Parent
		}
	}
	for i, e := range q.Edges {
		switch e.Kind {
		case "", "direct", "optional", "forbid", "path", "unreachable":
		default:
			return fmt.Errorf("edge %d: unknown kind %q", i, e.Kind)
		}
		if (e.Kind == "path" || e.Kind == "unreachable") && e.Label != "" {
			return fmt.Errorf("edge %d: path constraints use flow, not label", i)
		}
		if e.Via != "" {
			if _, ok := ids[e.Via]; !ok || e.Kind != "path" || e.Via == e.From || e.Via == e.To {
				return fmt.Errorf("edge %d: via must name an intermediate role of a required path", i)
			}
		}
		for _, ref := range []string{e.From, e.To} {
			if _, ok := ids[model.EdgeEndpointBase(ref)]; !ok {
				return fmt.Errorf("edge %d: unknown role %q", i, ref)
			}
		}
	}
	return nil
}

func matchName(n RequirementNode, label string) bool {
	if n.Label == "" {
		return true
	}
	for _, a := range append([]string{n.Label}, n.Aliases...) {
		if a != "" && strings.EqualFold(strings.Join(strings.Fields(a), " "), strings.Join(strings.Fields(label), " ")) {
			return true
		}
	}
	return false
}

func (r RequirementReport) Resolve(ref string) string {
	id, anchor, _ := model.SplitConnectorRef(ref)
	name := r.Bindings[model.EdgeEndpointBase(ref)]
	if name == "" {
		return ""
	}
	return model.ConnectorRef(name+strings.TrimPrefix(id, model.EdgeEndpointBase(ref)), anchor)
}
func sameEndpoint(want, got string) bool {
	if want == "" {
		return false
	}
	_, _, has := model.SplitConnectorRef(want)
	if has || strings.Contains(want, "~") {
		return want == got
	}
	return model.EdgeEndpointBase(want) == model.EdgeEndpointBase(got)
}

// Bind by stable ID first. Name fallback must be unique inside the bound parent.
// A single source object cannot satisfy two distinct required roles.
func (r *RequirementReport) bind(q Requirements, s *model.Node) {
	type part struct {
		p      *model.CompositePart
		parent string
	}
	var all []part
	var visit func([]*model.CompositePart, string)
	visit = func(ps []*model.CompositePart, parent string) {
		for _, p := range ps {
			all = append(all, part{p, parent})
			visit(p.Parts, p.ID)
		}
	}
	visit(s.Parts, "")
	counts := map[string]int{}
	for _, v := range all {
		counts[v.p.ID]++
	}
	for _, v := range all {
		if counts[v.p.ID] > 1 {
			r.problem("ambiguous_node", v.p.ID, "repeated source ID")
			counts[v.p.ID] = 0
		}
	}
	used := map[string]bool{}
	left := append([]RequirementNode(nil), q.Nodes...)
	for len(left) > 0 {
		next := []RequirementNode{}
		for _, n := range left {
			parent := r.Bindings[n.Parent]
			if n.Parent != "" && parent == "" {
				next = append(next, n)
				continue
			}
			var found []part
			for _, p := range all {
				if p.p.ID == n.ID {
					found = []part{p}
					break
				}
				if p.parent == parent && n.Label != "" && matchName(n, p.p.Label) {
					found = append(found, p)
				}
			}
			if len(found) != 1 {
				code := "missing_node"
				if len(found) > 1 {
					code = "ambiguous_node"
				}
				r.problem(code, n.ID, n.Label)
				continue
			}
			p := found[0]
			switch {
			case used[p.p.ID]:
				r.problem("ambiguous_node", n.ID, p.p.ID)
			case p.parent != parent:
				r.problem("wrong_parent", n.ID, "expected group "+parent)
			case !matchName(n, p.p.Label):
				r.problem("wrong_label", n.ID, n.Label)
			case n.Shape != "" && p.p.Shape != n.Shape:
				r.problem("wrong_shape", n.ID, n.Shape)
			default:
				r.Bindings[n.ID] = p.p.ID
				used[p.p.ID] = true
			}
		}
		if len(next) == len(left) {
			for _, n := range next {
				r.problem("unbound_parent", n.ID, n.Parent)
			}
			break
		}
		left = next
	}
	for _, p := range all {
		if !used[p.p.ID] {
			r.problem("unexpected_node", p.p.ID, p.p.Label)
		}
	}
}

func CheckRequirements(q Requirements, doc *model.Document) RequirementReport {
	r := RequirementReport{Bindings: map[string]string{}}
	if err := q.Validate(); err != nil {
		r.problem("invalid_requirements", "", err.Error())
		return r
	}
	if doc == nil || doc.Scene() == nil {
		r.problem("missing_scene", "", "no diagram")
		return r
	}
	s := doc.Scene()
	r.bind(q, s)
	used := make([]bool, len(s.Connectors))
	order := []int{}
	for i, e := range q.Edges {
		r.Instances = append(r.Instances, -1)
		if e.Kind == "" || e.Kind == "direct" || e.Kind == "optional" {
			order = append(order, i)
		}
	}
	// Specific labels and ports consume their own instance before wildcards.
	score := func(e RequirementEdge) int {
		x := 0
		if e.Kind == "optional" {
			x -= 4
		}
		if e.Label != "" {
			x++
		}
		for _, ref := range []string{e.From, e.To} {
			if _, _, a := model.SplitConnectorRef(ref); a {
				x++
			}
		}
		return x
	}
	sort.SliceStable(order, func(i, j int) bool { return score(q.Edges[order[i]]) > score(q.Edges[order[j]]) })
	// Augment an existing assignment when another port/label requirement
	// has only one eligible instance. A wildcard must never consume it twice.
	owner := map[int]int{}
	var assign func(int, map[int]bool) bool
	assign = func(i int, visited map[int]bool) bool {
		e := q.Edges[i]
		a, b := r.Resolve(e.From), r.Resolve(e.To)
		for j, c := range s.Connectors {
			if visited[j] || !sameEndpoint(a, c.From) || !sameEndpoint(b, c.To) || c.Arrow == "none" || (e.Label != "" && e.Label != c.Label) {
				continue
			}
			visited[j] = true
			if k, taken := owner[j]; taken && !assign(k, visited) {
				continue
			}
			owner[j] = i
			r.Instances[i] = j
			used[j] = true
			return true
		}
		return false
	}
	for _, i := range order {
		assign(i, map[int]bool{})
	}
	flows := map[string]map[string][]string{}
	for _, i := range order {
		e := q.Edges[i]
		a, b := r.Resolve(e.From), r.Resolve(e.To)
		if e.Kind != "optional" {
			r.Required++
		}
		if j := r.Instances[i]; j >= 0 {
			if e.Kind != "optional" {
				r.Matched++
			}
			if flows[e.Flow] == nil {
				flows[e.Flow] = map[string][]string{}
			}
			c := s.Connectors[j]
			from := model.EdgeEndpointBase(c.From)
			flows[e.Flow][from] = append(flows[e.Flow][from], model.EdgeEndpointBase(c.To))
		} else if e.Kind != "optional" {
			why := "missing_edge"
			for j, c := range s.Connectors {
				if used[j] {
					continue
				}
				if sameEndpoint(a, c.To) && sameEndpoint(b, c.From) {
					why = "reversed_edge"
				}
				if sameEndpoint(a, c.From) && sameEndpoint(b, c.To) {
					if c.Arrow == "none" {
						why = "undirected_edge"
					} else {
						why = "wrong_action"
					}
				}
			}
			r.problem(why, fmt.Sprintf("edges[%d]", i), fmt.Sprintf("%s → %s %s", a, b, e.Label))
		}
	}
	for j, c := range s.Connectors {
		if used[j] {
			continue
		}
		code := "unexpected_edge"
		for k, o := range s.Connectors {
			if used[k] && o.From == c.From && o.To == c.To && o.Label == c.Label {
				code = "duplicate_edge"
				break
			}
		}
		r.problem(code, fmt.Sprintf("connectors[%d]", j), c.From+" → "+c.To+" "+c.Label)
	}
	for i, e := range q.Edges {
		a, b := r.Resolve(e.From), r.Resolve(e.To)
		item := fmt.Sprintf("edges[%d]", i)
		switch e.Kind {
		case "forbid":
			for _, c := range s.Connectors {
				if sameEndpoint(a, c.From) && sameEndpoint(b, c.To) && (e.Label == "" || e.Label == c.Label) {
					r.problem("forbidden_edge", item, a+" → "+b)
				}
			}
		case "path", "unreachable":
			p := shortestPath(flows[e.Flow], model.EdgeEndpointBase(a), model.EdgeEndpointBase(b))
			if len(p) > 0 {
				if r.Paths == nil {
					r.Paths = map[int][]string{}
				}
				r.Paths[i] = p
			}
			if e.Via != "" && len(p) > 0 {
				via := r.Resolve(e.Via)
				without := map[string][]string{}
				for v, next := range flows[e.Flow] {
					if v != via {
						without[v] = next
					}
				}
				if bypass := shortestPath(without, model.EdgeEndpointBase(a), model.EdgeEndpointBase(b)); len(bypass) > 0 {
					r.problem("bypass", item, strings.Join(bypass, " → "))
				}
			}
			if e.Kind == "path" && len(p) == 0 {
				r.problem("unreachable", item, a+" → "+b)
			}
			if e.Kind == "unreachable" && len(p) > 0 {
				r.problem("forbidden_path", item, strings.Join(p, " → "))
			}
		}
	}
	names := []string{}
	for name := range flows {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		r.Flows = append(r.Flows, summarizeFlow(name, flows[name]))
	}
	return r
}

func shortestPath(adj map[string][]string, start, end string) []string {
	if start == "" || end == "" {
		return nil
	}
	todo := []string{start}
	prev := map[string]string{start: ""}
	for len(todo) > 0 {
		v := todo[0]
		todo = todo[1:]
		for _, w := range adj[v] {
			if w == end {
				out := []string{w}
				for x := v; x != ""; x = prev[x] {
					out = append(out, x)
				}
				for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
					out[i], out[j] = out[j], out[i]
				}
				return out
			}
			if _, ok := prev[w]; !ok {
				prev[w] = v
				todo = append(todo, w)
			}
		}
	}
	return nil
}

// Keep structural observations separate from hard requirements. A cycle,
// sink or separate component can be intentional. A monitoring edge must
// never establish reachability in the business graph.
func summarizeFlow(name string, adj map[string][]string) FlowSummary {
	result := FlowSummary{Flow: name}
	incoming := map[string]bool{}
	undirected := map[string][]string{}
	for v, edges := range adj {
		for _, w := range edges {
			incoming[w] = true
			undirected[v] = append(undirected[v], w)
			undirected[w] = append(undirected[w], v)
		}
	}
	var ids []string
	for id := range undirected {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	seen := map[string]bool{}
	walk := func(queue []string, links map[string][]string) []string {
		var found []string
		for len(queue) > 0 {
			id := queue[0]
			queue = queue[1:]
			if seen[id] {
				continue
			}
			seen[id] = true
			found = append(found, id)
			queue = append(queue, links[id]...)
		}
		sort.Strings(found)
		return found
	}
	for _, id := range ids {
		if !incoming[id] {
			result.Entries = append(result.Entries, id)
		}
		if len(adj[id]) == 0 {
			result.Terminals = append(result.Terminals, id)
		}
		if !seen[id] {
			result.Components = append(result.Components, walk([]string{id}, undirected))
		}
	}
	seen = map[string]bool{}
	result.Reachable = walk(append([]string(nil), result.Entries...), adj)
	// Only one cycle witness is needed, even in a dense mesh.
	active := map[string]bool{}
	var loop func(string) bool
	loop = func(id string) bool {
		if active[id] {
			result.Cycle = shortestPath(adj, id, id)
			return true
		}
		if seen[id] {
			return false
		}
		active[id] = true
		seen[id] = true
		for _, w := range adj[id] {
			if loop(w) {
				return true
			}
		}
		delete(active, id)
		return false
	}
	seen = map[string]bool{}
	for _, id := range ids {
		if loop(id) {
			break
		}
	}
	return result
}
