package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

func TestAWSExampleIcons(t *testing.T) {
	data, err := os.ReadFile("../../docs/assets/aws-agent/before.yaml")
	if err != nil {
		t.Fatal(err)
	}
	src := string(data)
	if hasUntrustedAssets(src) {
		t.Fatal("The published AWS project must open")
	}
	for _, bad := range []string{strings.Replace(src, "base64,P", "base64,A", 1), src + "\n# https://example.org/x", src + "\n# data:image/svg+xml;base64,QQ==", src + "\n# file:///etc", src + "\n# JavaScript:void(0)"} {
		if !hasUntrustedAssets(bad) {
			t.Fatal("Unexpected asset accepted")
		}
	}
	payload, err := json.Marshal(request{Source: src, Op: &iso.EditOp{Kind: "set-field", Target: "node", ID: "api", Fields: map[string]string{"label": "Orders"}}})
	if err != nil {
		t.Fatal(err)
	}
	resp := process(string(payload))
	if resp.Error != "" || !strings.Contains(resp.SVG, "Orders") || strings.Count(resp.Source, "data:image/svg+xml;base64,") != 5 {
		t.Fatalf("Rename did not preserve icons: %s", resp.Error)
	}
}
