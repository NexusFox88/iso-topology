package diagnostics

import (
	"regexp"

	"github.com/NexusFox88/iso-topology/internal/quality"
	"github.com/NexusFox88/iso-topology/internal/routing"
	"github.com/NexusFox88/iso-topology/internal/typography"
)

// Patch is a declarative, machine-applicable DSL edit that clears a defect.
type Patch struct {
	Target string  `json:"target"` // part id or label to edit
	Field  string  `json:"field"`  // e.g. "layout.padding"
	Value  float64 `json:"value"`
}

// ReportDefect is one defect, located, with a fix where we can generate a
// reliable one.
type ReportDefect struct {
	Kind     string `json:"kind"`     // caption-occlusion | neighbour-occlusion | content-fit | overlap | crossing | tunnel
	Severity string `json:"severity"` // warning | error
	Location string `json:"location"` // part/edge id(s) the defect involves
	Message  string `json:"message"`
	Patch    *Patch `json:"patch,omitempty"`
}

// RenderReport is the single payload emitted by `render --report`.
type RenderReport struct {
	Routing           *routing.RoutingReport         `json:"routing,omitempty"`
	Display           *DisplayReport                 `json:"display,omitempty"`
	Readability       ReadabilityReport              `json:"readability"`
	Defects           []ReportDefect                 `json:"defects"`
	ContentFits       []ContentFitObservation        `json:"content_fits,omitempty"`
	ScreenLabels      []typography.ScreenLabel       `json:"screen_labels,omitempty"`
	ConnectorLabels   []routing.ConnectorLabelRecord `json:"connector_labels,omitempty"`
	PlanLabels        []routing.PlanLabel            `json:"plan_labels,omitempty"`
	IsoRouteCrowding  *routing.IsoRouteCrowding      `json:"iso_route_crowding,omitempty"`
	PlanRouteCrowding *quality.PlanRouteCrowding     `json:"plan_route_crowding,omitempty"`
}

var CaptionOcclRe = regexp.MustCompile(`group label "([^"]+)" is covered`)
