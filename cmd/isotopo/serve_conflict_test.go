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
)

func TestStudioSaveChecksTheRevisionOpenedByEachTab(t *testing.T) {
	for _, name := range []string{"network.yaml", "network.isotopo.json"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), name)
			initial := []byte("nodes:\n  api: {shape: rectangle, label: API}\n")
			source := string(initial)
			var project map[string]any
			if isStudioProject(name) {
				var err error
				initial, err = os.ReadFile("../../docs/assets/office-network/office-network.isotopo.json")
				if err != nil {
					t.Fatal(err)
				}
				if err = json.Unmarshal(initial, &project); err != nil {
					t.Fatal(err)
				}
				source = project["source"].(string)
			}
			if err := os.WriteFile(path, initial, 0600); err != nil {
				t.Fatal(err)
			}
			h, err := studioHandler(path)
			if err != nil {
				t.Fatal(err)
			}
			request := func(method, route, tag, body string, status int) *httptest.ResponseRecorder {
				t.Helper()
				req := httptest.NewRequest(method, route, strings.NewReader(body))
				if tag != "" {
					req.Header.Set("If-Match", tag)
				}
				w := httptest.NewRecorder()
				h.ServeHTTP(w, req)
				if w.Code != status {
					t.Fatalf("%s: %d, want %d: %.160s", route, w.Code, status, w.Body.String())
				}
				return w
			}
			save := func(tag, label string, status int) string {
				t.Helper()
				draft := "# " + label + "\n" + source
				if project != nil {
					data, err := json.Marshal(map[string]any{"source": draft, "previous": project["layout_state"]})
					if err != nil {
						t.Fatal(err)
					}
					draft = string(data)
				}
				return request("POST", "/api/save?format=yaml", tag, draft, status).Header().Get("ETag")
			}
			first := request("GET", "/api/source", "", "", 200).Header().Get("ETag")
			html := request("GET", "/", "", "", 200).Body.String()
			if first == "" || !strings.Contains(html, `<meta name="isotopo-file" content=`+first+`>`) {
				t.Fatal("page and file do not share a revision")
			}
			next := save(first, "tab one", 200)
			if next == "" || first == next {
				t.Fatal("successful save must advance the revision")
			}
			save(first, "stale tab", http.StatusPreconditionFailed)
			if w := request("GET", "/api/source", "", "", 200); w.Header().Get("ETag") != next || !strings.Contains(w.Body.String(), "tab one") {
				t.Fatal("stale write overwrote tab one")
			}
			latest := save(next, "tab one again", 200)
			// Even a source-preserving rewrite of a project must invalidate its old tag.
			external := append(bytes.Clone(initial), '\n')
			if err := os.WriteFile(path, external, 0600); err != nil {
				t.Fatal(err)
			}
			save(latest, "stale draft", http.StatusPreconditionFailed)
			if disk, err := os.ReadFile(path); err != nil || !bytes.Equal(disk, external) {
				t.Fatal("external write was lost")
			}
			save("", "legacy client", 200)
		})
	}
}
