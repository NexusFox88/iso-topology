package quality

import "math"

// RoutingObjective is lexicographic: physical/visual feasibility cannot be
// purchased with a shorter path. Changes applies only to saved route topology.
type RoutingObjective struct {
	Physical  int     `json:"physical"`
	Labels    int     `json:"labels"`
	Capacity  int     `json:"capacity_overflow"`
	Crossings int     `json:"crossings"`
	Overlap   float64 `json:"overlap"`
	Changes   int     `json:"changes"`
	Bends     int     `json:"bends"`
	Length    float64 `json:"length"`
}

func (a RoutingObjective) Less(b RoutingObjective) bool {
	if a.Physical != b.Physical {
		return a.Physical < b.Physical
	}
	if a.Labels != b.Labels {
		return a.Labels < b.Labels
	}
	if a.Capacity != b.Capacity {
		return a.Capacity < b.Capacity
	}
	// Crossings and overlap occupy one visual-conflict tier. Trading one
	// intersection for a long coincident trunk is not an improvement.
	ac, bc := float64(a.Crossings)*32+a.Overlap, float64(b.Crossings)*32+b.Overlap
	if math.Abs(ac-bc) > .01 {
		return ac < bc
	}
	if a.Crossings != b.Crossings {
		return a.Crossings < b.Crossings
	}
	if a.Overlap != b.Overlap {
		return a.Overlap < b.Overlap
	}
	if a.Changes != b.Changes {
		return a.Changes < b.Changes
	}
	if a.Bends != b.Bends {
		return a.Bends < b.Bends
	}
	return a.Length < b.Length-.01
}
