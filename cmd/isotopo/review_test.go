package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/cmd/internal/review"
)

func TestReviewCommand(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "project.isotopo.json")
	data := []byte(`{"version":1,"source":"nodes: {scene: {shape: composite, parts: [{id: a, shape: rectangle}]}}","layout_state":{"version":1,"positions":{}}}`)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	var first, second bytes.Buffer
	if err := reviewCommand([]string{path, path, "--json"}, &first); err != nil {
		t.Fatal(err)
	}
	if err := reviewCommand([]string{"--json", path, path}, &second); err != nil {
		t.Fatal(err)
	}
	var r review.Report
	if !bytes.Equal(first.Bytes(), second.Bytes()) || json.Unmarshal(first.Bytes(), &r) != nil ||
		!reflect.DeepEqual(r.Nodes, review.Nodes{}) || !reflect.DeepEqual(r.Connections, review.Connections{}) ||
		!reflect.DeepEqual(r.Routes, review.Routes{}) || len(r.ProjectFields) != 0 {
		t.Fatal(first.String(), second.String())
	}
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, data) {
		t.Fatal("review modified input", err)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 1 {
		t.Fatal("unexpected files", files, err)
	}
}

func TestReviewCommandErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.json")
	for _, contents := range []string{"not json", `{"version":2}`, `{"version":1,"source":"nodes: {}","layout_state":{"version":1}}`} {
		if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{{path, path, "--json"}, {path}, {"--write", path, path}, {path + ".missing", path}} {
			var out bytes.Buffer
			if err := reviewCommand(args, &out); err == nil || out.Len() != 0 {
				t.Fatalf("accepted %v or wrote a partial report", args)
			}
		}
	}
}

func TestReviewText(t *testing.T) {
	var r review.Report
	r.Connections.Preserved = 1
	r.Routes.Changed = []review.RouteChange{{Edge: review.Edge{From: "client.port-right", To: "api.port-left"}, Before: review.Metrics{Length: 127}, After: review.Metrics{Length: 319, Bends: 4}, WorldChanged: true, DrawingChanged: true}}
	got := reviewText(r)
	for _, want := range []string{"0 unchanged, 1 changed, 0 unverified", "client.port-right → api.port-left", "length 127 → 319, bends 0 → 4"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q in %s", want, got)
		}
	}
}
