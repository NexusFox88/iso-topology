package delivery

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
	d "github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/layout"
)

const chain = `nodes:
  scene:
    shape: composite
    parts:
      - {id: scan, shape: rectangle, label: Scanner}
      - {id: inbox, shape: rectangle, label: Inbox}
      - {id: store, shape: rectangle, label: Storage}
    connectors:
      - {from: scan, to: inbox, label: submit} # keep
`
const roles = `nodes:
  - {id: scan, label: Scanner}
  - {id: inbox, label: Inbox}
  - {id: store, label: Storage}
`
const inventory = `brief: "Scanner → Inbox → Storage"
` + roles + `edges:
  - {from: scan, to: inbox}
`

func TestBriefRestoresWithoutEditingOriginal(t *testing.T) {
	c, e := Seal([]byte(inventory), nil)
	if e != nil || len(c.Graph.Edges) != 2 || !c.Evidence.Spans[1].Inferred {
		t.Fatal(c, e)
	}
	doc, e := iso.ParseYAML([]byte(chain))
	if e != nil {
		t.Fatal(e)
	}
	if _, _, e = c.Candidate("yaml", []byte(chain), doc, nil, false); e == nil || !strings.Contains(e.Error(), "missing_edge") {
		t.Fatal(e)
	}
	out, check, e := c.Candidate("yaml", []byte(chain), doc, nil, true)
	if e != nil || len(check.Repaired) != 1 || !bytes.HasPrefix(out, []byte(chain)) || len(doc.Scene().Connectors) != 1 {
		t.Fatal(string(out), e)
	}
	next, err := iso.ParseYAML(out)
	if err != nil || len(next.Scene().Connectors) != 2 || next.Scene().Connectors[1].Arrow != "triangle" {
		t.Fatalf("restored link lost its direction: %s (%v)", out, err)
	}
	again, twice, e := c.Candidate("yaml", out, next, nil, true)
	if e != nil || !bytes.Equal(out, again) || len(twice.Repaired) != 0 {
		t.Fatal(e)
	}
	for _, ref := range []string{"inbox", "store"} {
		state := &layout.LayoutState{Positions: map[string]layout.LayoutPosition{"scene/" + ref: {Locked: true}}}
		if b, _, err := c.Candidate("yaml", []byte(chain), doc, state, true); err == nil || string(b) != chain {
			t.Fatal("changed locked endpoints")
		}
	}
	for _, bad := range []string{"      - {from: store, to: inbox}\n", "      - {from: scan, to: inbox, label: submit}\n"} {
		s := []byte(chain + bad)
		d, _ := iso.ParseYAML(s)
		if b, _, err := c.Candidate("yaml", s, d, nil, true); err == nil || !bytes.Equal(b, s) {
			t.Fatalf("overwrote %s", bad)
		}
	}
	c.Graph.Edges = c.Graph.Edges[:1]
	if c.Validate() == nil {
		t.Fatal("accepted stale evidence")
	}
}

func TestRequirementEvidenceAndScope(t *testing.T) {
	for _, tc := range []struct {
		brief, links string
		repair       bool
	}{
		{"Scanner → Inbox. Inbox → Scanner (receipt).", "  - {from: inbox, to: scan, label: receipt}", true},
		{"Scanner → Inbox via relay", "  - {from: inbox, to: store}", false},
		{"Scanner → Inbox (submit). Scanner → Inbox (retract).", "  - {from: scan, to: inbox, label: retract}", true},
		{"Scanner → Inbox. Storage exists.", "  - {from: inbox, to: store}", false},
		{"Scanner → Inbox. Inbox writes to Storage.", "  - {from: inbox, to: store, label: invented}", false},
	} {
		t.Run(tc.brief, func(t *testing.T) {
			raw := "brief: " + tc.brief + "\n" + roles + "edges:\n  - {from: scan, to: inbox, label: submit}\n" + tc.links + "\n"
			c, e := Seal([]byte(raw), nil)
			if e != nil {
				t.Fatal(e)
			}
			d, _ := iso.ParseYAML([]byte(chain))
			b, check, e := c.Candidate("yaml", []byte(chain), d, nil, true)
			if tc.repair && (e != nil || len(check.Repaired) != 1 || !strings.Contains(string(b), "# keep")) {
				t.Fatal(e, string(b))
			}
			if !tc.repair && (e == nil || string(b) != chain) {
				t.Fatal("unauthorized repair")
			}
		})
	}
	for _, bad := range []string{
		"brief: Scanner calls it\n" + roles,
		"brief: Scanner → Inbox\n" + roles + "edges: [{from: scan, to: inbox},{from: scan, to: inbox, kind: forbid}]",
		"brief: Printer calls Backup\nnodes: [{id: a, label: Printer}, {id: b, label: Backup}, {id: c, label: Backup}]",
		inventory + "unresolved: [destination]\n",
		inventory + "invented: true\n",
		inventory + "---\n" + inventory,
	} {
		if _, e := Seal([]byte(bad), nil); e == nil {
			t.Fatalf("unresolved accepted: %s", bad)
		}
	}
}

