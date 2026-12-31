package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/cmd/internal/delivery"
	"github.com/NexusFox88/iso-topology/internal/editing"
)

func TestStudioRequirementProposalIsReadOnly(t *testing.T) {
	inventory, err := delivery.Seal([]byte(`brief: "Upload → Worker → Index"
nodes: [{id: a, label: Upload}, {id: b, label: Worker}, {id: c, label: Index}]
`), nil)
	if err != nil {
		t.Fatal(err)
	}
	src := `nodes:
  scene:
    shape: composite
    parts:
      - {id: a, shape: rectangle, label: Upload}
      - {id: b, shape: rectangle, label: Worker}
      - {id: c, shape: rectangle, label: Index}
    connectors:
      - {from: a, to: b} # original
`
	d, err := iso.ParseYAML([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	result, err := iso.DesignScene(d, editing.CheckedProjectOptions(d, iso.DesignOptions{}))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(&iso.DesignProject{Version: 1, Format: "yaml", Source: src, State: result.State})
	if err != nil {
		t.Fatal(err)
	}
	disk, err := delivery.WithContract(raw, &inventory)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "work.isotopo.json")
	if err := os.WriteFile(path, disk, 0600); err != nil {
		t.Fatal(err)
	}
	h := studioProjectRequests(studioRequirements(path, "yaml"), "yaml")
	ask := func(digest, source string, status int) []byte {
		t.Helper()
		body, err := json.Marshal(map[string]any{"source": source, "previous": result.State})
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(http.MethodPost, "/api/requirements", bytes.NewReader(body))
		r.Header.Set("X-Requirements", digest)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("status %d: %s", w.Code, w.Body.String())
		}
		return w.Body.Bytes()
	}
	ask("stale", src, 409)
	type proposal struct {
		Source string
		Added  []int
	}
	var fix, again proposal
	if err := json.Unmarshal(ask(inventory.Digest, src, 200), &fix); err != nil || len(fix.Added) != 1 || !bytes.HasPrefix([]byte(fix.Source), []byte(src)) {
		t.Fatalf("unexpected proposal %v %v", fix, err)
	}
	if err := json.Unmarshal(ask(inventory.Digest, fix.Source, 200), &again); err != nil || len(again.Added) != 0 || again.Source != "" {
		t.Fatalf("second patch %v %v", again, err)
	}
	if now, err := os.ReadFile(path); err != nil || !bytes.Equal(disk, now) {
		t.Fatal("preview changed the saved project")
	}
}
