package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBundleCommand(t *testing.T) {
	source := "../../docs/assets/solutions/store-pilot.isotopo.json"
	dir := filepath.Join(t.TempDir(), "output")
	run := func(extra ...string) error { return bundleCommand(append([]string{source, dir}, extra...), io.Discard) }
	t.Setenv("ISOTOPO_RASTERIZER", filepath.Join(t.TempDir(), "no-such-tool"))
	if err := run("--png"); err == nil || !strings.Contains(err.Error(), "resvg") {
		t.Fatal(err)
	}
	if _, err := os.Lstat(dir); !os.IsNotExist(err) {
		t.Fatal("failed export left a partial output")
	}
	if err := run("--from", "edge", "--to", "lane2"); err != nil {
		t.Fatal(err)
	}
	if err := run("--check", "--edges", "1,4"); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"--check"}, {"--check", "--edges", "0,2"}, {"--edges", "-1"}, {"--to"}, {"--bad"}} {
		if err := run(args...); err == nil {
			t.Error("accepted", args)
		}
	}
}

func TestBundleDownloadRequiresCurrentPreview(t *testing.T) {
	src, err := os.ReadFile("../../docs/assets/studio-handoff/orders.isotopo.json")
	if err != nil {
		t.Fatal(err)
	}
	body := map[string]any{"project": json.RawMessage(src)}
	request := func(want int) []byte {
		t.Helper()
		b, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", "/api/bundle", bytes.NewReader(b))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		studioBundle(w, r)
		if w.Code != want {
			t.Fatalf("got %d, want %d: %.100s", w.Code, want, w.Body.String())
		}
		return w.Body.Bytes()
	}
	var preview struct{ Revision string }
	if err := json.Unmarshal(request(200), &preview); err != nil || preview.Revision == "" {
		t.Fatal("missing preview")
	}
	body["approved"] = preview.Revision
	a := request(200)
	if !bytes.HasPrefix(a, []byte("PK")) || !bytes.Equal(a, request(200)) {
		t.Fatal("unstable ZIP")
	}
	body["note"] = "newer change"
	request(409)
	body["path"] = "/tmp/source"
	request(400)
}
