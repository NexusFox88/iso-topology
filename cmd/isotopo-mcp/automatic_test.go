package main

import (
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"testing"
)

func TestAutomaticProjectMCP(t *testing.T) {
	src := `# preserve this source
theme: {use: clean-light}
nodes:
  scene:
    shape: composite
    parts:
      - {id: source, shape: rectangle, label: Input}
      - {id: plan, shape: rectangle, label: Coordinator}
      - {id: store, shape: cylinder, label: Records}
      - {id: run, shape: rectangle, label: Executor}
    connectors:
      - {from: source, to: plan, label: submit}
      - {from: plan, to: store, label: write}
      - {from: plan, to: run, label: start}
      - {from: run, to: plan, label: done}
`
	args, _ := json.Marshal(map[string]any{"dsl": src})
	text, failed := callTool("iso_design", args)
	if failed {
		t.Fatal(text)
	}
	var v struct {
		State iso.LayoutState `json:"layout_state"`
	}
	if err := json.Unmarshal([]byte(text), &v); err != nil || v.State.Presentation != "reading-v3" || len(v.State.Positions) != 4 {
		t.Fatal(err, v.State)
	}
	args, _ = json.Marshal(map[string]any{"section": "icons", "query": "redis,undefinedXYZ"})
	text, failed = callTool("iso_capabilities", args)
	var rows []struct{ Status string }
	if failed || json.Unmarshal([]byte(text), &rows) != nil || len(rows) != 2 || rows[1].Status != "unknown" {
		t.Fatal(text)
	}
}
