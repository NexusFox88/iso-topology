package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestStudioNewCopy(t *testing.T) {
	for _, name := range []string{"../escape.isotopo.json", "..\\escape.isotopo.json", "/tmp/evil.isotopo.json", ".hidden.isotopo.json", "copy.json", "a:b.isotopo.json", "bad\nname.isotopo.json"} {
		if copyName(name) {
			t.Fatal(name)
		}
	}
	data, err := os.ReadFile("../../docs/assets/solutions/store-current.isotopo.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	original := filepath.Join(dir, "current.isotopo.json")
	if err := os.WriteFile(original, data, 0600); err != nil {
		t.Fatal(err)
	}
	handler, err := studioHandler(original)
	if err != nil {
		t.Fatal(err)
	}
	send := func(name string, project []byte, cross bool) int {
		body, err := json.Marshal(map[string]any{"name": name, "project": json.RawMessage(project)})
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest("POST", "/api/project-copy", bytes.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if cross {
			r.Header.Set("Sec-Fetch-Site", "cross-site")
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w.Code
	}
	target := "门店-0-copy.isotopo.json"
	for _, tc := range []struct {
		name    string
		project []byte
		cross   bool
		want    int
	}{
		{"current.isotopo.json", data, false, 409},
		{target, data, true, 403},
		{target, []byte("{}"), false, 422},
		{"../escape.isotopo.json", data, false, 400},
		{target, data, false, 201},
		{target, data, false, 409},
	} {
		if got := send(tc.name, tc.project, tc.cross); got != tc.want {
			t.Fatalf("%s: %d want %d", tc.name, got, tc.want)
		}
	}
	actual, err := os.ReadFile(original)
	if err != nil || !bytes.Equal(actual, data) {
		t.Fatal("original changed")
	}
	copy, err := os.ReadFile(filepath.Join(dir, target))
	if err != nil {
		t.Fatal(err)
	}
	compact := func(b []byte) string {
		var value any
		if err := json.Unmarshal(b, &value); err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(value)
		return string(raw)
	}
	if compact(data) != compact(copy) {
		t.Fatal("copy changed saved project")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 2 {
		t.Fatal("unexpected files", entries)
	}
}
