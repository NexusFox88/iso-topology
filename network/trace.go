package network

import (
	"fmt"
	"slices"
)

// Hop is one actual cable, oriented along the traced path. When an end lands
// on a patch panel, the next hop starts on its explicitly paired port.
type Hop struct {
	Cable string `json:"cable"`
	From  string `json:"from"`
	To    string `json:"to"`
}

// Trace follows a patch circuit in both directions until active equipment or
// a free jack. Orientation matches the selected cable's A to B direction.
func (inv *Inventory) Trace(id string) ([]Hop, error) {
	if err := inv.Validate(); err != nil {
		return nil, err
	}
	paired := map[string]string{}
	for _, d := range inv.Devices {
		for _, pair := range d.Pairs {
			a, b := d.ID+":"+pair[0], d.ID+":"+pair[1]
			paired[a], paired[b] = b, a
		}
	}
	ends := map[string]Hop{}
	var pivot Hop
	for _, c := range inv.Cables {
		ends[c.A] = Hop{c.ID, c.A, c.B}
		ends[c.B] = Hop{c.ID, c.B, c.A}
		if c.ID == id {
			pivot = ends[c.A]
		}
	}
	if pivot.Cable == "" {
		return nil, fmt.Errorf("unknown cable %q", id)
	}
	seen := map[string]bool{id: true}
	walk := func(port string) ([]Hop, error) {
		var hops []Hop
		for {
			next, ok := ends[paired[port]]
			if !ok {
				return hops, nil
			}
			if seen[next.Cable] {
				return nil, fmt.Errorf("patch loop through %s", next.Cable)
			}
			hops = append(hops, next)
			seen[next.Cable] = true
			port = next.To
		}
	}
	first, err := walk(pivot.From)
	if err != nil {
		return nil, err
	}
	slices.Reverse(first)
	for i, h := range first {
		first[i] = Hop{h.Cable, h.To, h.From}
	}
	last, err := walk(pivot.To)
	if err != nil {
		return nil, err
	}
	return append(append(first, pivot), last...), nil
}
