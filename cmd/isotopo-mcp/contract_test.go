package main

import (
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// The public reference is also used by external catalogs. Keep its tool table
// aligned with the actual discovery response rather than maintaining a count.
func TestDocumentedToolsMatchDiscovery(t *testing.T) {
	doc, err := os.ReadFile("../../docs/agent/MCP.md")
	if err != nil {
		t.Fatal(err)
	}
	rows := regexp.MustCompile("(?m)^\\| `([^`]+)` \\|").FindAllStringSubmatch(string(doc), -1)
	documented := make(map[string]int, len(rows))
	for _, row := range rows {
		documented[row[1]]++
	}
	for _, tool := range toolList() {
		name := tool["name"].(string)
		if documented[name] != 1 {
			t.Errorf("tool %s must have one reference row; got %d", name, documented[name])
		}
		delete(documented, name)
	}
	for name := range documented {
		t.Errorf("documented tool %s is not exposed by tools/list", name)
	}
}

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
