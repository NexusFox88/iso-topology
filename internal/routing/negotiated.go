package routing

import (
	"crypto/sha256"
	"fmt"
	"math"
	"sort"

	"github.com/NexusFox88/iso-topology/internal/geometry"
	model "github.com/NexusFox88/iso-topology/internal/model"
	"github.com/NexusFox88/iso-topology/internal/quality"
)

const negotiatedWorkLimit = 32000
const negotiatedPassLimit = 8

type RoutingConflict struct {
	First     int     `json:"first"`
	Second    int     `json:"second"`
	Crossings int     `json:"crossings"`
	Overlap   float64 `json:"overlap"`
}
type CorridorUse struct {
	A        [2]float64 `json:"a"`
	B        [2]float64 `json:"b"`
	Capacity int        `json:"capacity"`
	Demand   int        `json:"demand"`
	Width    float64    `json:"width"`
}
type RoutingReport struct {
	SearchOperations int                              `json:"search_operations"`
	SearchBudget     int                              `json:"search_budget"`
	Policy           string                           `json:"policy"`
	Status           string                           `json:"status"`
	Passes           int                              `json:"passes"`
	Operations       int                              `json:"operations"`
	Budget           int                              `json:"budget"`
	Exhausted        bool                             `json:"exhausted"`
	Before           quality.RoutingObjective         `json:"before"`
	After            quality.RoutingObjective         `json:"after"`
	Conflicts        []RoutingConflict                `json:"conflicts"`
	Corridors        []CorridorUse                    `json:"corridors"`
	Preferences      map[string]model.RoutePreference `json:"preferences,omitempty"`
}
type negotiatedCandidate struct {
	Points                  [][2]float64
	Physical, Labels, Bends int
	Length                  float64
	Preferred               bool
	Corridors               []candidateCorridor
}
type negotiatedRequest struct {
	Candidates []negotiatedCandidate
	Width      float64
	Saved      bool
	Frozen     bool
}
type routePair struct {
	cross   int
	overlap float64
}

func RouteKeys(conns []*model.Connector) []string {
	counts := map[string]int{}
	out := make([]string, len(conns))
	for i, c := range conns {
		if c == nil {
			continue
		}
		raw := c.From + "\x00" + c.To
		rank := counts[raw]
		counts[raw]++
		out[i] = fmt.Sprintf("%x-%d", sha256.Sum256([]byte(raw)), rank)
	}
	return out
}
func routePairCost(a, b [][2]float64, gap float64) routePair {
	var out routePair
	for i := 1; i < len(a); i++ {
		for j := 1; j < len(b); j++ {
			p, q, u, v := a[i-1], a[i], b[j-1], b[j]
			if math.Max(p[0], q[0])+gap < math.Min(u[0], v[0]) || math.Max(u[0], v[0])+gap < math.Min(p[0], q[0]) || math.Max(p[1], q[1])+gap < math.Min(u[1], v[1]) || math.Max(u[1], v[1])+gap < math.Min(p[1], q[1]) {
				continue
			}
			if _, ok := geometry.SegInt(p, q, u, v); ok {
				out.cross++
			}
			dx, dy := q[0]-p[0], q[1]-p[1]
			ex, ey := v[0]-u[0], v[1]-u[1]
			l, m := math.Hypot(dx, dy), math.Hypot(ex, ey)
			if l < 1e-6 || m < 1e-6 || math.Abs(dx*ex+dy*ey)/(l*m) < .98 {
				continue
			}
			distance := math.Abs((u[0]-p[0])*dy-(u[1]-p[1])*dx) / l
			if distance >= gap {
				continue
			}
			x, y := ((u[0]-p[0])*dx+(u[1]-p[1])*dy)/l, ((v[0]-p[0])*dx+(v[1]-p[1])*dy)/l
			overlap := math.Min(l, math.Max(x, y)) - math.Max(0, math.Min(x, y))
			// Tiny shared attachment stubs are unavoidable; long coincident trunks are not.
			if overlap > 8 {
				out.overlap += overlap * (1 - distance/gap)
			}
		}
	}
	out.overlap = math.Round(out.overlap*100) / 100
	return out
}

