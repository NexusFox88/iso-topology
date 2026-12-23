package routing

import (
	"math"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
)

// When two links leave the same service face, keep the axial link straight.
// A diagonal peer can use a free perpendicular face if there is enough
// space for a stub on that side. Reserve incoming and outgoing faces together.
func (ar *AnchorResolver) separateServiceSides(conns []*model.Connector, from, to []string) {
	used := map[string]int{}
	separated := map[string]bool{}
	for i := range conns {
		for _, ref := range []string{from[i], to[i]} {
			id, name := ar.Parse(ref)
			if side, fixed := FixedPortSide(name); fixed {
				used[id+"."+side]++
			} else {
				used[id+"."+strings.TrimSuffix(name, "-mid")]++
			}
		}
	}
	for i, c := range conns {
		if !automaticNegotiated(c) || c.Routing == "" {
			continue
		}
		for _, end := range []struct {
			id, peer string
			ref      *string
		}{{c.From, c.To, &from[i]}, {c.To, c.From, &to[i]}} {
			if used[*end.ref] < 2 {
				continue
			}
			a, ok := ar.ByID[end.id]
			if !ok || a.Shape != "rectangle" {
				continue
			}
			b, ok := ar.ByID[end.peer]
			if !ok || b.IsSubstrate {
				continue
			}
			dx, dy := (b.OffWX+b.W/2)-(a.OffWX+a.W/2), (b.OffWY+b.D/2)-(a.OffWY+a.D/2)
			if math.Abs(dx) < (a.W+b.W)/2+24 || math.Abs(dy) < (a.D+b.D)/2+24 {
				continue
			}
			side := "front"
			if math.Abs(dx) < math.Abs(dy) {
				side = "right"
				if dx < 0 {
					side = "left"
				}
			} else if dy < 0 {
				side = "back"
			}
			next := end.id + "." + side
			if used[next] != 0 {
				continue
			}
			separated[*end.ref] = true
			used[*end.ref]--
			// Leave space for captions along the front-left edge of a group.
			if side == "front" && dx > 0 && a.ParentID != "" {
				*end.ref = end.id + ".port-front-75"
			} else {
				*end.ref = end.id + ".port-" + side
			}
			used[next]++
		}
	}

	// The remaining single automatic branch can now terminate directly
	// on the visible contour. Keep multi-branch fan-out and manual ports intact.
	for i, c := range conns {
		if !automaticNegotiated(c) || c.Routing == "" {
			continue
		}
		ref := to[i]
		if separated[ref] && used[ref] == 1 {
			id, side := ar.Parse(ref)
			to[i] = id + ".port-" + side
		}
	}
}
