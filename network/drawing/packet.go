package drawing

import (
	"fmt"
	"slices"

	"github.com/NexusFox88/iso-topology/network"
)

// Request describes a preview. Source always contains the original file, even
// when previewing a move. No action in this package writes the source file.
type Request struct {
	Source  string        `json:"source"`
	Focus   string        `json:"focus,omitempty"`
	Failure string        `json:"failure,omitempty"`
	Move    *network.Move `json:"move,omitempty"`
}

// Packet keeps every view tied to the same inventory revision. A cable move
// adds both a fully disconnected intermediate state and the final proposal.
type Packet struct {
	Request   Request            `json:"request"`
	Inventory *network.Inventory `json:"inventory"`
	Stages    []Stage            `json:"stages"`
	Proposal  string             `json:"proposal,omitempty"`
}

type Stage struct {
	Trace    []network.Hop     `json:"trace,omitempty"`
	Name     string            `json:"name"`
	SVG      map[string]string `json:"svg"`
	Schedule string            `json:"schedule"`
	Impact   *network.Impact   `json:"impact,omitempty"`
}

func Preview(q Request) (*Packet, error) {
	inv, err := network.Parse([]byte(q.Source))
	if err != nil {
		return nil, err
	}
	if q.Move != nil {
		if q.Focus != "" && q.Focus != q.Move.Cable {
			return nil, fmt.Errorf("focus must match the cable being moved")
		}
		q.Focus = q.Move.Cable
	}
	p := &Packet{Request: q, Inventory: inv}
	if err = p.add("current", inv, q.Focus, q.Failure); err != nil {
		return nil, err
	}
	if q.Move == nil {
		return p, nil
	}
	data, err := network.Propose([]byte(q.Source), *q.Move)
	if err != nil {
		return nil, err
	}
	next, err := network.Parse(data)
	if err != nil {
		return nil, err
	}
	p.Proposal = string(data)
	unplugged := *inv
	unplugged.Cables = slices.DeleteFunc(slices.Clone(inv.Cables), func(c network.Cable) bool { return c.ID == q.Focus })
	// While moving the plug, compare against the intact installation. This
	// evaluates the interruption separately from the planned shutdown.
	if err = p.add("unplugged", &unplugged, "", ""); err != nil {
		return nil, err
	}
	interruption, err := inv.Analyze("cable:" + q.Focus)
	if err != nil {
		return nil, err
	}
	p.Stages[1].Impact = &interruption
	if err = p.add("proposed", next, q.Focus, q.Failure); err != nil {
		return nil, err
	}
	return p, nil
}

func (p *Packet) add(name string, inv *network.Inventory, focus, failure string) error {
	csv, err := inv.Schedule()
	if err != nil {
		return err
	}
	stage := Stage{Name: name, SVG: map[string]string{}, Schedule: string(csv)}
	if focus != "" {
		stage.Trace, err = inv.Trace(focus)
		if err != nil {
			return err
		}
	}
	if failure != "" {
		impact, err := inv.Analyze(failure)
		if err != nil {
			return err
		}
		stage.Impact = &impact
	}
	for _, view := range []string{"iso", "elevation", "plan"} {
		svg, err := SVG(inv, view, Options{Focus: focus, Motion: view == "iso"})
		if err != nil {
			return err
		}
		stage.SVG[view] = svg
	}
	p.Stages = append(p.Stages, stage)
	return nil
}
