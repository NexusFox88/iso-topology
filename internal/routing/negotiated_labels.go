package routing

// ObservePlacements reconciles the prediction with the renderer's final
// placement after all decorations and caption exclusions have been applied.
func (report *RoutingReport) ObservePlacements(placements []ConnectorTextPlacement) {
	if report == nil {
		return
	}
	report.After.Labels = 0
	for _, p := range placements {
		if !p.Clear {
			report.After.Labels++
		}
	}
	if report.Exhausted {
		return
	}
	report.Status = "complete"
	if report.After.Physical > 0 || report.After.Labels > 0 || report.After.Capacity > 0 || len(report.Conflicts) > 0 {
		report.Status = "needs-attention"
	}
}
