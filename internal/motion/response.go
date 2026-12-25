package motion

import "slices"

func States() []string {
	return []string{"waiting", "degraded", "failed", "recovered", "unknown", "ready", "draining"}
}
func validateResponse(effect string, s Step, p string) error {
	if effect == "state" {
		if !slices.Contains(States(), s.State) {
			return invalid(p+".state", "unknown or missing state", "Choose waiting, degraded, failed, recovered, unknown, ready or draining")
		}
	} else if s.State != "" {
		return invalid(p+".state", "state on an unrelated effect", "Use a state track")
	}
	if effect == "level" || effect == "stack" || effect == "progress" {
		if s.FromPct == nil || s.ToPct == nil || *s.FromPct < 0 || *s.ToPct < 0 || *s.FromPct > 100 || *s.ToPct > 100 {
			return invalid(p, "missing or invalid capacity", "Set from_pct and to_pct in 0–100, or use an unknown state")
		}
	} else if s.FromPct != nil || s.ToPct != nil {
		return invalid(p, "percentages on an unrelated effect", "Choose progress, level or stack")
	}
	return nil
}

// Different states of a single entity cannot coexist. A moving packet can
// still arrive while the destination shows a capacity reading.
func validateOverlaps(events []Event) error {
	ends := map[[2]string]int{}
	for _, e := range events {
		if e.Route != nil {
			continue
		}
		channel := e.Face
		if e.Effect == "level" || e.Effect == "stack" {
			channel = "sides"
		}
		key := [2]string{e.Node, channel}
		if ends[key] > e.Start {
			return invalid("tracks."+e.Track, "conflicting effects on "+e.Node, "Move one step outside the existing interval")
		}
		ends[key] = e.Until
	}
	return nil
}
