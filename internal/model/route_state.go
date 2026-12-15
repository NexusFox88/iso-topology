package isotopo

import "math"

// RoutePreference is resolved project state, never an authored waypoint.
// Keys include endpoint identity and parallel occurrence, not array index alone.
type RoutePreference struct {
	PreserveCorners bool         `json:"preserve_corners,omitempty"`
	SceneHash       string       `json:"scene_hash,omitempty"`
	From            string       `json:"from"`
	To              string       `json:"to"`
	Projection      string       `json:"projection"`
	SourceAnchor    string       `json:"source_anchor"`
	TargetAnchor    string       `json:"target_anchor"`
	SourceOrigin    [3]float64   `json:"source_origin"`
	TargetOrigin    [3]float64   `json:"target_origin"`
	World           [][3]float64 `json:"world"`
}

func CanvasRoutePreferences(c *Canvas) map[string]RoutePreference {
	if c == nil {
		return nil
	}
	return c.routePreferences
}
func SetCanvasRoutePreferences(c *Canvas, p map[string]RoutePreference) { c.routePreferences = p }

// ValidRoutePreference bounds untrusted project state before route reuse.
func ValidRoutePreference(p RoutePreference) bool {
	if p.From == "" || p.To == "" || (p.Projection != "iso" && p.Projection != "top") || len(p.World) < 2 || len(p.World) > 128 {
		return false
	}
	if p.Projection == "iso" && (ConnectorTarget(p.SourceAnchor) != ConnectorTarget(p.From) || ConnectorTarget(p.TargetAnchor) != ConnectorTarget(p.To)) {
		return false
	}
	points := append([][3]float64{p.SourceOrigin, p.TargetOrigin}, p.World...)
	for _, v := range points {
		for _, x := range v {
			if math.IsNaN(x) || math.IsInf(x, 0) || math.Abs(x) > 1e7 {
				return false
			}
		}
	}
	return true
}

// The reading width is request context, never authored layout geometry.
func SetRoutingDisplayWidth(c *Canvas, width float64) { c.routingDisplayWidth = width }
func RoutingDisplayWidth(c *Canvas) float64 {
	if c == nil {
		return 0
	}
	return c.routingDisplayWidth
}
