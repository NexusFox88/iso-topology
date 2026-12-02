package quality

// VisualDefect identifies the actual objects involved, not just a category's
// total. Connector indexes preserve parallel-edge identity; node pairs are
// ordered only where direction matters (body occlusion).
type VisualDefect struct {
	Kind       string
	A, B       string
	Edge, Peer int
}

type VisualDefects map[VisualDefect]float64

func (d VisualDefects) Add(k VisualDefect) {
	if d != nil {
		d[k]++
	}
}

func NodePairDefect(kind, a, b string) VisualDefect {
	if a > b {
		a, b = b, a
	}
	return VisualDefect{Kind: kind, A: a, B: b}
}

func (after VisualDefects) NoWorseThan(before VisualDefects) bool {
	for key, severity := range after {
		if severity > before[key]+1e-9 {
			return false
		}
	}
	return true
}
