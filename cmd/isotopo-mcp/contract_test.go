package main

import (
	"reflect"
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
