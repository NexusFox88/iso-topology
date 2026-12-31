package routing

import model "github.com/NexusFox88/iso-topology/internal/model"

// Distinguish automatic reading-plane tracks from user-authored bends.
const readingTrack = "reading-plane-v1"

func AutomaticTracks(saved map[string]model.RoutePreference) bool {
	for _, p := range saved {
		if p.SceneHash != readingTrack || p.PreserveCorners || p.Projection != "iso" || !model.ValidRoutePreference(p) {
			return false
		}
	}
	return true
}

func CaptureTracks(edges []*model.Connector, drawn []ConnectorRoute) map[string]model.RoutePreference {
	if len(edges) > 64 {
		return nil
	}
	keys := RouteKeys(edges)
	prefs := map[string]model.RoutePreference{}
	for _, r := range drawn {
		if r.Index < 0 || r.Index >= len(edges) || edges[r.Index] == nil {
			continue
		}
		c := edges[r.Index]
		p := model.RoutePreference{From: c.From, To: c.To, Projection: "iso", SceneHash: readingTrack, SourceAnchor: c.From, TargetAnchor: c.To}
		for _, v := range r.World {
			p.World = append(p.World, [3]float64{v[0], v[1], 0})
		}
		if model.ValidRoutePreference(p) {
			prefs[keys[r.Index]] = p
		}
	}
	if len(prefs) == 0 {
		return nil
	}
	return prefs
}

// PreferRoutes matches by direction and occurrence. A moved endpoint or an
// intervening body invalidates the preference in Resolve's normal path test.
func (r *ReadingRouter) PreferRoutes(edges []*model.Connector, saved map[string]model.RoutePreference) {
	if len(saved) == 0 || !AutomaticTracks(saved) {
		return
	}
	r.prior = map[*model.Connector][]readingPoint{}
	for i, key := range RouteKeys(edges) {
		p, ok := saved[key]
		c := edges[i]
		if !ok || c == nil || c.From != p.From || c.To != p.To {
			continue
		}
		var path []readingPoint
		for j, q := range p.World {
			if q[2] != 0 || j > 0 && p.World[j-1][0] != q[0] && p.World[j-1][1] != q[1] {
				path = nil
				break
			}
			path = append(path, readingPoint{q[0], q[1]})
		}
		if len(path) > 1 {
			r.prior[c] = path
		}
	}
}
