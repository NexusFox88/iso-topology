package main

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestReviewTool(t *testing.T) {
	file := func(path string) json.RawMessage {
		t.Helper()
		b, err := os.ReadFile("../../" + path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	req := map[string]any{"before": file("docs/assets/solutions/store-current.isotopo.json"), "after": file("docs/assets/solutions/store-pilot.isotopo.json")}
	run := func() map[string]any {
		t.Helper()
		raw, err := json.Marshal(map[string]any{"name": "iso_review", "arguments": req})
		if err != nil {
			t.Fatal(err)
		}
		response, rpcErr := dispatch(&rpcRequest{Method: "tools/call", Params: raw})
		if rpcErr != nil {
			t.Fatal(rpcErr)
		}
		result := response.(map[string]any)
		text := result["content"].([]map[string]any)[0]["text"].(string)
		if result["isError"].(bool) || text != string(result["structuredContent"].(json.RawMessage)) {
			t.Fatal(result)
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(text), &obj); err != nil {
			t.Fatal(err)
		}
		return obj
	}
	if r := run(); r["status"] != nil || r["connections"] == nil {
		t.Fatal(r)
	}
	req["expect"] = file("tools/diagram_review/rules/store.json")
	if r := run(); r["status"] != "pass" {
		t.Fatal(r)
	}
	req["after"] = req["before"]
	if r := run(); r["status"] != "violation" || r["report"] == nil {
		t.Fatal(r)
	}
	for _, bad := range []string{`{}`, `{"before":"/tmp/file","after":{}}`, `{"before":{},"after":{},"output_dir":"test"}`, `{"before":{},"after":{},"expect":null}`} {
		if _, failed := callTool("iso_review", json.RawMessage(bad)); !failed {
			t.Errorf("accepted %q", bad)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	raw, _ := json.Marshal(req)
	if text, failed := callReview(ctx, raw); !failed || !strings.Contains(text, "canceled") {
		t.Fatal(text)
	}
}
