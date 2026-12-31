package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/catalog"
)

func TestQuickstartAutomaticDelivery(t *testing.T) {
	var sample struct {
		Automatic string `json:"automatic_yaml"`
	}
	if err := json.Unmarshal([]byte(catalog.QuickstartCapabilities()), &sample); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	in := filepath.Join(dir, "scene.yaml")
	if err := os.WriteFile(in, []byte(sample.Automatic), 0600); err != nil {
		t.Fatal(err)
	}
	if err := designCommand([]string{"--deliver", in, filepath.Join(dir, "drawing")}); err != nil {
		t.Fatal(err)
	}
}

func TestCLICapabilitiesQuickstart(t *testing.T) {
	var b bytes.Buffer
	if err := capabilitiesCommand([]string{"--section", "quickstart"}, &b); err != nil {
		t.Fatal(err)
	}
	if b.String() != catalog.QuickstartCapabilities()+"\n" {
		t.Fatal("CLI/MCP quickstart diverged")
	}
	var v struct {
		Example string `json:"example_yaml"`
	}
	if err := json.Unmarshal(b.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	doc, err := iso.ParseYAML([]byte(v.Example))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := iso.DesignScene(doc, iso.DesignOptions{}); err != nil {
		t.Fatal(err)
	}
	b.Reset()
	var old bytes.Buffer
	emitCapabilities(&old)
	if err := capabilitiesCommand(nil, &b); err != nil || b.String() != old.String() {
		t.Fatal("changed default inventory", err)
	}
	if err := capabilitiesCommand([]string{"--section", "invalid"}, &b); err == nil {
		t.Fatal("accepted invalid section")
	}
}
