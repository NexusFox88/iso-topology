package quality

import (
	"github.com/MarkovWangRR/iso-topology/internal/typography"
)

// PlanRouteCrowding observes final submitted plan routes. Envelopes include a
// six-unit reading gap, continuous coverage of dash gaps, square cap bounds,
// and the actual triangle marker. Opaque leaf cores and bounded shared docks
// are removed. This is a conservative clearance observation, not pixel area.
// Only complete status with no conflicts establishes clearance in this scope.
type PlanRouteCrowding struct {
	Scope     string              `json:"scope"`
	Status    string              `json:"status"` // complete | unresolved
	Reason    string              `json:"reason,omitempty"`
	Conflicts []PlanRouteConflict `json:"conflicts"`
}

type PlanRouteConflict struct {
	ConnectorIndex int                        `json:"connector_index"`
	PeerIndex      int                        `json:"peer_index"`
	Kind           string                     `json:"kind"` // stroke-stroke | stroke-arrow | arrow-stroke | arrow-arrow
	Bounds         typography.ScreenLabelRect `json:"bounds"`
	Area           float64                    `json:"area"` // union of clearance-envelope intersections, SVG units squared
}
