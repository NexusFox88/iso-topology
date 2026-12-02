package isotopo

import (
	"strings"
)

// Severity is how loud an Issue is. Errors mean the document won't
// render correctly; warnings mean it'll render but probably not how
// the author intended.
type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

// Issue is one structural problem found by Validate. Path is a
// JSONPath-style locator (e.g. "nodes.scene.parts[3].shape"); Message
// is one line; Suggest is the closest valid value when relevant.
//
// Designed for agent self-correction: an agent reads JSON-serialized
// Issues, finds the path, applies the suggestion, and re-validates —
// no human in the loop.
type Issue struct {
	Severity Severity `json:"severity"`
	Path     string   `json:"path"`
	Message  string   `json:"message"`
	Suggest  string   `json:"suggest,omitempty"`
	// Repairable marks an issue the projection-repair loop clears on its own:
	// `render` auto-fixes it in memory, and `isotopo repair --write` persists
	// the fix into the source. Set by MarkRepairable; absent means the issue
	// needs a hand edit.
	Repairable bool `json:"repairable,omitempty"`
}

// Validate runs structural checks over a parsed Document. It catches:
//   - unknown shape names (with nearest-neighbor suggestion)
//   - annotation anchors that don't resolve to any part id
//   - connector from/to references that don't resolve
//   - unknown canvas.grid values
//   - empty groups (no nested parts) and orphan stack declarations
//
// Validate does NOT check YAML syntax — Parse already does that. It
// runs on a successfully-decoded Document and answers "is this
// document logically coherent?".
// MaxGeomDim is the largest dimension that survives the integer-snapped viewBox
// without overflowing — past this, ceilOuterDims' int() conversion wraps and the
// SVG comes out unusable (width=0 / int64-max). Comfortably above any real
// diagram, low enough to catch a fat-fingered exponent.
const MaxGeomDim = 1e7

func ConnectorTarget(ref string) string {
	if dot := strings.Index(ref, "."); dot >= 0 {
		return ref[:dot]
	}
	return ref
}

func Contains(haystack []string, needle string) bool {
	for _, h := range haystack {
		if h == needle {
			return true
		}
	}
	return false
}

// Nearest returns the candidate with the smallest Levenshtein distance
// to `bad`, but only if that distance is reasonable (≤ 3) — otherwise
// the suggestion would be misleading.
func Nearest(bad string, candidates []string) string {
	bad = strings.ToLower(strings.TrimSpace(bad))
	bestScore := 999
	best := ""
	for _, c := range candidates {
		d := levenshtein(bad, strings.ToLower(c))
		if d < bestScore {
			bestScore = d
			best = c
		}
	}
	if bestScore > 3 {
		return ""
	}
	return best
}

func NearestID(bad string, ids map[string]struct{}) string {
	cand := make([]string, 0, len(ids))
	for id := range ids {
		cand = append(cand, id)
	}
	return Nearest(bad, cand)
}

// levenshtein is the classical edit-distance. Iterative two-row form.
func levenshtein(a, b string) int {
	if a == b {
		return 0
	}
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	curr := make([]int, len(b)+1)
	for i := 1; i <= len(a); i++ {
		curr[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			curr[j] = min3(curr[j-1]+1, prev[j]+1, prev[j-1]+cost)
		}
		prev, curr = curr, prev
	}
	return prev[len(b)]
}

func min3(a, b, c int) int {
	m := a
	if b < m {
		m = b
	}
	if c < m {
		m = c
	}
	return m
}
