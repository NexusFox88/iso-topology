package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestRepairSchemaAdvertisesOnlySupportedFormat(t *testing.T) {
	for _, tool := range toolList() {
		if tool["name"] != "iso_repair" {
			continue
		}
		schema := tool["inputSchema"].(map[string]any)
		props := schema["properties"].(map[string]any)
		format := props["format"].(map[string]any)
		if !reflect.DeepEqual(format["enum"], []string{"yaml"}) || format["default"] != "yaml" {
			t.Fatalf("repair must advertise its YAML-only write-back contract: %#v", format)
		}
		return
	}
	t.Fatal("iso_repair is missing from tools/list")
}

func TestInitializationIncludesAgentHandoff(t *testing.T) {
	result, err := dispatch(&rpcRequest{Method: "initialize"})
	if err != nil {
		t.Fatal(err)
	}
	instructions, ok := result.(map[string]any)["instructions"].(string)
	if !ok {
		t.Fatal("missing MCP initialization instructions")
	}
	for _, part := range []string{"iso_design", "project.isotopo.json", "layout_state", "reread", "clickable file link", "Studio"} {
		if !strings.Contains(instructions, part) {
			t.Errorf("missing handoff requirement: %s", part)
		}
	}
}
