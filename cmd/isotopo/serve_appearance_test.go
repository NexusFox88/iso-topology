package main

import (
	"bytes"
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/nodecraft"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStudioAppearancePortableAtomicEdit(t *testing.T) {
	const source = "# preserve architecture\nnodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: api, shape: rectangle, label: API}\n      - {id: db, shape: cylinder, label: Database}\n    connectors: [{from: api, to: db}]\n"
	doc, _ := iso.ParseYAML([]byte(source))
	first, err := iso.DesignScene(doc, iso.DesignOptions{})
	if err != nil {
		t.Fatal(err)
	}
	original, _ := json.Marshal(iso.DesignProject{Version: 1, Format: "yaml", Source: source, State: first.State})
	path := filepath.Join(t.TempDir(), "appearance.isotopo.json")
	os.WriteFile(path, original, 0600)
	handler, err := studioHandler(path)
	if err != nil {
		t.Fatal(err)
	}
	post := func(route string, body any, want int) []byte {
		t.Helper()
		encoded, _ := json.Marshal(body)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("POST", route, bytes.NewReader(encoded)))
		if w.Code != want {
			t.Fatalf("%s: %d %s", route, w.Code, w.Body.String())
		}
		return w.Body.Bytes()
	}
	post("/api/appearance", map[string]any{"source": source, "appearance": appearanceChange{Node: "api", Preset: "gateway"}}, 400)
	post("/api/appearance", map[string]any{"source": source, "previous": first.State, "appearance": appearanceChange{Node: "api", GLB: "invalid", Fields: map[string]string{"label": "Should not persist"}}}, 422)
	result := post("/api/appearance", map[string]any{"source": source, "previous": first.State, "appearance": appearanceChange{Node: "api", Preset: "gateway", Fields: map[string]string{"label": "Gateway"}}}, 200)
	var applied struct {
		Source string          `json:"yaml"`
		SVG    string          `json:"svg"`
		State  iso.LayoutState `json:"layout_state"`
	}
	if err := json.Unmarshal(result, &applied); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(applied.Source, "# preserve architecture") || !strings.Contains(applied.SVG, "data:image/png;base64,") {
		t.Fatal("missing portable model or source comments")
	}
	parsed, err := iso.ParseYAML([]byte(applied.Source))
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Assets) != 1 || parsed.Scene().Parts[0].Label != "Gateway" || parsed.Scene().Parts[0].Appearance == nil {
		t.Fatal("appearance and fields not applied together")
	}
	disk, _ := os.ReadFile(path)
	if !bytes.Equal(disk, original) {
		t.Fatal("preview wrote disk")
	}
	post("/api/save", map[string]any{"source": applied.Source, "previous": applied.State}, 200)
	saved, _ := os.ReadFile(path)
	project, err := iso.ParseDesignProject(saved)
	if err != nil {
		t.Fatal(err)
	}
	if project.Source != applied.Source {
		t.Fatal("save lost asset")
	}
	handler, err = studioHandler(path)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/topology.svg", nil))
	if w.Code != 200 || w.Body.String() != applied.SVG {
		t.Fatal("reopen changed model render")
	}
	reset := post("/api/appearance", map[string]any{"source": applied.Source, "previous": applied.State, "appearance": appearanceChange{Node: "api", Reset: true}}, 200)
	json.Unmarshal(reset, &applied)
	parsed, err = iso.ParseYAML([]byte(applied.Source))
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Scene().Parts[0].Appearance != nil || len(parsed.Assets) != 1 {
		t.Fatal("reset lost reusable asset or failed to reset")
	}
}

func TestStudioD2AppearanceSaveAndReopen(t *testing.T) {
	const source = "# architecture remains D2\napi: API\ndb: {shape: cylinder}\napi -> db: query\n"
	path := filepath.Join(t.TempDir(), "architecture.d2")
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	handler, err := studioHandler(path)
	if err != nil {
		t.Fatal(err)
	}
	fields := httptest.NewRecorder()
	handler.ServeHTTP(fields, httptest.NewRequest("POST", "/api/fields?kind=node&id=api", strings.NewReader(source)))
	if fields.Code != 200 || !strings.Contains(fields.Body.String(), `"appearance_editable":true`) {
		t.Fatal(fields.Code, fields.Body.String())
	}
	request, _ := json.Marshal(map[string]any{"source": source, "appearance": appearanceChange{Node: "api", Preset: "vector-index"}})
	applied := httptest.NewRecorder()
	handler.ServeHTTP(applied, httptest.NewRequest("POST", "/api/appearance", bytes.NewReader(request)))
	if applied.Code != 200 {
		t.Fatal(applied.Code, applied.Body.String())
	}
	var result struct {
		Source string `json:"yaml"`
		SVG    string `json:"svg"`
	}
	json.Unmarshal(applied.Body.Bytes(), &result)
	if !strings.HasSuffix(result.Source, source) || !strings.Contains(result.SVG, "data:image/png;base64,") {
		t.Fatal("D2 appearance did not render")
	}
	disk, _ := os.ReadFile(path)
	if string(disk) != source {
		t.Fatal("preview wrote source")
	}
	saved := httptest.NewRecorder()
	handler.ServeHTTP(saved, httptest.NewRequest("POST", "/api/save", strings.NewReader(result.Source)))
	if saved.Code != 200 {
		t.Fatal(saved.Code, saved.Body.String())
	}
	handler, err = studioHandler(path)
	if err != nil {
		t.Fatal(err)
	}
	reopened := httptest.NewRecorder()
	handler.ServeHTTP(reopened, httptest.NewRequest("GET", "/topology.svg", nil))
	if reopened.Code != 200 || reopened.Body.String() != result.SVG {
		t.Fatal("D2 appearance changed after reopen")
	}
}

func TestStudioAppearanceRestoresSavedBrief(t *testing.T) {
	a, err := nodecraft.Builtin("gateway")
	if err != nil {
		t.Fatal(err)
	}
	a.Recipe.Brief = "低矮机箱，三个接口；保留暖灰色材质"
	raw, _ := json.Marshal(a)
	for _, format := range []string{"yaml", "d2"} {
		t.Run(format, func(t *testing.T) {
			source := "nodes:\n  api: {shape: rectangle, label: API}\n"
			if format == "d2" {
				source = "api: API\n"
			}
			changed, err := iso.ApplyOpText(format, []byte(source), iso.EditOp{Kind: "set-appearance", ID: "api", Fields: map[string]string{"asset": string(raw)}})
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "source."+format)
			if err = os.WriteFile(path, changed, 0600); err != nil {
				t.Fatal(err)
			}
			handler, err := studioHandler(path)
			if err != nil {
				t.Fatal(err)
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest("POST", "/api/fields?kind=node&id=api", bytes.NewReader(changed)))
			var fields struct{ Appearance struct{ Brief string } }
			if response.Code != 200 {
				t.Fatal(response.Code, response.Body.String())
			}
			if err = json.Unmarshal(response.Body.Bytes(), &fields); err != nil {
				t.Fatal(err)
			}
			if fields.Appearance.Brief != a.Recipe.Brief {
				t.Fatal("description lost on reopen")
			}
			if strings.Contains(response.Body.String(), a.Recipe.Code) {
				t.Fatal("internal recipe leaked into the ordinary user fields")
			}
		})
	}
}
