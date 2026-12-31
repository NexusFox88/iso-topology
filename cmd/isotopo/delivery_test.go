package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/cmd/internal/delivery"
)

func TestCheckedDeliveryReopenAndStaleStudio(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "scene.yaml")
	text := `# keep the comment
theme: {use: clean-light}
nodes:
  scene:
    shape: composite
    parts:
    - {id: app, shape: rectangle, label: Service}
    - {id: db, shape: cylinder, label: Orders}
    connectors:
    - {from: app, to: db, arrow: triangle, label: SQL}
`
	if e := os.WriteFile(src, []byte(text), 0600); e != nil {
		t.Fatal(e)
	}
	if e := designCommand([]string{"--readable", "--deliver", src, dir}); e != nil {
		t.Fatal(e)
	}
	load := func(path string) []byte {
		t.Helper()
		b, e := os.ReadFile(path)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	manifest := load(filepath.Join(dir, "current.json"))
	var result delivery.Snapshot
	if e := json.Unmarshal(manifest, &result); e != nil {
		t.Fatal(e)
	}
	out := filepath.Join(dir, result.Revision)
	if string(load(filepath.Join(out, "source.yaml"))) != text || len(result.Files) != 7 {
		t.Fatal("incomplete revision")
	}
	path := filepath.Join(dir, "work.isotopo.json")
	data := load(filepath.Join(out, "project.isotopo.json"))
	if e := os.WriteFile(path, data, 0600); e != nil {
		t.Fatal(e)
	}
	mux, e := studioHandler(path)
	if e != nil {
		t.Fatal(e)
	}
	submit := func(tag string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/project-delivery", nil)
		req.Header.Set("If-Match", tag)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w
	}
	if w := submit(studioFileTag(data)); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	published := filepath.Join(path+".exports", "current.json")
	before := load(published)
	if w := submit("stale"); w.Code != 412 || !bytes.Equal(load(published), before) {
		t.Fatal("stale tab published")
	}
	if !bytes.Equal(data, load(path)) {
		t.Fatal("export wrote working file")
	}
	if e := os.WriteFile(src, []byte(strings.Replace(text, "to: db", "to: missing", 1)), 0600); e != nil {
		t.Fatal(e)
	}
	if e := designCommand([]string{"--readable", "--deliver", src, dir}); e == nil || !strings.Contains(e.Error(), "missing") {
		t.Fatal(e)
	}
	if !bytes.Equal(manifest, load(filepath.Join(dir, "current.json"))) {
		t.Fatal("broken draft changed published revision")
	}
}

// Verify the public downloads through the same CLI entry point readers use.
// A successfully loaded project alone doesn't guarantee a shareable revision.
func TestReviewGuideProjects(t *testing.T) {
	root := filepath.Join("..", "..", "docs", "assets", "reading")
	for _, stem := range []string{"coding-agent", "orders", "orders-zh", "knowledge-base", "knowledge-base-zh", "answer-review", "answer-review-zh"} {
		t.Run(stem, func(t *testing.T) {
			out := t.TempDir()
			base := filepath.Join(root, stem)
			if err := designCommand([]string{"--deliver", base + ".isotopo.json", out}); err != nil {
				t.Fatal(err)
			}
			read := func(path string) []byte {
				t.Helper()
				b, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				return b
			}
			var current delivery.Snapshot
			if err := json.Unmarshal(read(filepath.Join(out, "current.json")), &current); err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(out, current.Revision)
			for name, suffix := range map[string]string{"topology.svg": ".svg", "plan.svg": "-plan.svg"} {
				if !bytes.Equal(read(filepath.Join(dir, name)), read(base+suffix)) {
					t.Errorf("%s differs from the public diagram", name)
				}
			}
			if len(read(filepath.Join(dir, "read.html"))) == 0 {
				t.Fatal("missing offline reader")
			}
		})
	}
}
