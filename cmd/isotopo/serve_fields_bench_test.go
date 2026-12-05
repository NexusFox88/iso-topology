package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/nodecraft"
)

// Uses the 19-node/28-edge inference architecture with six explicit models.
// The timed operation is a field request after accepting a render, not rendering
// itself. Run with -run '^$' -bench BenchmarkStudioModelProjectFields -benchtime=3x.
func BenchmarkStudioModelProjectFields(b *testing.B) {
	source, err := os.ReadFile("../../development/visual-benchmarks/data-ai/disaggregated-inference.yaml")
	if err != nil {
		b.Fatal(err)
	}
	for _, item := range [][2]string{{"prefill_a", "accelerator"}, {"prefill_b", "accelerator"}, {"decode_a", "accelerator"}, {"decode_b", "accelerator"}, {"transfer", "gateway"}, {"prefix", "database"}} {
		asset, e := nodecraft.Builtin(item[1])
		if e != nil {
			b.Fatal(e)
		}
		raw, _ := json.Marshal(asset)
		source, e = iso.ApplyOpText("yaml", source, iso.EditOp{Kind: "set-appearance", ID: item[0], Fields: map[string]string{"asset": string(raw)}})
		if e != nil {
			b.Fatal(e)
		}
	}
	state := iso.LayoutState{Version: 1, Positions: map[string]iso.LayoutPosition{}}
	project, _ := json.Marshal(iso.DesignProject{Version: 1, Format: "yaml", Source: string(source), State: state})
	path := filepath.Join(b.TempDir(), "inference.isotopo.json")
	if err = os.WriteFile(path, project, 0600); err != nil {
		b.Fatal(err)
	}
	handler, err := studioHandler(path)
	if err != nil {
		b.Fatal(err)
	}
	request, _ := json.Marshal(map[string]any{"source": string(source), "previous": state})
	warm := httptest.NewRecorder()
	handler.ServeHTTP(warm, httptest.NewRequest("POST", "/api/render", bytes.NewReader(request)))
	if warm.Code != 200 {
		b.Fatal(warm.Code, warm.Body.String())
	}
	var rendered struct {
		State iso.LayoutState `json:"layout_state"`
	}
	if err = json.Unmarshal(warm.Body.Bytes(), &rendered); err != nil {
		b.Fatal(err)
	}
	request, _ = json.Marshal(map[string]any{"source": string(source), "previous": rendered.State})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("POST", "/api/fields?kind=node&id=transfer", bytes.NewReader(request)))
		if w.Code != 200 {
			b.Fatal(w.Code, w.Body.String())
		}
	}
}
