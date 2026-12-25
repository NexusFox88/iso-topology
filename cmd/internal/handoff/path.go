package handoff

import (
	"fmt"
	model "github.com/NexusFox88/iso-topology/internal/model"
)

type Selection struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Edges []int  `json:"edges"`
}

type Connection struct {
	Index  int    `json:"index"`
	From   string `json:"from"`
	To     string `json:"to"`
	Source string `json:"source"`
	Target string `json:"target"`
}

func (a Inventory) Connections() []Connection {
	links := make([]Connection, 0, len(a.Edges))
	for _, e := range a.Edges {
		links = append(links, Connection{e.Index, e.From, e.To, model.ConnectorTarget(e.From), model.ConnectorTarget(e.To)})
	}
	return links
}

// Resolve never picks an arbitrary shortest path. If removing any leg still
// leaves a path, the user must select a sequence. Parallel cables count too.
func (a Inventory) Resolve(s Selection) ([]int, error) {
	links := a.Connections()
	if len(s.Edges) > 0 {
		cur := s.From
		for i, k := range s.Edges {
			if k < 0 || k >= len(links) {
				return nil, fmt.Errorf("unknown connection %d", k)
			}
			e := links[k]
			if (i > 0 || cur != "") && e.Source != cur {
				return nil, fmt.Errorf("connection %d must start at %s", k, cur)
			}
			cur = e.Target
		}
		if s.To != "" && cur != s.To {
			return nil, fmt.Errorf("path ends at %s, expected %s", cur, s.To)
		}
		return s.Edges, nil
	}
	if s.From == "" && s.To == "" {
		return nil, nil
	}
	if s.From == "" || s.To == "" || s.From == s.To {
		return nil, fmt.Errorf("choose two distinct endpoints or specify a loop manually")
	}
	next := map[string][]Connection{}
	for _, e := range links {
		next[e.Source] = append(next[e.Source], e)
	}
	walk := func(skip int) []int {
		prev := map[string]int{s.From: -1}
		queue := []string{s.From}
		for len(queue) > 0 {
			for _, e := range next[queue[0]] {
				if _, seen := prev[e.Target]; seen || e.Index == skip {
					continue
				}
				prev[e.Target] = e.Index
				if e.Target == s.To {
					var path []int
					for at := s.To; at != s.From; {
						i := prev[at]
						path = append(path, i)
						at = links[i].Source
					}
					for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
						path[i], path[j] = path[j], path[i]
					}
					return path
				}
				queue = append(queue, e.Target)
			}
			queue = queue[1:]
		}
		return nil
	}
	route := walk(-1)
	if route == nil {
		return nil, fmt.Errorf("no directed path from %s to %s", s.From, s.To)
	}
	for _, i := range route {
		if walk(i) != nil {
			return nil, fmt.Errorf("multiple routes: select each connection in order")
		}
	}
	return route, nil
}