// negotiate works on a bounded candidate corridor graph. Each pass visits
// connections in authored order. Temporary congestion is internal; only the
// best complete lexicographically accepted assignment is returned.
func initialRoutes(reqs []negotiatedRequest) []int {
	initial := make([]int, len(reqs))
	for i, req := range reqs {
		if req.Saved {
			for k, c := range req.Candidates {
				if c.Preferred {
					initial[i] = k
					break
				}
			}
		}
	}
	return initial
}
func negotiate(reqs []negotiatedRequest) ([]int, *RoutingReport) {
	return solveWithLabels(reqs, nil)
}
func solveWithLabels(reqs []negotiatedRequest, blocked func([]int) []int) ([]int, *RoutingReport) {
	initial := initialRoutes(reqs)
	frozen := len(reqs) > 0
	for _, r := range reqs {
		frozen = frozen && r.Frozen
	}
	if frozen {
		return negotiatePasses(reqs, initial, negotiatedWorkLimit, 0, blocked)
	}
	return negotiatePasses(reqs, initial, negotiatedWorkLimit, negotiatedPassLimit, blocked)
}
func negotiatePasses(reqs []negotiatedRequest, initial []int, budget, passes int, blocked func([]int) []int) ([]int, *RoutingReport) {
	n := len(reqs)
	best := make([]int, n)
	copy(best, initial)
	trial := append([]int(nil), best...)
	report := &RoutingReport{Policy: "negotiated", Status: "complete", Budget: budget}

	type pairKey struct{ i, a, j, b int }
	cache := map[pairKey]routePair{}
	pair := func(i, a, j, b int) routePair {
		if i > j {
			i, j = j, i
			a, b = b, a
		}
		k := pairKey{i, a, j, b}
		if p, ok := cache[k]; ok {
			return p
		}
		if report.Operations >= report.Budget {
			report.Exhausted = true
			return routePair{}
		}
		report.Operations++
		p := routePairCost(reqs[i].Candidates[a].Points, reqs[j].Candidates[b].Points, 6+(reqs[i].Width+reqs[j].Width)/2)
		cache[k] = p
		return p
	}

	// Cache both corridor hits and spatial rejects. Pair trials revisit
	// the same fixed neighbors thousands of times. Allocate rows lazily and
	// fall back to sparse storage for unusually large candidate sets.
	offsets := make([]int, n+1)
	for i, r := range reqs {
		offsets[i+1] = offsets[i] + len(r.Candidates)
	}
	type arcKey struct{ route, arc int }
	rows := make(map[arcKey][]byte)
	sparse := make(map[[3]int]bool)
	const maxRowBytes = 8 << 20
	capacityCost := func(i, k int, choice []int) (int, float64) {
		overflow, scarcity := 0, 0.0
		for arc, c := range reqs[i].Candidates[k].Corridors {
			if c.Capacity >= n {
				continue
			}
			key := arcKey{offsets[i] + k, arc}
			row := rows[key]
			if row == nil && (len(rows)+1)*offsets[n] <= maxRowBytes {
				row = make([]byte, offsets[n])
				rows[key] = row
			}
			demand := 1
			scarcity += 1 / float64(max(1, c.Capacity))
			for j, b := range choice {
				if i == j {
					continue
				}
				col := offsets[j] + b
				if row != nil && row[col] != 0 {
					if row[col] == 2 {
						demand++
					}
					continue
				}
				if !nearCorridor(c, reqs[j].Candidates[b].Points) {
					if row != nil {
						row[col] = 1
					}
					continue
				}
				var touch, ok bool
				sk := [3]int{key.route, arc, col}
				if row == nil {
					touch, ok = sparse[sk]
				}
				if !ok {
					if report.Operations >= report.Budget {
						report.Exhausted = true
						return overflow, scarcity
					}
					report.Operations++
					touch = routePairCost([][2]float64{c.A, c.B}, reqs[j].Candidates[b].Points, math.Max(c.Pitch, c.Width/2)).overlap > 0
					if row == nil {
						sparse[sk] = touch
					} else if touch {
						row[col] = 2
					} else {
						row[col] = 1
					}
				}
				if touch {
					demand++
				}
			}
			overflow += max(0, demand-c.Capacity)
		}
		return overflow, scarcity
	}
	score := func(choice []int) quality.RoutingObjective {
		var q quality.RoutingObjective
		for i, k := range choice {
			c := reqs[i].Candidates[k]
			overflow, _ := capacityCost(i, k, choice)
			q.Capacity += overflow
			q.Physical += c.Physical
			q.Labels += c.Labels
			q.Bends += c.Bends
			q.Length += c.Length
			if reqs[i].Saved && !c.Preferred {
				q.Changes++
			}
			for j := 0; j < i; j++ {
				p := pair(i, k, j, choice[j])
				q.Crossings += p.cross
				q.Overlap += p.overlap
			}
		}
		q.Overlap = math.Round(q.Overlap*100) / 100
		return q
	}
	report.Before = score(best)
	if report.Exhausted {
		// A partial score must never be used to accept a new assignment.
		report.Status = "budget-exhausted"
		// Reconstruct the unchanged incumbent from the same bounded
		// observation pass used to report the selected corridors.
		q := quality.RoutingObjective{}
		for i, k := range best {
			c := reqs[i].Candidates[k]
			q.Physical += c.Physical
			q.Labels += c.Labels
			q.Length += c.Length
			q.Bends += c.Bends
			if reqs[i].Saved && !c.Preferred {
				q.Changes++
			}
			for j := 0; j < i; j++ {
				p := routePairCost(reqs[j].Candidates[best[j]].Points, c.Points, 6+(reqs[i].Width+reqs[j].Width)/2)
				q.Crossings += p.cross
				q.Overlap += p.overlap
				if p.cross > 0 || p.overlap > 0 {
					report.Conflicts = append(report.Conflicts, RoutingConflict{j, i, p.cross, p.overlap})
				}
			}
		}
		if blocked != nil {
			q.Labels = len(blocked(best))
		}
		for _, arc := range corridorReport(reqs, best) {
			q.Capacity += arc.Demand - arc.Capacity
		}
		report.Before, report.After = q, q
		return best, report
	}

	if report.Operations >= budget {
		report.Exhausted = true
		passes = 0
	}
	bestScore := report.Before
	// A cheap individual label estimate is useful for proposing candidates,
	// but only joint measured placement can authorize a replacement.
	var failures []int
	if blocked != nil {
		failures = blocked(best)
		report.Before.Labels = len(failures)
		bestScore.Labels = len(failures)
	}
	labelBudget := 24
	accept := func(choice []int, q quality.RoutingObjective) {
		if report.Exhausted {
			return
		}
		if blocked != nil {
			if q.Physical > bestScore.Physical || labelBudget == 0 {
				return
			}
			q.Labels = 0
			if !q.Less(bestScore) {
				return
			}
			labelBudget--
			actual := blocked(choice)
			q.Labels = len(actual)
			if !q.Less(bestScore) {
				return
			}
			failures = actual
		} else if !q.Less(bestScore) {
			return
		}
		copy(best, choice)
		bestScore = q
	}
	// Start negotiation from individually feasible choices. Pricing a good
	// candidate against every other edge's still-invalid elbow wastes scarce
	// work and can force an early route into a gratuitous detour.
	if passes > 0 && !report.Exhausted {
		individual := func(c negotiatedCandidate) quality.RoutingObjective {
			q := quality.RoutingObjective{Physical: c.Physical, Labels: c.Labels, Bends: c.Bends, Length: c.Length}
			for _, arc := range c.Corridors {
				if arc.Capacity < 1 {
					q.Capacity++
				}
			}
			return q
		}
		for i, req := range reqs {
			if req.Saved {
				continue
			}
			for k, c := range req.Candidates {
				if individual(c).Less(individual(req.Candidates[trial[i]])) {
					trial[i] = k
				}
			}
		}
		q := score(trial)
		accept(trial, q)
	}
	history := make([][]float64, n)
	for i := range history {
		history[i] = make([]float64, len(reqs[i].Candidates))
	}
	seen := map[string]bool{}
	for pass := 0; pass < passes; pass++ {
		report.Passes++
		for i, req := range reqs {
			if report.Exhausted {
				break
			}
			winner := trial[i]
			cost := math.Inf(1)
			for k, c := range req.Candidates {
				if report.Operations >= report.Budget {
					report.Exhausted = true
					break
				}
				report.Operations++
				// Never introduce a new physical or label failure on an individual edge.
				if c.Physical > req.Candidates[best[i]].Physical || c.Labels > req.Candidates[best[i]].Labels {
					continue
				}
				overflow, scarcity := capacityCost(i, k, trial)
				v := float64(overflow)*1e5 + scarcity*50 + float64(c.Physical)*1e9 + float64(c.Labels)*1e7 + float64(c.Bends)*3 + c.Length*.01 + history[i][k]
				if req.Saved && !c.Preferred {
					v += 100
				}
				for j := range reqs {
					if i != j {
						p := pair(i, k, j, trial[j])
						v += float64(p.cross)*320 + p.overlap*10
					}
				}
				if v < cost {
					winner, cost = k, v
				}
			}
			trial[i] = winner
		}
		q := score(trial)
		accept(trial, q)
		// Spend bounded work on actual caption failures before pair rip-up.
		// Share the pair/capacity caches and preserve all unrelated choices.
		if blocked != nil && pass < 2 && !report.Exhausted {

			checks := 0
			for _, i := range failures {
				if checks >= 12 || report.Exhausted {
					break
				}
				for k, c := range reqs[i].Candidates {
					if k == best[i] || c.Physical > reqs[i].Candidates[best[i]].Physical || c.Labels > reqs[i].Candidates[best[i]].Labels {
						continue
					}
					if report.Operations >= budget || checks >= 12 {
						break
					}
					report.Operations++
					attempt := append([]int(nil), best...)
					attempt[i] = k
					q := score(attempt)
					if report.Exhausted {
						break
					}
					if q.Capacity > bestScore.Capacity || q.Crossings > bestScore.Crossings || q.Overlap > bestScore.Overlap {
						continue
					}
					checks++
					next := blocked(attempt)
					if len(next) < len(failures) {
						q.Labels = len(next)
						best, bestScore, failures = attempt, q, next
						copy(trial, best)
						break
					}
				}
			}
		}
		// Conflict-local rip-up: evaluate both alternatives atomically. This lets
		// an earlier flexible edge vacate a corridor for a constrained later edge.
		for i := 0; i < n && !report.Exhausted; i++ {
			for j := i + 1; j < n && !report.Exhausted; j++ {
				p := pair(i, best[i], j, best[j])
				if p.cross == 0 && p.overlap == 0 {
					continue
				}
				for a, ca := range reqs[i].Candidates {
					if report.Exhausted {
						break
					}
					for b, cb := range reqs[j].Candidates {
						if report.Operations >= report.Budget {
							report.Exhausted = true
							break
						}
						report.Operations++
						if ca.Physical > reqs[i].Candidates[best[i]].Physical || cb.Physical > reqs[j].Candidates[best[j]].Physical || ca.Labels > reqs[i].Candidates[best[i]].Labels || cb.Labels > reqs[j].Candidates[best[j]].Labels {
							continue
						}
						// A local pair must actually resolve its shared conflict.
						other := pair(i, a, j, b)
						if other.cross*32 >= p.cross*32 && other.overlap >= p.overlap {
							continue
						}
						attempt := append([]int(nil), best...)
						attempt[i], attempt[j] = a, b
						q := score(attempt)
						accept(attempt, q)
					}
				}
			}
		}
		for i := 0; i < n && !report.Exhausted; i++ {
			for j := i + 1; j < n && !report.Exhausted; j++ {
				p := pair(i, trial[i], j, trial[j])
				if p.cross > 0 || p.overlap > 0 {
					history[i][trial[i]] += float64(p.cross)*200 + p.overlap*2
					history[j][trial[j]] += float64(p.cross)*200 + p.overlap*2
				}
			}
		}
		signature := fmt.Sprint(trial)
		if seen[signature] || report.Exhausted {
			break
		}
		seen[signature] = true
	}
	report.After = bestScore

	for i := range reqs {
		for j := i + 1; j < n; j++ {
			// Every pair in best was fully scored before atomic acceptance.
			p := cache[pairKey{i, best[i], j, best[j]}]
			if p.cross > 0 || p.overlap > 0 {
				report.Conflicts = append(report.Conflicts, RoutingConflict{i, j, p.cross, p.overlap})
			}
		}
	}
	if bestScore.Physical > 0 || report.After.Labels > 0 || bestScore.Capacity > 0 || len(report.Conflicts) > 0 {
		report.Status = "needs-attention"
	}
	if report.Exhausted {
		report.Status = "budget-exhausted"
	}
	return best, report
}