func TestRequirementRevisionHandoff(t *testing.T) {
	dir := t.TempDir()
	c, e := Seal([]byte(inventory), nil)
	if e != nil {
		t.Fatal(e)
	}
	tx, _ := Begin(dir)
	d, _ := iso.ParseYAML([]byte(chain))
	opts := iso.DesignOptions{}
	b, doc, e := tx.Reconcile(&c, nil, "yaml", []byte(chain), d, &opts, true)
	if e != nil {
		t.Fatal(e)
	}
	result, e := iso.DesignScene(doc, opts)
	if e != nil {
		t.Fatal(e)
	}
	rev, e := tx.Commit(t.Context(), doc, result, "yaml", b, nil)
	if e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(dir, rev.Revision, "project.isotopo.json")
	parent, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if bytes.Contains(parent, []byte("Scanner → Inbox")) {
		t.Fatal("stored private prose")
	}
	p, e := iso.ParseDesignProject(parent)
	if e != nil {
		t.Fatal(e)
	}
	legacy, _ := json.Marshal(p)
	for _, raw := range [][]byte{parent, legacy} {
		child, err := Seal([]byte("brief: Keep the existing links"), raw)
		if err != nil {
			t.Fatal(err)
		}
		if child.Inherited != 2 || (child.History == "unknown") != bytes.Equal(raw, legacy) {
			t.Fatal(child)
		}
		if _, _, e := child.Candidate("yaml", []byte(chain), d, nil, true); e == nil {
			t.Fatal("restored out of scope")
		}
		opts := iso.DesignOptions{Previous: &p.State}
		tx, _ = Begin(dir)
		if _, _, e = tx.Reconcile(&child, append(bytes.Clone(raw), ' '), "yaml", b, doc, &opts, true); e == nil {
			t.Fatal("accepted stale parent")
		}
	}
	removed, e := Seal([]byte("brief: Remove the last hop\nremove: [{from: inbox, to: store}]"), parent)
	if e != nil {
		t.Fatal(e)
	}
	if out, _, e := removed.Candidate("yaml", []byte(chain), d, nil, true); e != nil || string(out) != chain {
		t.Fatal(e)
	}
	for _, hide := range []string{`opacity="0"`, `style="display:none"`, `stroke-opacity="0"`} {
		copy := result
		copy.Scene.SVG = strings.Replace(result.Scene.SVG, "data-connector=", hide+" data-connector=", 1)
		if e := CheckScene(Inventory(doc), copy); e == nil || !strings.Contains(e.Error(), "invisible_edge") {
			t.Fatal(hide, e)
		}
	}
}

func TestScopedReachability(t *testing.T) {
	src := chain + "      - {from: inbox, to: store}\n"
	doc, _ := iso.ParseYAML([]byte(src))
	for _, tc := range []struct{ extra, code string }{
		{"{from: scan, to: store, kind: path}", "unreachable"},
		{"{from: scan, to: store}", "missing_edge"},
		{"{from: scan, to: store, kind: unreachable}", "forbidden_path"},
		{"{from: scan, to: store, kind: forbid}", ""},
		{"{from: scan, to: inbox, kind: path}", ""},
	} {
		flow := ", flow: metrics"
		if tc.code == "forbidden_path" {
			flow = ""
		}
		c, e := Seal([]byte("brief: Show the transfers\n"+roles+"edges:\n - {from: scan, to: inbox}\n - {from: inbox, to: store"+flow+"}\n - "+tc.extra+"\n"), nil)
		if e != nil {
			t.Fatal(e)
		}
		x := c.Check(doc)
		if tc.code == "" && len(x.Problems) > 0 || tc.code != "" && (len(x.Problems) != 1 || x.Problems[0].Code != tc.code) {
			t.Fatalf("%s: %+v", tc.code, x)
		}
	}
}

