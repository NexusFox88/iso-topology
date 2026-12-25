package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/cmd/internal/review"
)

func TestReviewVerifyCommand(t *testing.T) {
	store := "../../docs/assets/solutions/store-current.isotopo.json"
	pilot := "../../docs/assets/solutions/store-pilot.isotopo.json"
	rule := "../../tools/diagram_review/rules/store.json"
	d := t.TempDir()
	parallel := filepath.Join(d, "parallel.json")
	data := []byte(`{"version":1,"source":"nodes: {scene: {shape: composite, parts: [{id: a, shape: rectangle}, {id: b, shape: rectangle}], connectors: [{from: a, to: b}, {from: a, to: b}]}}","layout_state":{"version":1,"positions":{}}}`)
	none := filepath.Join(d, "none.json")
	for p, b := range map[string][]byte{parallel: data, none: []byte(`{"version":1}`)} {
		if err := os.WriteFile(p, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		a, b, rule string
		code       int
		want       string
	}{
		{store, pilot, rule, 0, "pass"}, {store, store, rule, 1, "violation"}, {parallel, parallel, none, 2, "unverified"},
	} {
		args := []string{tc.a, tc.b, "--expect", tc.rule}
		var text, js bytes.Buffer
		if code, err := verifyCommand(args, &text); err != nil || code != tc.code || !strings.HasPrefix(text.String(), "Verification: "+tc.want+"\n") {
			t.Fatalf("%v %v %s", code, err, text.String())
		}
		if code, err := verifyCommand(append(args, "--json"), &js); err != nil || code != tc.code {
			t.Fatal(code, err)
		}
		var v review.Verdict
		if err := json.Unmarshal(js.Bytes(), &v); err != nil || v.Status != tc.want || v.ExitCode() != tc.code {
			t.Fatal(err, js.String())
		}
		if tc.code == 1 && !strings.Contains(text.String(), "lane2.port-left") {
			t.Fatal(text.String())
		}
	}
	for _, args := range [][]string{{store, pilot}, {store, pilot, "--expect"}, {store, pilot, "--expect", rule, "--expect", none}, {store, pilot, "--expect", store}, {store, pilot, "--expect", "missing"}, {store, pilot, "--write"}} {
		var buf bytes.Buffer
		if code, err := verifyCommand(args, &buf); err == nil || code != 2 || buf.Len() != 0 {
			t.Fatal(args, code, err)
		}
	}
}
