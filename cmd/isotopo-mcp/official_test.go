package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestOfficialDiscovery(t *testing.T) {
	t.Setenv("ISOTOPO_PACKS", t.TempDir())
	response, failed := callTool("iso_capabilities", json.RawMessage(`{"section":"official"}`))
	for _, key := range []string{"aws@official-", "gcp@official-", "azure@official-"} {
		if failed || !strings.Contains(response, key) || strings.Contains(response, "data:image/") {
			t.Fatal(response)
		}
	}
	response, failed = callTool("iso_capabilities", json.RawMessage(`{"section":"services","official":true,"provider":"aws","query":"ec2"}`))
	if failed || !strings.Contains(response, `"total":0`) {
		t.Fatal(response)
	}
	response, failed = callTool("iso_capabilities", json.RawMessage(`{"section":"services","provider":"aws","query":"ec2"}`))
	if failed || !strings.Contains(response, "cloud://aws@1/ec2") {
		t.Fatal(response)
	}
}
