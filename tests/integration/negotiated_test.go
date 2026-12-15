package integration_test

import (
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/render"
	"reflect"
	"strings"
	"testing"
)

const negotiatedSource = `canvas: {routing: negotiated}
nodes:
  scene:
    shape: composite
    layout: {mode: auto}
    parts:
      - {id: ingress, shape: rectangle, label: Ingress}
      - {id: worker, shape: rectangle, label: Worker}
      - {id: storage, shape: cylinder, label: Storage}
      - {id: archive, shape: rectangle, label: Archive}
    connectors:
      - {from: ingress, to: worker, routing: orthogonal, label: dispatch}
      - {from: ingress, to: worker, routing: orthogonal, label: cancel}
      - {from: worker, to: ingress, routing: orthogonal, label: status}
      - {from: worker, to: storage, routing: orthogonal, label: persist}
      - {from: storage, to: archive, routing: orthogonal}
`

func TestNegotiatedRenderContracts(t *testing.T) {
	for _, projection := range []string{"iso", "top"} {
		t.Run(projection, func(t *testing.T) {
			doc, err := iso.ParseYAML([]byte(strings.Replace(negotiatedSource, "routing: negotiated", "routing: negotiated, projection: "+projection, 1)))
			if err != nil {
				t.Fatal(err)
			}
			before, _ := json.Marshal(doc)
			a := iso.RenderScene(doc)
			b := iso.RenderScene(doc)
			after, _ := json.Marshal(doc)
			if string(before) != string(after) || a.SVG != b.SVG {
				t.Fatal("source mutation or non deterministic")
			}
			if a.Routing == nil || a.Routing.After.Physical > a.Routing.Before.Physical || a.Routing.After.Crossings > a.Routing.Before.Crossings {
				t.Fatalf("routing regression %+v", a.Routing)
			}
			if projection == "iso" {
				if len(a.Routes) != 5 {
					t.Fatal("lost connections")
				}
				for i, r := range a.Routes {
					c := doc.Scene().Connectors[i]
					if r.Index != i || r.From != c.From || r.To != c.To {
						t.Fatal("identity lost")
					}
				}
				observed := render.RenderSceneObserved(doc, true)
				if observed.SVG != a.SVG {
					t.Fatal("observation changed paths")
				}
			}
			t.Logf("%s: before %+v after %+v, status %s", projection, a.Routing.Before, a.Routing.After, a.Routing.Status)
		})
	}
}
func TestNegotiatedSavedRoutes(t *testing.T) {
	doc, _ := iso.ParseYAML([]byte(negotiatedSource))
	a, err := iso.DesignScene(doc, iso.DesignOptions{Width: 960})
	if err != nil {
		t.Fatal(err)
	}
	if len(a.State.Routes) != 5 {
		t.Fatal("route preferences not captured")
	}
	raw, _ := json.Marshal(a.State)
	var state iso.LayoutState
	if err = json.Unmarshal(raw, &state); err != nil {
		t.Fatal(err)
	}
	b, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &state})
	if err != nil {
		t.Fatal(err)
	}
	if a.Scene.SVG != b.Scene.SVG {
		t.Fatal("saved route replay differs")
	}
	if !reflect.DeepEqual(a.State.Routes, b.State.Routes) {
		t.Fatal("saved route identity changed")
	}
}

