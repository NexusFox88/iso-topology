package editing_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/provider"
)

const cloneScene = `# owner notes
nodes:
  scene:
    shape: composite
    parts:
      - id: zone
        shape: group
        parts:
          - {id: web, shape: rectangle, offset: {wx: 10}}
          - {id: q, shape: rectangle, offset: {wx: 230}}
          - {id: fn, shape: rectangle, offset: {wx: 460}}
      - {id: client, shape: rectangle, offset: {wx: -390}} # keep
    connectors:
      - {from: client, to: web}
      - {from: web, to: q, routing: orthogonal, waypoints: [{wx: 201, wy: 60}]}
      - {from: q, to: fn}
      - {from: fn, to: client}
annotations:
  - {anchor: web, text: smoke}
`

func TestCloneAtomic(t *testing.T) {
	src := []byte(cloneScene)
	for i := 1; i <= 3; i++ {
		summary, err := editing.DescribeClone(src, []string{"zone", "web"})
		if err != nil || len(summary.IDs) != 4 || len(summary.External) != 2 || len(summary.Internal) != 2 {
			t.Fatal(summary, err)
		}
		out, err := editing.ApplyOpText("yaml", src, editing.EditOp{Kind: "clone", ID: "zone"})
		if err != nil {
			t.Fatal(err)
		}
		doc, err := input.ParseYAML(out)
		if err != nil {
			t.Fatal(err)
		}
		n := doc.Scene()
		if len(n.Connectors) != 4+i*2 || len(n.Parts) != 2+i || len(doc.Annotations) != i+1 || !strings.Contains(string(out), "# keep") || !strings.HasPrefix(string(out), "# owner notes") {
			t.Fatalf("lost content: %s", out)
		}
		c := n.Connectors[2+i*2]
		if c.From != summary.IDs["web"] || c.To != summary.IDs["q"] || c.Waypoints[0].WX <= 201 || doc.Annotations[i].Anchor != summary.IDs["web"] {
			t.Fatalf("wrong mapping: %s", out)
		}
		src = out
	}
	for _, op := range []editing.EditOp{{Kind: "clone", ID: "zone", DWX: 1}, {Kind: "clone", ID: "zone", Target: "web"}, {Kind: "clone", IDs: []string{"no", "web"}}} {
		out, err := editing.ApplyOpText("yaml", src, op)
		if err == nil || !bytes.Equal(out, src) {
			t.Fatal("failed clone must return original", err)
		}
	}
}

func TestCloneInlineCloudReferences(t *testing.T) {
	src := []byte(`nodes:
  scene:
    shape: composite
    parts: [{id: web, label: 'x]y', shape: rectangle, icon: 'cloud://aws@1/ec2'}, {id: db, shape: rectangle, offset: {wx: 280}}] # owner
    connectors: [{from: web, to: db}, {from: web, to: db},]
`)
	out, err := editing.ApplyOpText("yaml", src, editing.EditOp{Kind: "clone", IDs: []string{"web", "db"}})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := input.ParseYAML(out)
	if err != nil || bytes.Count(out, []byte("cloud://aws@1/ec2")) != 2 || !bytes.Contains(out, []byte("# owner")) || len(doc.Scene().Connectors) != 4 || doc.Scene().Connectors[0].From != "web" || doc.Scene().Parts[2].ID != "web-copy" {
		t.Fatalf("clone failed: %s (%v)", out, err)
	}
}

func TestCloudComponentReuse(t *testing.T) {
	src, _ := provider.Template("azure-recovery")
	c, err := editing.ExportComponent([]byte(src), "recovery")
	if err != nil || len(c.Connections) != 1 || len(c.Inputs) != 2 || len(c.Assets) != 2 {
		t.Fatal(err)
	}
	data, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	empty := []byte("nodes:\n  scene:\n    shape: composite\n    parts: [] # empty\n")
	updated, _, err := editing.InsertComponent(empty, data, "")
	if err != nil || !bytes.Contains(updated, []byte("# empty")) {
		t.Fatal(err)
	}
	d, err := input.ParseYAML(updated)
	if err != nil || len(d.Scene().Connectors) != 1 {
		t.Fatalf("first component: %v", err)
	}
	target, _ := provider.Template("aws-events")
	text := []byte(target)
	for i := 0; i < 3; i++ {
		next, ids, err := editing.InsertComponent(text, data, "Backup")
		if err != nil {
			t.Fatal(err)
		}
		d, err := input.ParseYAML(next)
		if err != nil {
			t.Fatal(err)
		}
		n := d.Scene()
		if len(n.Connectors) != 5+i || len(n.Parts) != 4+i || len(d.Canvas.ServiceAssets) != 5 {
			t.Fatalf("bad counts: %d %d %d", len(n.Connectors), len(n.Parts), len(d.Canvas.ServiceAssets))
		}
		conn := n.Connectors[4+i]
		if conn.From != ids["backup"]+".port-right" || conn.To != ids["replica"]+".port-left" {
			t.Fatalf("unexpected connection %s -> %s", conn.From, conn.To)
		}
		text = next
	}
	c.Version = 9
	bad, _ := json.Marshal(c)
	if out, _, err := editing.InsertComponent(text, bad, ""); err == nil || !bytes.Equal(out, text) {
		t.Error("unsupported version accepted")
	}
}

