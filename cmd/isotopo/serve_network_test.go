package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNetworkHandoff(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "handoff")
	args := []string{"render", "../../network/testdata/office.yaml", dir, "--failure", "device:access_a", "--move", "C17", "access_a:A08", "access_b:B08"}
	if err := networkCommand(args, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := networkCommand(args, io.Discard); err == nil {
		t.Fatal("overwrote an existing export")
	}
	args = append(args, "--check")
	if err := networkCommand(args, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "current-plan.svg"), []byte("stale"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := networkCommand(args, io.Discard); err == nil {
		t.Fatal("accepted stale wiring plan")
	}
}

func TestNetworkStudioPreview(t *testing.T) {
	src, err := os.ReadFile("../../network/testdata/office.yaml")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "server.network.yaml")
	src = append(src, []byte("# </script><script>throw 1</script>")...)
	if err = os.WriteFile(file, src, 0600); err != nil {
		t.Fatal(err)
	}
	h, err := studioHandler(file)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 200 || strings.Contains(w.Body.String(), "throw 1</script>") || !strings.Contains(w.Body.String(), "iso-topology Studio") {
		t.Fatal("unsafe inventory page")
	}
	for _, test := range []struct {
		path, origin string
		code         int
	}{
		{"/api/network", "", 200}, {"/api/network", "cross-site", http.StatusForbidden}, {"/api/save", "", 404},
	} {
		q, _ := json.Marshal(map[string]string{"source": strings.Replace(string(src), "Build 02", "Changed", 1), "focus": "C17"})
		req := httptest.NewRequest("POST", test.path, bytes.NewReader(q))
		req.Header.Set("Content-Type", "application/json")
		if test.origin != "" {
			req.Header.Set("Sec-Fetch-Site", test.origin)
		}
		w = httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != test.code || test.code == 200 && !strings.Contains(w.Body.String(), "Changed") {
			t.Fatalf("preview %v, status %d", test, w.Code)
		}
	}
	saved, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(saved, src) {
		t.Fatal("wrote to source")
	}
}