func TestNegotiatedContinuousEditing(t *testing.T) {
	source := []byte("# Keep this architecture editable.\n" + negotiatedSource)
	doc, _ := iso.ParseYAML(source)
	current, err := iso.DesignScene(doc, iso.DesignOptions{Width: 960})
	if err != nil {
		t.Fatal(err)
	}
	type entry struct {
		source []byte
		state  iso.LayoutState
		svg    string
	}
	history := []entry{{source, current.State, current.Scene.SVG}}
	for _, op := range []iso.EditOp{
		{Kind: "add", Fields: map[string]string{"sizing": "auto"}},
		{Kind: "add-edge", Fields: map[string]string{"from": "worker", "to": "node"}},
		{Kind: "set-field", Target: "node", ID: "worker", Fields: map[string]string{"label": "Task worker"}},
		{Kind: "set-field", Target: "node", ID: "worker", Fields: map[string]string{"geom.w": "180"}},
		{Kind: "move", Target: "node", ID: "worker", DWX: 24, DWY: 12},
		{Kind: "delete", Target: "node", ID: "node"},
	} {
		prior, _ := json.Marshal(current.State)
		nextSrc, next, e := iso.ApplyDesignOpText("yaml", source, op, iso.DesignOptions{Previous: &current.State})
		if e != nil {
			t.Fatal(op.Kind, e)
		}
		unchanged, _ := json.Marshal(current.State)
		if string(prior) != string(unchanged) {
			t.Fatal("edited a history entry")
		}
		if !strings.Contains(string(nextSrc), "# Keep this architecture editable.") {
			t.Fatal("lost comment")
		}
		parsed, e := iso.ParseYAML(nextSrc)
		if e != nil {
			t.Fatal(e)
		}
		for _, p := range parsed.Scene().Parts {
			if p.Offset != nil || p.Position != nil {
				t.Fatal("persisted resolved coordinates")
			}
		}
		// All original nodes and edges must survive each step, including
		// parallel relationships with the same endpoints but distinct labels.
		ids := map[string]bool{}
		for _, part := range parsed.Scene().Parts {
			ids[part.ID] = true
		}
		for _, part := range doc.Scene().Parts {
			if !ids[part.ID] {
				t.Fatal(op.Kind, "missing", part.ID)
			}
		}
		for i, c := range doc.Scene().Connectors {
			if i >= len(next.Scene.Routes) || i >= len(parsed.Scene().Connectors) {
				t.Fatal(op.Kind, "missing edge", i)
			}
			r := next.Scene.Routes[i]
			if r.Index != i || r.From != c.From || r.To != c.To || parsed.Scene().Connectors[i].Label != c.Label {
				t.Fatal(op.Kind, "changed identity", i)
			}
		}
		for key, p := range current.State.Routes {
			if p.From == "storage" && p.To == "archive" {
				q := next.State.Routes[key]
				if q.SourceOrigin == p.SourceOrigin && q.TargetOrigin == p.TargetOrigin && !reflect.DeepEqual(p.World, q.World) {
					t.Fatal(op.Kind, "unrelated route changed")
				}
			}
		}
		source, current = nextSrc, next
		history = append(history, entry{append([]byte(nil), source...), current.State, current.Scene.SVG})
	}
	// Restore history in both directions, just as undo/redo and project reopen do.
	for _, indices := range [][]int{{6, 5, 4, 3, 2, 1, 0}, {0, 1, 2, 3, 4, 5, 6}} {
		for _, i := range indices {
			h := history[i]
			raw, _ := json.Marshal(iso.DesignProject{Version: 1, Source: string(h.source), State: h.state})
			project, e := iso.ParseDesignProject(raw)
			if e != nil {
				t.Fatal(e)
			}
			parsed, _ := iso.ParseYAML([]byte(project.Source))
			reopened, e := iso.DesignScene(parsed, iso.DesignOptions{Previous: &project.State})
			if e != nil || reopened.Scene.SVG != h.svg {
				t.Fatalf("history %d changed after reopen: %v", i, e)
			}
		}
	}
}

func TestNegotiatedCorruptRouteIsNotReplayed(t *testing.T) {
	doc, err := iso.ParseYAML([]byte(negotiatedSource))
	if err != nil {
		t.Fatal(err)
	}
	d, err := iso.DesignScene(doc, iso.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for key, p := range d.State.Routes {
		p.World[0][0] += 50000
		d.State.Routes[key] = p
	}
	next, err := iso.DesignScene(doc, iso.DesignOptions{Previous: &d.State})
	if err != nil {
		t.Fatal(err)
	}
	if len(next.State.Routes) != len(doc.Scene().Connectors) {
		t.Fatal("lost routes")
	}
	for key, p := range next.State.Routes {
		if p.World[0] == d.State.Routes[key].World[0] {
			t.Fatal("replayed detached endpoint")
		}
	}
}
