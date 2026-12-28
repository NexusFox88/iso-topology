package network

import (
	"fmt"
	"slices"
	"strings"
)

// Impact describes physical paths from the root. Lost redundancy means a
// surviving cable has become a new single point of failure for this device.
// No routing, VLAN, link negotiation or service health is inferred.
type Impact struct {
	Root    string   `json:"root"`
	Failure string   `json:"failure"`
	Results []Result `json:"results"`
}

type Result struct {
	Device      string   `json:"device"`
	Status      string   `json:"status"`
	Before      []string `json:"before"`
	After       []string `json:"after"`
	NewCritical []string `json:"new_critical,omitempty"`
}

// A switch has one forwarding vertex. Each panel pair gets its own vertex.
// A host accepts paths from all its ports but cannot extend a path.
type link struct{ to, cable int }
type graph struct {
	adjacency [][]link
	terminal  []bool
	down      []bool
	root      int
	removed   []bool
}

func (inv *Inventory) graph(failure string) (graph, error) {
	kind, id, _ := strings.Cut(failure, ":")
	found := false
	matches := func(k, key string) bool {
		if kind == k && key == id && key != "" {
			found = true
			return true
		}
		return false
	}
	var g graph
	port := map[string]int{}
	for _, d := range inv.Devices {
		offline := matches("device", d.ID) || matches("domain", d.Domain) || matches("rack", d.Rack)
		if d.ID == inv.Root {
			g.root = len(g.adjacency)
		}
		groups := [][]string{d.Ports}
		if d.Kind == "panel" {
			groups = d.Pairs
		}
		for _, group := range groups {
			for _, p := range group {
				port[d.ID+":"+p] = len(g.adjacency)
			}
			g.adjacency = append(g.adjacency, nil)
			g.terminal = append(g.terminal, d.Kind != "panel" && d.Kind != "router" && d.Kind != "switch")
			g.down = append(g.down, offline)
		}
	}
	g.removed = make([]bool, len(inv.Cables))
	for i, c := range inv.Cables {
		a, b := port[c.A], port[c.B]
		g.adjacency[a] = append(g.adjacency[a], link{b, i})
		g.adjacency[b] = append(g.adjacency[b], link{a, i})
		g.removed[i] = matches("cable", c.ID) || matches("domain", c.Domain) || g.down[a] || g.down[b]
	}
	if !found {
		return graph{}, fmt.Errorf("unknown failure %q; use device:id, cable:id, rack:id or domain:id", failure)
	}
	return g, nil
}

// paths records a BFS predecessor and the cable entering each vertex, in source
// order. Reuse traversal buffers across the additional single-cable failures.
func (g graph) paths(failed bool, extra int, prev []link, queue []int) []link {
	for i := range prev {
		prev[i].to = -1
	}
	if failed && g.down[g.root] {
		return prev
	}
	prev[g.root] = link{g.root, -1}
	queue = append(queue[:0], g.root)
	for i := 0; i < len(queue); i++ {
		u := queue[i]
		for _, e := range g.adjacency[u] {
			if prev[e.to].to != -1 || e.cable == extra || (failed && g.removed[e.cable]) {
				continue
			}
			prev[e.to] = link{u, e.cable}
			if !g.terminal[e.to] {
				queue = append(queue, e.to)
			}
		}
	}
	return prev
}

// Analyze evaluates a single maintenance event and lists an actual surviving
// path or the loss of connectivity. Panels are traced through, never counted
// as hosts. One additional cable outage is tested per used surviving edge.
func (inv *Inventory) Analyze(failure string) (Impact, error) {
	if err := inv.Validate(); err != nil {
		return Impact{}, err
	}
	g, err := inv.graph(failure)
	if err != nil {
		return Impact{}, err
	}
	buffer := func() []link { return make([]link, len(g.adjacency)) }
	queue := make([]int, 0, len(g.adjacency))
	before, after := g.paths(false, -1, buffer(), queue), g.paths(true, -1, buffer(), queue)
	report := Impact{Root: inv.Root, Failure: failure}
	used := make([]bool, len(inv.Cables))
	path := func(prev []link, i int, collect bool) []string {
		ids := []string{}
		for i != g.root && prev[i].to != -1 {
			idx := prev[i].cable
			if collect {
				used[idx] = true
			}
			ids = append(ids, inv.Cables[idx].ID)
			i = prev[i].to
		}
		slices.Reverse(ids)
		return ids
	}
	var indices []int
	n := 0
	for _, d := range inv.Devices {
		if d.Kind == "panel" {
			n += len(d.Pairs)
			continue
		}
		i := n
		n++
		if i == g.root {
			continue
		}
		r := Result{Device: d.ID, Before: path(before, i, false), After: path(after, i, true)}
		switch {
		case g.down[i]:
			r.Status = "removed"
		case before[i].to < 0:
			r.Status = "already_offline"
		case after[i].to < 0:
			r.Status = "lost"
		case !slices.Equal(r.Before, r.After):
			r.Status = "rerouted"
		default:
			r.Status = "unchanged"
		}
		indices = append(indices, i)
		report.Results = append(report.Results, r)
	}
	base, test := buffer(), buffer()
	for c, inUse := range used {
		if !inUse {
			continue
		}
		g.paths(false, c, base, queue)
		g.paths(true, c, test, queue)
		for j, i := range indices {
			if after[i].to != -1 && base[i].to != -1 && test[i].to == -1 {
				r := &report.Results[j]
				r.Status = "degraded"
				r.NewCritical = append(r.NewCritical, inv.Cables[c].ID)
			}
		}
	}
	return report, nil
}
