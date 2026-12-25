package review

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

func queue(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../../../docs/assets/articles/queue-edit/" + name + ".isotopo.json")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func encode(t *testing.T, p iso.DesignProject) []byte {
	t.Helper()
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func compare(t *testing.T, a, b []byte) Report {
	t.Helper()
	r, err := Compare(t.Context(), a, b)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestQueueReview(t *testing.T) {
	before, after := queue(t, "before"), queue(t, "after")
	r := compare(t, before, after)
	if !slices.Equal(r.Nodes.Added, []string{"queue"}) || len(r.Nodes.Removed)+len(r.Nodes.Moved)+len(r.Nodes.Changed) != 0 ||
		!slices.Equal(r.Connections.Removed, []Edge{{"api.port-front", "worker.port-left"}}) ||
		!slices.Equal(r.Connections.Added, []Edge{{"api.port-front", "queue.port-back"}, {"queue.port-right", "worker.port-left"}}) ||
		r.Connections.Preserved != 4 || r.Routes.Unchanged != 4 || len(r.Routes.Changed)+len(r.Routes.Unverified) != 0 {
		t.Fatalf("%+v", r)
	}
	if !slices.ContainsFunc(r.After.Defects, func(d iso.ReportDefect) bool { return d.Kind == "iso-route-clearance-unresolved" }) {
		t.Fatal("lost existing diagnostic")
	}

	p, err := iso.ParseDesignProject(after)
	if err != nil {
		t.Fatal(err)
	}
	worker := p.State.Positions["worker"]
	worker.X++
	p.State.Positions["worker"] = worker
	moved := compare(t, after, encode(t, p))
	if len(moved.Nodes.Moved) != 1 || moved.Nodes.Moved[0].ID != "worker" || moved.Nodes.Moved[0].After[0]-moved.Nodes.Moved[0].Before[0] != 1 || moved.Routes.Unchanged != 6 {
		t.Fatalf("saved position lost on replay: %+v", moved)
	}

	worker.X--
	p.State.Positions["worker"] = worker
	original := p.Source
	p.Source = strings.Replace(original, "to: api.port-left", `to: api.port-left
      waypoints:
      - {wx: -210, wy: -19}
      - {wx: -210, wy: -115}
      - {wx: -175, wy: -115}
      - {wx: -175, wy: -19}`, 1)
	detour := compare(t, before, encode(t, p))
	if len(detour.Routes.Changed) != 1 || detour.Routes.Unchanged != 3 {
		t.Fatalf("%+v", detour)
	}
	v, err := Verify(t.Context(), after, encode(t, p), []byte(`{"version":1,"preserve":{"routes":true}}`))
	if err != nil || len(v.Violations) != 2 || v.Violations[0].Rule != "connections.fields" ||
		v.Violations[1].Rule != "preserve.routes" || v.Violations[1].Object != "client.port-right → api.port-left" {
		t.Fatalf("explicit detour: %+v, %v", v, err)
	}
	change := detour.Routes.Changed[0]
	if change.Edge != (Edge{"client.port-right", "api.port-left"}) || change.Before != (Metrics{127, 0}) || change.After != (Metrics{319, 4}) || !change.DrawingChanged || !change.WorldChanged {
		t.Fatalf("%+v", change)
	}

	p.Source = strings.NewReplacer("padding: 28", "padding: 130", "label: Worker", "label: Jobs", "#263D50", "#373D50").Replace(original)
	styled := compare(t, after, encode(t, p))
	if len(styled.Nodes.Added)+len(styled.Nodes.Removed)+len(styled.Nodes.Moved) != 0 || styled.Routes.Unchanged != 6 ||
		!slices.ContainsFunc(styled.Nodes.Changed, func(n NodeChange) bool {
			return n.ID == "worker" && slices.Contains(n.Fields, "label") && slices.Contains(n.Fields, "style")
		}) {
		t.Fatalf("%+v", styled)
	}
}

const source = `nodes:
  scene:
    shape: composite
    parts:
    - {id: a, shape: rectangle, offset: {wx: -300}, geom: {w: 90, d: 90, h: 30}}
    - {id: b, shape: rectangle, offset: {wx: 300}, geom: {w: 90, d: 90, h: 30}}
    - {id: wall, shape: rectangle, offset: {wy: 300}, geom: {w: 180, d: 180, h: 60}}
    connectors:
    - {from: a.port-right, to: b.port-left, routing: orthogonal2}
`

func project(t *testing.T, src string) []byte {
	return encode(t, iso.DesignProject{Version: 1, Source: src, State: iso.LayoutState{Version: 1}})
}

func TestReviewAutomaticReroute(t *testing.T) {
	r := compare(t, project(t, source), project(t, strings.Replace(source, "wy: 300", "wy: 0", 1)))
	if len(r.Connections.Changed) != 0 || len(r.Routes.Changed) != 1 || r.Routes.Changed[0].After.Bends <= r.Routes.Changed[0].Before.Bends {
		t.Fatalf("%+v", r)
	}
}

func TestConnectionIdentity(t *testing.T) {
	a := project(t, source)
	for _, other := range []string{"a.port-front, to: b.port-left", "b.port-left, to: a.port-right"} {
		b := project(t, strings.Replace(source, "a.port-right, to: b.port-left", other, 1))
		r := compare(t, a, b)
		if r.Connections.Preserved != 0 || len(r.Connections.Added) != 1 || len(r.Connections.Removed) != 1 {
			t.Fatalf("%+v", r)
		}
	}
	extra := "    - {from: a.port-right, to: b.port-left, label: async}\n"
	r := compare(t, project(t, source+extra), project(t, source+extra+extra))
	if r.Connections.Preserved != 2 || len(r.Connections.Added) != 1 || len(r.Routes.Unverified) != 1 || r.Routes.Unverified[0].Count != 2 || r.Routes.Unchanged != 0 {
		t.Fatalf("%+v", r)
	}
	top := project(t, "canvas: {projection: top}\n"+source)
	if r := compare(t, a, top); len(r.Routes.Unverified) != 1 || r.Routes.Unchanged != 0 {
		t.Fatalf("%+v", r)
	}
}

func TestScopedEndpoints(t *testing.T) {
	s := snapshot{parts: map[string]*iso.CompositePart{}, edges: map[Edge][]int{}, doc: &iso.Document{Nodes: map[string]*iso.Node{"scene": {
		Parts:      []*iso.CompositePart{{ID: "a/b", Parts: []*iso.CompositePart{{ID: "db.v1"}}}, {ID: "pod"}},
		Connectors: []*iso.Connector{{From: `"db.v1".port-left`, To: "pod~1"}}}}}}
	s.indexScene()
	if s.parts["a%2Fb/db.v1"] == nil || len(s.edges[Edge{`"a%2Fb/db.v1".port-left`, "pod~1"}]) != 1 {
		t.Fatalf("%+v", s.edges)
	}
}

func TestDrawingComparison(t *testing.T) {
	a := iso.ConnectorRoute{World: []point{{0, 0}, {10, 0}}, Drawing: &iso.ConnectorDrawing{Kind: "polyline", Points: []point{{0, 0}, {10, 0}}}}
	b := iso.ConnectorRoute{World: []point{{0, 0}, {3, 0.001}, {10, 0}}, Drawing: &iso.ConnectorDrawing{Kind: "polyline", Points: []point{{10, 20}, {15, 20.01}, {20, 20}}, ProjectionOrigin: point{10, 20}}}
	var r Routes
	r.compare(Edge{}, a, b)
	if r.Unchanged != 1 {
		t.Fatal(r)
	}
	b.Drawing.Points[0][0] += 1
	r.compare(Edge{}, a, b)
	if len(r.Changed) != 1 || !r.Changed[0].DrawingChanged || r.Changed[0].WorldChanged {
		t.Fatal(r)
	}
	if pts := simplify([]point{{0, 0}, {15, 0}, {10, 0}}, worldEps); len(pts) != 3 {
		t.Fatal("lost reversal")
	}
}

func TestReviewSettingsAndOrder(t *testing.T) {
	a := project(t, source)
	p, err := iso.ParseDesignProject(a)
	if err != nil {
		t.Fatal(err)
	}
	p.State.DisplayWidth = 1280
	r := compare(t, a, encode(t, p))
	if len(r.Routes.Unverified) != 1 || len(r.Routes.Changed) != 0 || !slices.Contains(r.ProjectFields, "layout_state.display_width") {
		t.Fatal(r)
	}
	// Compare the same two directed endpoints at different indexes.
	const extra = "    - {from: b.port-right, to: wall.port-left, routing: straight}\n"
	const marker = "    connectors:\n"
	r = compare(t, project(t, source+extra), project(t, strings.Replace(source, marker, marker+extra, 1)))
	if r.Connections.Preserved != 2 || r.Routes.Unchanged != 2 {
		t.Fatal(r)
	}
}