func TestInventoryChangesAndFlowProof(t *testing.T) {
	raw := []byte("brief: Check work and metrics\n" + roles + `relays: [inbox]
edges:
  - {from: scan, to: inbox}
  - {from: inbox, to: store, flow: telemetry}
  - {from: scan, to: store, kind: path, via: inbox}
`)
	c, e := Seal(raw, nil)
	if e != nil {
		t.Fatal(e)
	}
	src := chain + "      - {from: inbox, to: store}\n"
	d, _ := iso.ParseYAML([]byte(src))
	r := c.Check(d)
	if len(r.Problems) != 1 || r.Problems[0].Code != "unreachable" || len(r.Notices) != 1 {
		t.Fatalf("%+v", r)
	}
	c.Graph.Edges[1].Flow = ""
	if r = c.Check(d); len(r.Problems) != 0 || len(r.Notices) != 0 || len(r.Paths[2]) != 3 {
		t.Fatalf("%+v", r)
	}
	shortcut := src + "      - {from: scan, to: store}\n"
	d, _ = iso.ParseYAML([]byte(shortcut))
	c.Graph.Edges = append(c.Graph.Edges, c.Graph.Edges[2])
	c.Graph.Edges[3].Kind = "direct"
	c.Graph.Edges[3].Via = ""
	if r = c.Check(d); len(r.Problems) != 1 || r.Problems[0].Code != "bypass" {
		t.Fatalf("%+v", r)
	}
}
func TestNumberedRecipientsAndRefusal(t *testing.T) {
	raw := []byte(`brief: "North, East, South and West. Hub sends to the first four."
nodes:
 - {id: hub, label: Hub}
 - {id: n, label: North}
 - {id: e, label: East}
 - {id: s, label: South}
 - {id: w, label: West}
edges:
 - {from: hub, to: n}
 - {from: hub, to: e}
 - {from: hub, to: s}
`)
	c, e := Seal(raw, nil)
	if e != nil || len(c.Graph.Edges) != 4 {
		t.Fatal(c, e)
	}
	source := []byte(`nodes:
  scene:
    shape: composite
    parts:
      - {id: hub, label: Hub, shape: rectangle}
      - {id: n, label: North, shape: rectangle}
      - {id: s, label: South, shape: rectangle}
      - {id: e, label: East, shape: rectangle}
      - {id: w, label: West, shape: rectangle}
    connectors:
      - {from: hub, to: e}
      - {from: hub, to: s}
      - {from: hub, to: n}
`)
	doc, _ := iso.ParseYAML(source)
	b, check, e := c.Candidate("yaml", source, doc, nil, true)
	if e != nil || len(check.Repaired) != 1 || !bytes.Contains(b, []byte("to: w")) {
		t.Fatal(string(b), e)
	}
}
func TestModifiedReportInvalidatesCurrent(t *testing.T) {
	dir := t.TempDir()
	tx, _ := Begin(dir)
	rev, e := tx.publish(t.Context(), map[string][]byte{"requirements.json": []byte("{}"), "report.json": []byte("1")}, Snapshot{Checked: "requirements-to-source-to-scene"})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = Begin(dir); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(dir, rev.Revision, "report.json"), []byte("2"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = Begin(dir); e == nil || !strings.Contains(e.Error(), "report.json") {
		t.Fatal(e)
	}
}

func TestScopedRoleMappingAndPorts(t *testing.T) {
	source := `nodes:
  scene:
    shape: composite
    parts:
      - id: east
        label: East
        shape: group
        parts:
          - {id: read, label: Cache, shape: rectangle}
      - id: west
        label: West
        shape: group
        parts:
          - {id: write, label: Cache, shape: rectangle}
    connectors:
      - {from: read.left, to: write, label: pull}
      - {from: read.right, to: write, label: pull}
`
	raw := `brief: Two cache requests
nodes:
 - {id: backup, label: Cache, parent: destination}
 - {id: destination, label: West}
 - {id: primary, label: Memory, aliases: [Cache], parent: origin}
 - {id: origin, label: East}
edges:
 - {from: primary, to: backup, label: pull}
 - {from: primary.left, to: backup}
 - {from: backup, to: primary, kind: optional}
`
	c, e := Seal([]byte(raw), nil)
	if e != nil {
		t.Fatal(e)
	}
	doc, e := iso.ParseYAML([]byte(source))
	if e != nil {
		t.Fatal(e)
	}
	r := c.Check(doc)
	if len(r.Problems) > 0 || r.Matched != 2 || r.Instances[0] != 1 || r.Instances[1] != 0 {
		t.Fatal(r)
	}
	reversed, _ := iso.ParseYAML([]byte(strings.Replace(source, "read.left", "read.right", 1)))
	if r = c.Check(reversed); len(r.Problems) == 0 {
		t.Fatal("accepted wrong port")
	}
	mutated, _ := iso.ParseYAML([]byte(strings.ReplaceAll(source, "label: pull", "label: push")))
	if r = c.Check(mutated); len(r.Problems) == 0 {
		t.Fatal("accepted wrong action")
	}
}
func TestSeparatedFlowsAndInventoryOrigin(t *testing.T) {
	raw := `brief: North calls East. Two independent services.
nodes: [{id: north, label: North}, {id: east, label: East}, {id: south, label: South}, {id: west, label: West}]
edges:
 - {from: north, to: east}
 - {from: east, to: north}
 - {from: south, to: west}
`
	src := `nodes:
  scene:
    shape: composite
    parts:
      - {id: north, label: North, shape: rectangle}
      - {id: east, label: East, shape: rectangle}
      - {id: south, label: South, shape: rectangle}
      - {id: west, label: West, shape: rectangle}
    connectors:
      - {from: north, to: east}
      - {from: east, to: north}
      - {from: south, to: west}
`
	c, e := Seal([]byte(raw), nil)
	if e != nil {
		t.Fatal(e)
	}
	doc, e := iso.ParseYAML([]byte(src))
	if e != nil {
		t.Fatal(e)
	}
	b, x, e := c.Candidate("yaml", []byte(src), doc, nil, true)
	if e != nil || string(b) != src || len(x.Report.Notices) > 0 || len(x.Report.Flows) != 1 {
		t.Fatal(x, e)
	}
	flow := x.Report.Flows[0]
	if len(flow.Cycle) != 3 || len(flow.Components) != 2 || len(flow.Terminals) != 1 || len(flow.Entries) != 1 {
		t.Fatalf("%+v", flow)
	}
	if x.Obligations[0].Source != "brief" || x.Obligations[1].Source != "inventory" {
		t.Fatal(x.Obligations)
	}
}

func TestSmallProjectChecksFullStrokeWithoutChangingPorts(t *testing.T) {
	for _, port := range []string{"", ".right"} {
		src := "theme: {use: clean-light}\n" + strings.Replace(chain, "from: scan,", "from: scan"+port+",", 1) + "      - {from: inbox, to: store}\n"
		doc, err := iso.ParseYAML([]byte(src))
		if err != nil {
			t.Fatal(err)
		}
		r, err := iso.DesignScene(doc, iso.DesignOptions{})
		if err != nil {
			t.Fatal(err)
		}
		graph := Inventory(doc)
		if err = CheckScene(graph, r); err != nil {
			t.Fatal(port, err)
		}
		if doc.Scene().Connectors[0].From != "scan"+port {
			t.Fatal("changed explicit source")
		}
		for i, d := range r.Report.Defects {
			if d.Kind == "iso-route-clearance-unresolved" {
				r.Report.Defects[i].Message = "route pair budget"
				if err = CheckScene(graph, r); err == nil {
					t.Fatal("waived unrelated uncertainty")
				}
			}
		}
	}
}

func TestRestoredProtocolIsLimitedToItsHop(t *testing.T) {
	c, err := Seal([]byte("brief: Scanner over AMQP to Inbox -> Storage\n"+roles+"edges: []\n"), nil)
	if err != nil {
		t.Fatal(err)
	}
	edges := c.Graph.Edges
	if len(edges) != 2 || edges[0].Label != "AMQP" || edges[1].Label != "" {
		t.Fatal(edges)
	}
}

func TestCheckedDenseBanks(t *testing.T) {
	for _, incoming := range []bool{false, true} {
		var parts, links strings.Builder
		for _, v := range "abcdefghijklmnop" {
			id := string(v) + "1"
			parts.WriteString("      - {id: " + id + ", shape: rectangle, label: Zone " + id + "}\n")
			from, to := "main", id
			if incoming {
				from, to = to, from
			}
			links.WriteString("      - {from: " + from + ", to: " + to + "}\n")
		}
		doc, err := iso.ParseYAML([]byte("theme: {use: navy-glass}\nnodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: main, shape: rectangle, label: Hub}\n" + parts.String() + "    connectors:\n" + links.String()))
		if err != nil {
			t.Fatal(err)
		}
		opts := iso.DesignOptions{Width: 1600}
		// Opt into the same automatic presentation used by new checked designs.
		opts.Previous = &layout.LayoutState{Version: 1, Presentation: layout.AutomaticPresentation}
		r, err := iso.DesignScene(doc, opts)
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Scene.Routes) != 16 || r.Candidates > 8 {
			t.Fatal(len(r.Scene.Routes), r.Candidates)
		}
		if err = CheckScene(Inventory(doc), r); err != nil {
			t.Fatal(incoming, err)
		}
	}
}

func TestLiteralRoleDoesNotAcquireAVendor(t *testing.T) {
	for _, tc := range []struct {
		brief, label string
		blocked      bool
	}{
		{"Store images in object storage", "Object storage (B2)", true},
		{"Connect cache to a worker", "Redis cache", true},
		{"Connect a Redis cache to a worker", "Redis cache", false},
		{"Use B2 for object storage", "Object storage (B2)", false},
		{"Connect cache to a worker", "Cache", false},
	} {
		err := checkQualifiers(tc.brief, []d.RequirementNode{{ID: "cache", Label: tc.label}})
		if (err != nil) != tc.blocked {
			t.Errorf("%q: %v", tc.label, err)
		}
	}
}