// CorridorCapacity measures free transverse space at a candidate segment.
// Obstacles are projected before this function; world and image space never mix.
func corridorCapacity(a, b [2]float64, pitch float64, regions []geometry.ScreenRegion) (int, float64) {
	dx, dy := b[0]-a[0], b[1]-a[1]
	l := math.Hypot(dx, dy)
	if l < 1 {
		return 0, 0
	}
	ux, uy := dx/l, dy/l
	lo, hi := -pitch*32, pitch*32
	for _, r := range regions {
		for _, poly := range r {
			vn, vx := corridorExtents(poly, a, ux, uy, l)
			if vn > vx {
				continue
			}
			if vn >= 0 {
				hi = math.Min(hi, vn)
			} else if vx <= 0 {
				lo = math.Max(lo, vx)
			} else {
				return 0, 0
			}
		}
	}
	width := math.Max(0, hi-lo)
	return int(math.Floor(width / pitch)), width
}
func corridorReport(req []negotiatedRequest, selected []int) []CorridorUse {
	var out []CorridorUse
	for i, k := range selected {
		for _, c := range req[i].Candidates[k].Corridors {
			demand := 1
			for q, z := range selected {
				if q != i && routePairCost([][2]float64{c.A, c.B}, req[q].Candidates[z].Points, math.Max(c.Pitch, c.Width/2)).overlap > 0 {
					demand++
				}
			}
			if demand > c.Capacity {
				out = append(out, CorridorUse{c.A, c.B, c.Capacity, demand, c.Width})
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].A[0] != out[j].A[0] {
			return out[i].A[0] < out[j].A[0]
		}
		return out[i].A[1] < out[j].A[1]
	})
	return out
}