func TestCloneExplicitExternalEdges(t *testing.T) {
	raw := strings.Replace(cloneScene, "- {from: client, to: web}", `- {from: client.port-right, to: web.port-left-25, arrow: triangle, routing: orthogonal2, waypoints: [{wx: -60, wy: 10}], planWaypoints: [{wx: -70, wy: 45}]}
      - {from: client.port-right, to: web.port-left-25}
      - {from: web.port-right, to: web.port-front, routing: orthogonal2}`, 1)
	raw = strings.Replace(raw, "- {id: q, shape: rectangle, offset: {wx: 230}}", "- {id: q, shape: rectangle, place: {rightOf: web}}", 1)
	src := []byte(raw + "  - {anchor: client, text: origin}\n")
	ids := []string{"zone"}
	plan, err := editing.DescribeCloneLinks(src, ids, "5,0")
	if err != nil || len(plan.Reconnected) != 2 || plan.Reconnected[0].Index != 0 || len(plan.Rerouted) != 1 || plan.Rerouted[0] != 0 ||
		len(plan.External) != 1 || plan.External[0] != 1 || len(plan.Internal) != 3 ||
		strings.Join(plan.CopiedNotes, ",") != "web" || strings.Join(plan.OutsideNotes, ",") != "client" {
		t.Fatalf("%+v %v", plan, err)
	}
	apply := func(values string) ([]byte, error) {
		return editing.ApplyOpText("yaml", src, editing.EditOp{Kind: "clone", IDs: ids, Fields: map[string]string{"reconnect": values}})
	}
	for _, bad := range []string{"0,0", "-1", "0,,1", "1,2", "6", "apple", "3", "2"} {
		out, err := apply(bad)
		if err == nil || !bytes.Equal(out, src) {
			t.Fatalf("bad selection %s accepted or mutated source: %v", bad, err)
		}
	}
	out, err := apply("5,0")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := input.ParseYAML(out)
	if err != nil {
		t.Fatal(err)
	}
	c := doc.Scene().Connectors
	if len(c) != 11 || c[6].From != "web-copy.port-right" || c[6].To != "web-copy.port-front" || c[9].From != "client.port-right" || c[9].To != "web-copy.port-left-25" ||
		c[9].Arrow != "triangle" || c[10].From != "fn-copy" || c[10].To != "client" || len(c[9].Waypoints)+len(c[9].PlanWaypoints) != 0 ||
		len(c[0].Waypoints) != 1 || len(c[0].PlanWaypoints) != 1 || doc.Scene().Parts[2].Parts[1].Place.RightOf != "web-copy" ||
		len(doc.Annotations) != 3 || doc.Annotations[2].Anchor != "web-copy" {
		t.Fatal(string(out))
	}
}
func TestCloneDependencyAndScopeDisambiguation(t *testing.T) {
	src := []byte(`canvas:
  scopes:
    - {id: pool, label: Pool, members: [a,b]}
nodes:
  scene:
    shape: composite
    parts:
      - {id: a, shape: rectangle}
      - {id: b, shape: rectangle, place: {rightOf: a}}
      - {id: c, shape: rectangle, place: {behind: a}}
`)
	desc, err := editing.DescribeClone(src, []string{"b", "c"})
	if err != nil || strings.Join(desc.OutsidePlacement, ",") != "b -> a,c -> a" {
		t.Fatal(desc, err)
	}
	for _, ids := range [][]string{{"a", "pool"}, {"b", "c"}} {
		out, err := editing.ApplyOpText("yaml", src, editing.EditOp{Kind: "clone", IDs: ids})
		if err == nil || !bytes.Equal(out, src) {
			t.Fatalf("unresolved dependency applied: %v", ids)
		}
	}
}
