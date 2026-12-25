package main

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestMotionTool(t *testing.T) {
	data, err := os.ReadFile("../../docs/assets/field-notes/langchain-sql-agent.isotopo.json")
	if err != nil {
		t.Fatal(err)
	}
	score, err := os.ReadFile("../../samples/motion/sql.motion.yaml")
	if err != nil {
		t.Fatal(err)
	}
	req := map[string]any{"project": json.RawMessage(data), "score": string(score)}
	run := func(action string, fail bool) map[string]any {
		t.Helper()
		req["action"] = action
		raw, err := json.Marshal(req)
		if err != nil {
			t.Fatal(err)
		}
		res, bad := callTool("iso_motion", raw)
		if bad != fail {
			t.Fatalf("action %s: %.165s", action, res)
		}
		var out map[string]any
		if !fail {
			if err = json.Unmarshal([]byte(res), &out); err != nil {
				t.Fatal(err)
			}
		}
		return out
	}
	start := run("validate", false)["report"].(map[string]any)
	req["project_sha256"] = start["project_sha256"]
	req["motion_sha256"] = start["motion_sha256"]
	req["change"] = map[string]any{"track": "query-path", "step": 3, "hold_ms": 1500}
	patch := run("edit", false)
	if patch["score"] != strings.Replace(string(score), "hold_ms: 1000", "hold_ms: 1500", 1) {
		t.Fatal("unexpected edit")
	}
	delete(req, "change")
	req["score"] = patch["score"]
	run("export", true)
	req["motion_sha256"] = patch["report"].(map[string]any)["motion_sha256"]
	req["at_ms"] = 5100
	run("preview", false)
	req["artifact"] = "steps.txt"
	out := run("export", false)
	if !strings.Contains(out["artifact"].(map[string]any)["data"].(string), "5350 ms") {
		t.Fatal("later step did not move")
	}
	raw, _ := json.Marshal(req)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, fail := callMotion(ctx, raw); !fail {
		t.Fatal("cancellation")
	}
	req["output_dir"] = "../unsafe"
	run("export", true)
}

func TestMotionChangesTool(t *testing.T) {
	read := func(path string) json.RawMessage {
		b, err := os.ReadFile("../../" + path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	req := map[string]any{"action": "changes", "baseline": read("docs/assets/solutions/store-current.isotopo.json"), "project": read("docs/assets/solutions/store-pilot.isotopo.json"), "expect": read("tools/diagram_review/rules/store.json"), "artifact": "steps.txt"}
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	s, bad := callMotion(context.Background(), data)
	if bad || !strings.Contains(s, `"status":"pass"`) || !strings.Contains(s, "Till 2") {
		t.Fatalf("%.220s", s)
	}
	req["artifact"] = "../steps.txt"
	data, _ = json.Marshal(req)
	if _, bad := callMotion(context.Background(), data); !bad {
		t.Fatal("unsafe artifact")
	}
}

func TestMotionDiscovery(t *testing.T) {
	raw, fail := callTool("iso_capabilities", json.RawMessage(`{"section":"motion"}`))
	var answer struct {
		Example string   `json:"example_yaml"`
		Effects []string `json:"effects"`
	}
	if fail || json.Unmarshal([]byte(raw), &answer) != nil || len(answer.Effects) < 12 {
		t.Fatal("no motion example")
	}
	p, err := os.ReadFile("../../docs/assets/articles/queue-edit/before.isotopo.json")
	if err != nil {
		t.Fatal(err)
	}
	req, _ := json.Marshal(map[string]any{"action": "validate", "project": json.RawMessage(p), "score": answer.Example})
	if res, bad := callTool("iso_motion", req); bad {
		t.Fatal(res)
	}
}
