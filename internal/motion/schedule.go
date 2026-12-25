package motion

import (
	"fmt"
	"slices"
)

// Resolve the graph once. Seeking and reverse scrubbing never fire actions or
// advance a live counter. Unrelated tracks retain their authored order.
func orderedTracks(c Scene) ([]Track, error) {
	byID := make(map[string]Track)
	for _, t := range c.Tracks {
		byID[t.ID] = t
	}
	visited, active := map[string]bool{}, map[string]bool{}
	order := make([]Track, 0, len(c.Tracks))
	var visit func(Track) error
	visit = func(t Track) error {
		path := "scenes." + c.ID + ".tracks." + t.ID + ".wait_for"
		if active[t.ID] {
			return invalid(path, "cyclic wait", "Write a finite sequence of steps instead")
		}
		if visited[t.ID] {
			return nil
		}
		active[t.ID] = true
		for i, id := range t.WaitFor {
			src, ok := byID[id]
			if !ok || slices.Contains(t.WaitFor[:i], id) {
				return invalid(path, "unknown or duplicate dependency "+id, "Choose a distinct track in this scene")
			}
			if err := visit(src); err != nil {
				return err
			}
		}
		active[t.ID] = false
		visited[t.ID] = true
		order = append(order, t)
		return nil
	}
	for _, t := range c.Tracks {
		if err := visit(t); err != nil {
			return nil, err
		}
	}
	return order, nil
}

func validateSchedule(t Track, path string, duration int) error {
	if len(t.WaitFor) > 31 || t.Timeout < 0 || t.Timeout > duration || (len(t.WaitFor) > 0) != (t.Timeout > 0) {
		return invalid(path+".timeout_ms", "missing or invalid wait limit", "Set a positive timeout for wait_for only")
	}
	if t.Batch < 0 || t.Batch > 12 || t.Spacing < 0 || t.Spacing > 10000 || (t.Batch > 1) != (t.Spacing > 0) || t.Tail < 0 || t.Tail > 500 {
		return invalid(path, "invalid packet interval", "Use 2–12 packets with spacing_ms and up to 500 ms of trail")
	}
	if (t.Batch > 1 || t.Tail > 0) && !slices.Contains([]string{"dot", "diamond", "ring", "cube"}, t.Effect) {
		return invalid(path+".effect", "batch or trail requires a packet", "Choose dot, ring, diamond or cube")
	}
	backoff := 0
	for i, s := range t.Steps {
		p := fmt.Sprintf("%s.steps[%d].result", path, i)
		if s.Result == "" {
			backoff = 0
			continue
		}
		if !slices.Contains([]string{"dot", "diamond", "ring", "cube"}, t.Effect) || t.Batch > 1 {
			return invalid(p, "attempts need one packet", "Use a single dot, ring, diamond or cube")
		}
		switch s.Result {
		case "retry":
			if i+1 == len(t.Steps) || s.Hold <= backoff {
				return invalid(p, "retry requires a later attempt and increasing delay", "Set hold_ms to a longer backoff and declare the next attempt")
			}
			next := t.Steps[i+1]
			if next.From != s.From || next.To != s.To || next.Result == "" {
				return invalid(p, "missing retry outcome", "Repeat the same directed edge with an explicit result")
			}
			backoff = s.Hold
		case "failed":
			if i+1 != len(t.Steps) {
				return invalid(p, "failed track continues", "Stop after a failed attempt")
			}
		case "ok":
			backoff = 0
		default:
			return invalid(p, "unknown attempt result", "Choose ok, retry or failed")
		}
	}
	return nil
}
