package drawreview

import (
	"fmt"
	"sort"
	"strings"
)

type Report struct {
	Status       string   `json:"status"`
	Added        []string `json:"added"`
	Removed      []string `json:"removed"`
	Moved        []string `json:"moved"`
	Changed      []string `json:"changed"`
	Connected    []link   `json:"connected"`
	Disconnected []link   `json:"disconnected"`
	Reason       string   `json:"reason,omitempty"`
}

func Compare(before, after []byte, insert []string) Report {
	var r Report
	a, err := parse(before)
	if err != nil {
		return Report{Status: "unverified", Reason: "before: " + err.Error()}
	}
	b, err := parse(after)
	if err != nil {
		return Report{Status: "unverified", Reason: "after: " + err.Error()}
	}
	for id, x := range a.nodes {
		y, ok := b.nodes[id]
		if !ok {
			r.Removed = append(r.Removed, id)
			continue
		}
		if x.X != y.X || x.Y != y.Y {
			r.Moved = append(r.Moved, id)
		}
		x.X, x.Y = y.X, y.Y
		if x != y {
			r.Changed = append(r.Changed, id)
		}
	}
	for id := range b.nodes {
		if _, ok := a.nodes[id]; !ok {
			r.Added = append(r.Added, id)
		}
	}
	for _, s := range [][]string{r.Added, r.Removed, r.Moved, r.Changed} {
		sort.Strings(s)
	}
	difference := func(x, y graph) []link {
		var ls []link
		for l, ids := range x.edges {
			for i := len(y.edges[l]); i < len(ids); i++ {
				ls = append(ls, l)
			}
		}
		sort.Slice(ls, func(i, j int) bool {
			if ls[i].From == ls[j].From {
				return ls[i].To < ls[j].To
			}
			return ls[i].From < ls[j].From
		})
		return ls
	}
	r.Connected = difference(b, a)
	r.Disconnected = difference(a, b)
	r.Status = "compared"
	if insert == nil {
		return r
	}
	r.Status = "violation"
	if len(insert) != 3 || insert[0] == insert[2] {
		r.Reason = "expected three different IDs"
		return r
	}
	f, m, t := insert[0], insert[1], insert[2]
	direct := link{f, t}
	switch {
	case len(r.Added) != 1 || r.Added[0] != m || len(r.Removed) > 0:
		r.Reason = "expected only the specified new node"
	case len(r.Moved)+len(r.Changed) > 0:
		r.Reason = "existing node positions, sizes, labels, styles and parents must stay unchanged"
	case len(a.edges[direct]) != 1 || len(r.Disconnected) != 1 || r.Disconnected[0] != direct:
		r.Reason = "expected one original connection to be replaced"
	case len(r.Connected) != 2 || len(b.edges[link{f, m}]) != 1 || len(b.edges[link{m, t}]) != 1:
		r.Reason = "expected only the two specified new connections"
	default:
		r.Status = "pass"
	}
	return r
}
func (r Report) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "draw.io topology: %s\n", r.Status)
	for i, s := range [][]string{r.Added, r.Removed, r.Moved, r.Changed} {
		for _, id := range s {
			fmt.Fprintf(&b, "%s %q\n", []string{"+ node", "- node", "~ moved", "~ changed"}[i], id)
		}
	}
	for _, l := range r.Disconnected {
		fmt.Fprintf(&b, "- %q → %q\n", l.From, l.To)
	}
	for _, l := range r.Connected {
		fmt.Fprintf(&b, "+ %q → %q\n", l.From, l.To)
	}
	if r.Reason != "" {
		fmt.Fprintf(&b, "%s\n", r.Reason)
	}
	return b.String()
}
