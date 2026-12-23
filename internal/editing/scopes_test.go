package editing_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/editing"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/provider"
)

const scopeParts = `nodes:
  scene:
    shape: composite
    parts:
    - {id: api, shape: rectangle}
    - {id: worker, shape: rectangle, offset: {wx: 260}}
    connectors:
    - {from: api.port-right-24, to: worker.port-left} # keep route
`

func TestCloudScopeLayers(t *testing.T) {
	for _, prefix := range []string{"", "canvas: {padding: 17} # canvas\n", "canvas:\n  padding: 17 # canvas\n", "canvas:\n  scopes: []\n  padding: 17 # canvas\n"} {
		src := []byte(prefix + scopeParts)
		step := func(action, id string, ids ...string) {
			t.Helper()
			out, err := editing.ApplyOpText("yaml", src, editing.EditOp{Kind: "scope", ID: id, IDs: ids, Fields: map[string]string{"action": action, "color": "#007788", "label": "East, 西区 [1]"}})
			if err != nil || !bytes.Contains(out, []byte(scopeParts)) || prefix != "" && !bytes.Contains(out, []byte("# canvas")) {
				t.Fatalf("%s %v\n%s", action, err, out)
			}
			src = out
		}
		step("create", "both", "api", "worker")
		step("create", "jobs", "worker")
		step("hide", "both")
		step("lower", "jobs")
		d, err := input.ParseYAML(src)
		if err != nil || len(d.Canvas.Scopes) != 2 || d.Canvas.Scopes[0].ID != "jobs" || !d.Canvas.Scopes[1].Hidden {
			t.Fatalf("%s: %v", src, err)
		}
		for _, id := range []string{"unknown", "jobs"} {
			out, err := editing.ApplyOpText("yaml", src, editing.EditOp{Kind: "scope", ID: "jobs", IDs: []string{id}, Fields: map[string]string{"action": "update"}})
			if err == nil || !bytes.Equal(out, src) {
				t.Fatal("bad membership accepted")
			}
		}
		step("show", "both")
		step("raise", "jobs")
		step("remove", "both")
		out, err := editing.ApplyOpText("yaml", src, editing.EditOp{Kind: "set-field", Target: "node", ID: "worker", Fields: map[string]string{"id": "handler"}})
		if err != nil {
			t.Fatal(err)
		}
		d, err = input.ParseYAML(out)
		if err != nil || d.Canvas.Scopes[0].Members[0] != "handler" || d.Scene().Connectors[0].To != "handler.port-left" {
			t.Fatalf("rename: %v\n%s", err, out)
		}
		out, err = editing.ApplyOpText("yaml", out, editing.EditOp{Kind: "delete", Target: "node", ID: "handler"})
		if err != nil {
			t.Fatal(err)
		}
		d, err = input.ParseYAML(out)
		if err != nil || len(d.Canvas.Scopes) != 0 {
			t.Fatalf("last member deleted: %v\n%s", err, out)
		}
	}
}

func TestCloudScopeTemplateAndComments(t *testing.T) {
	for _, name := range []string{"aws-dual-az", "azure-hub"} {
		s, _ := provider.Template(name)
		src, err := editing.PortableServiceSource("yaml", []byte(s))
		if err != nil {
			t.Fatal(err)
		}
		before, err := input.ParseYAML(src)
		if err != nil {
			t.Fatal(err)
		}
		out, err := editing.ApplyOpText("yaml", src, editing.EditOp{Kind: "scope", ID: before.Canvas.Scopes[0].ID, Fields: map[string]string{"action": "hide"}})
		if err != nil {
			t.Fatal(err)
		}
		after, err := input.ParseYAML(out)
		if err != nil || !after.Canvas.Scopes[0].Hidden || len(after.Canvas.ServiceAssets) != len(before.Canvas.ServiceAssets) {
			t.Fatal(err)
		}
	}
	s := "canvas:\n  scopes:\n    - id: east # layer\n      label: 名称\n      members: [api, worker] # members\n  padding: 25 # not a scope\n" + scopeParts
	out, err := editing.ApplyOpText("yaml", []byte(s), editing.EditOp{Kind: "scope", ID: "east", Fields: map[string]string{"action": "hide"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, comment := range []string{"# layer", "# members", "# not a scope", "# keep route"} {
		if strings.Count(string(out), comment) != 1 {
			t.Fatalf("comment lost or repeated: %s", out)
		}
	}
}

func TestCloudEditCustomEndpoint(t *testing.T) {
	for _, port := range []string{"api.port-front-75", "api.port-back", "api", "api.port-front-0", "api.port-left-100", "missing.port-right-10"} {
		valid := port == "api.port-front-75" || port == "api.port-back" || port == "api"
		src := []byte(scopeParts)
		out, err := editing.ApplyOpText("yaml", src, editing.EditOp{Kind: "set-field", Target: "edge", Fields: map[string]string{"from": port}})
		if !valid {
			if err == nil || !bytes.Equal(out, src) {
				t.Fatal(port)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		d, err := input.ParseYAML(out)
		if err != nil || d.Scene().Connectors[0].From != port || d.Scene().Connectors[0].To != "worker.port-left" || !bytes.Contains(out, []byte("# keep route")) {
			t.Fatalf("%s: %v", out, err)
		}
	}
}

func TestCloudScopePreservesDocument(t *testing.T) {
	for _, prefix := range []string{
		"---\n",
		"canvas:\n  scopes:\n    # keep leading comment\n    - id: first\n      label: East\n      members: [api] # keep inline comment\n    # keep trailing comment\n  padding: 13\n",
	} {
		src := []byte(strings.ReplaceAll(prefix+scopeParts, "\n", "\r\n"))
		out, err := editing.ApplyOpText("yaml", src, editing.EditOp{Kind: "scope", ID: "jobs", IDs: []string{"worker"}, Fields: map[string]string{"action": "create", "label": "Jobs"}})
		if err != nil || bytes.Count(out, []byte("# keep")) != bytes.Count(src, []byte("# keep")) || bytes.Count(out, []byte("\r\n")) != bytes.Count(out, []byte("\n")) {
			t.Fatalf("edit: %v\n%s", err, out)
		}
	}
}
