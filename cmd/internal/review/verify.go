package review

import (
	"context"
	"fmt"
	"maps"
	"slices"
)

type Violation struct {
	Rule     string `json:"rule"`
	Object   string `json:"object"`
	Expected any    `json:"expected"`
	Actual   any    `json:"actual"`
}

// AddedNode summarizes the new content without logging embedded assets.
type AddedNode struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Shape string `json:"shape"`
	Role  string `json:"role,omitempty"`
}

type Verdict struct {
	AddedNodes []AddedNode  `json:"added_nodes,omitempty"`
	Status     string       `json:"status"`
	Violations []Violation  `json:"violations"`
	Unverified []Unverified `json:"unverified"`
	Report     Report       `json:"report"`
}

func (v Verdict) ExitCode() int {
	switch v.Status {
	case "pass":
		return 0
	case "violation":
		return 1
	default:
		return 2
	}
}

func (v *Verdict) reject(rule, object string, want, got any) {
	v.Violations = append(v.Violations, Violation{rule, object, want, got})
}

func edgeName(e Edge) string { return e.From + " → " + e.To }

// Verify uses the same two read-only replays as Compare. A policy violation
// is a successful evaluation; callers must inspect the verdict.
func Verify(ctx context.Context, before, after, expect []byte) (Verdict, error) {
	rules, err := parseExpect(expect)
	if err != nil {
		return Verdict{}, fmt.Errorf("expect: %w", err)
	}
	a, b, err := readPair(ctx, before, after)
	if err != nil {
		return Verdict{}, err
	}
	return verifySnapshots(a, b, rules)
}

func verifySnapshots(a, b snapshot, rules expectations) (Verdict, error) {
	if err := rules.validate(a); err != nil {
		return Verdict{}, fmt.Errorf("expect: %w", err)
	}
	r := compareSnapshots(a, b)
	v := Verdict{Report: r, Status: "pass", Violations: []Violation{}, Unverified: []Unverified{}}
	// Report endpoint changes first so a summary names the actual devices.
	checkCounts(&v, "connections.remove", rules.Connections.Remove, r.Connections.Removed, edgeName)
	checkCounts(&v, "connections.add", rules.Connections.Add, r.Connections.Added, edgeName)
	for _, change := range r.Connections.Changed {
		v.reject("connections.fields", edgeName(change.Edge), "unchanged", change.Fields)
	}
	v.checkNodes(a, b, rules)
	for _, key := range r.ProjectFields {
		v.reject("project.fields", key, "unchanged", "changed")
	}
	if a.format != b.format {
		v.reject("project.format", "format", a.format, b.format)
	}
	for name := range a.doc.Nodes {
		if _, ok := b.doc.Nodes[name]; !ok {
			v.reject("project.scene", name, name, slices.Sorted(maps.Keys(b.doc.Nodes))[0])
		}
	}
	for _, u := range r.Routes.Unverified {
		// Without a unique match, review cannot assign style changes to a
		// particular parallel edge, even when route preservation is disabled.
		if rules.Preserve.Routes || len(a.edges[u.Edge]) > 1 || len(b.edges[u.Edge]) > 1 {
			v.Unverified = append(v.Unverified, u)
		}
	}
	if rules.Preserve.Routes {
		for _, c := range r.Routes.Changed {
			v.reject("preserve.routes", edgeName(c.Edge), "unchanged", c)
		}
	}
	if len(v.Violations) > 0 {
		v.Status = "violation"
	} else if len(v.Unverified) > 0 {
		v.Status = "unverified"
	}
	return v, nil
}

// Keep first occurrence order within the policy and then the sorted report.
// A set comparison would miss the second occurrence of a parallel edge.
func checkCounts[T comparable](v *Verdict, rule string, want, got []T, name func(T) string) {
	type counts struct{ expected, actual int }
	totals := map[T]*counts{}
	var order []T
	entry := func(k T) *counts {
		if totals[k] == nil {
			totals[k] = &counts{}
			order = append(order, k)
		}
		return totals[k]
	}
	for _, k := range want {
		entry(k).expected++
	}
	for _, k := range got {
		entry(k).actual++
	}
	for _, k := range order {
		c := totals[k]
		if c.expected != c.actual {
			v.reject(rule, name(k), c.expected, c.actual)
		}
	}
}

func (v *Verdict) checkNodes(a, b snapshot, e expectations) {
	n := v.Report.Nodes
	for _, id := range n.Added {
		p := b.parts[id]
		v.AddedNodes = append(v.AddedNodes, AddedNode{ID: id, Label: p.Label, Shape: p.Shape, Role: p.Role})
	}
	name := func(s string) string { return s }
	checkCounts(v, "nodes.add", e.Nodes.Add, n.Added, name)
	checkCounts(v, "nodes.remove", e.Nodes.Remove, n.Removed, name)
	for _, id := range slices.Sorted(maps.Keys(e.Nodes.Labels)) {
		want := e.Nodes.Labels[id]
		if p := b.parts[id]; p == nil {
			v.reject("nodes.labels", id, want, nil)
		} else if p.Label != want {
			v.reject("nodes.labels", id, want, p.Label)
		}
	}
	for _, c := range n.Changed {
		for _, key := range c.Fields {
			switch key {
			case "label":
				if _, allowed := e.Nodes.Labels[c.ID]; !allowed {
					v.reject("nodes.labels", c.ID, a.parts[c.ID].Label, b.parts[c.ID].Label)
				}
			case "offset", "position":
				if e.Preserve.Positions {
					v.reject("preserve.positions", c.ID+"."+key, "unchanged", "changed")
				}
			default:
				v.reject("nodes.fields", c.ID+"."+key, "unchanged", "changed")
			}
		}
	}
	if e.Preserve.Positions {
		for _, m := range n.Moved {
			v.reject("preserve.positions", m.ID, m.Before, m.After)
		}
	}
	// Check layout history outside either scene as well. Only actual node
	// additions/removals may create/drop their own state entries.
	keys := maps.Clone(a.state.Positions)
	if keys == nil {
		keys = b.state.Positions
	} else {
		maps.Copy(keys, b.state.Positions)
	}
	for _, id := range slices.Sorted(maps.Keys(keys)) {
		if a.parts[id] != nil && b.parts[id] != nil {
			continue
		}
		x, had := a.state.Positions[id]
		y, has := b.state.Positions[id]
		if (a.parts[id] == nil && had) || (b.parts[id] == nil && has) {
			if had != has || x != y {
				v.reject("layout_state.positions", id, "unchanged", "changed")
			}
		}
	}
}
