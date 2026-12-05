package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/input"
	"github.com/NexusFox88/iso-topology/internal/nodecraft"
	"github.com/NexusFox88/iso-topology/meshasset"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestModelD2PortableAppearance(t *testing.T) {
	source := []byte("# authored note\r\ndirection: right\r\nplatform: { api: API; db: {shape: cylinder} }\r\nplatform.api -> platform.db: query\r\n")
	original, _, err := iso.RenderSource("d2", source)
	if err != nil || original == "" {
		t.Fatal(err)
	}
	asset, _ := nodecraft.Builtin("gateway")
	raw, _ := json.Marshal(asset)
	apply := func(src []byte, id, value string) []byte {
		t.Helper()
		out, e := iso.ApplyOpText("d2", src, iso.EditOp{Kind: "set-appearance", ID: id, Fields: map[string]string{"asset": value}})
		if e != nil {
			t.Fatal(e)
		}
		return out
	}
	changed := apply(source, "platform.api", string(raw))
	meta, body, err := input.ReadD2Appearances(changed)
	if err != nil || !bytes.Equal(body, source) || len(meta.Assets) != 1 {
		t.Fatal("source or asset lost", err)
	}
	twice := apply(changed, "platform.db", string(raw))
	meta, _, _ = input.ReadD2Appearances(twice)
	if len(meta.Assets) != 1 || len(meta.Nodes) != 2 {
		t.Fatal("shared model not deduplicated")
	}
	doc, err := iso.LoadInput(context.Background(), "d2", changed, iso.LayoutDagre)
	if err != nil {
		t.Fatal(err)
	}
	m, _ := asset.Decode(meshasset.Limits{})
	size := m.Size()
	var find func([]*iso.CompositePart) *iso.CompositePart
	find = func(parts []*iso.CompositePart) *iso.CompositePart {
		for _, p := range parts {
			if p.ID == "platform.api" {
				return p
			}
			if q := find(p.Parts); q != nil {
				return q
			}
		}
		return nil
	}
	node := find(doc.Scene().Parts)
	if node == nil || node.Style.Text.Color == "" || node.Style.Text.Color == "#FFFFFF" {
		t.Fatal("D2 model caption has no readable ink")
	}
	if math.Abs(node.Geom.W/node.Geom.H-size[0]/size[2]) > 1e-6 {
		t.Fatal("model was stretched to legacy D2 extrusion")
	}
	for _, issue := range iso.Validate(doc) {
		if strings.Contains(issue.Message, "unknown anchor") || strings.Contains(issue.Message, "self-loop") {
			t.Fatalf("qualified D2 endpoint misread: %+v", issue)
		}
	}
	result, err := iso.DesignScene(doc, iso.DesignOptions{})
	if err != nil || !strings.Contains(result.Scene.SVG, "data:image/png;base64,") {
		t.Fatal("model not drawn", err)
	}
	if !strings.Contains(result.Scene.SVG, `data-from="platform.api"`) || !strings.Contains(result.Scene.SVG, `data-to="platform.db"`) {
		t.Fatal("nested connector lost its actual endpoints")
	}
	encoded, _ := json.Marshal(iso.DesignProject{Version: 1, Format: "d2", Source: string(changed), State: result.State})
	reopened, err := iso.ParseDesignProject(encoded)
	if err != nil || reopened.Source != string(changed) {
		t.Fatal("project lost source", err)
	}
	savedDoc, err := iso.LoadInput(context.Background(), reopened.Format, []byte(reopened.Source), iso.LayoutDagre)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := iso.DesignScene(savedDoc, iso.DesignOptions{Previous: &reopened.State})
	if err != nil || saved.Scene.SVG != result.Scene.SVG {
		t.Fatal("reopen changed drawing", err)
	}
	reset := apply(changed, "platform.api", "")
	resetSVG, _, _ := iso.RenderSource("d2", reset)
	if resetSVG != original {
		t.Fatal("reset changed ordinary drawing")
	}
	meta, body, _ = input.ReadD2Appearances(reset)
	if len(meta.Assets) != 1 || len(meta.Nodes) != 0 || !bytes.Equal(body, source) {
		t.Fatal("reset lost reusable asset or original body")
	}
	if _, err := iso.CompileD2(context.Background(), string(changed), iso.LayoutDagre); err != nil {
		t.Fatal("annotated source is not standard D2", err)
	}
	for _, id := range []string{"missing", "platform"} {
		out, e := iso.ApplyOpText("d2", source, iso.EditOp{Kind: "set-appearance", ID: id, Fields: map[string]string{"asset": string(raw)}})
		if e == nil || !bytes.Equal(out, source) {
			t.Fatal("invalid target was not atomic", id)
		}
	}
	// A deleted node's resource stays available for undo but does not add a node.
	dormant := append(append([]byte(nil), changed[:len(changed)-len(source)]...), []byte("other: Other\n")...)
	missing, err := iso.LoadInput(context.Background(), "d2", dormant, iso.LayoutDagre)
	if err != nil || len(missing.Scene().Parts) != 1 {
		t.Fatal("dormant reference changed architecture", err)
	}
}

func TestModelD2MetadataRejectsCorruption(t *testing.T) {
	for _, header := range []string{"null", "{}", `{"version":2}`, `{"version":1,"extra":true}`, `{"version":1} {}`, `{"version":1,"nodes":{"api":{"asset":"missing"}}}`} {
		if _, err := iso.LoadInput(context.Background(), "d2", []byte(input.D2AppearancePrefix+header+"\napi: API\n"), iso.LayoutDagre); err == nil {
			t.Fatalf("accepted bad metadata %s", header)
		}
	}
	text := []byte("# ordinary comment\n# isotopo-node-appearances: not metadata\napi: API\n")
	_, body, err := input.ReadD2Appearances(text)
	if err != nil || !bytes.Equal(body, text) {
		t.Fatal("interpreted ordinary comment")
	}
}

// A mixed D2 scene has legacy browser-font labels, nested trays and long
// diagonal edges. None should eject an explicitly selected model's caption.
func TestModelD2MixedCaptionStaysLocal(t *testing.T) {
	source, err := os.ReadFile("tests/integration/testdata/design/model-d2-retrieval.d2")
	if err != nil {
		t.Fatal(err)
	}
	asset, err := nodecraft.Builtin("vector-index")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(asset)
	source, err = iso.ApplyOpText("d2", source, iso.EditOp{Kind: "set-appearance", ID: "retrieval.vector", Fields: map[string]string{"asset": string(raw)}})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := iso.LoadInput(context.Background(), "d2", source, iso.LayoutDagre)
	if err != nil {
		t.Fatal(err)
	}
	result := iso.RenderScene(doc)
	// Compare submitted geometry, including the image's transparent margin;
	// this is a locality regression, not a blanket claim of visual acceptance.
	pattern := regexp.MustCompile(`<g[^>]*data-part-id="retrieval.vector"[^>]*transform="translate\(([-0-9.]+) ([-0-9.]+)\)"[^>]*><image[^>]*width="([0-9.]+)" height="([0-9.]+)"`)
	m := pattern.FindStringSubmatch(result.SVG)
	if len(m) != 5 {
		t.Fatal("missing model image geometry")
	}
	v := make([]float64, 4)
	for i := range v {
		v[i], err = strconv.ParseFloat(m[i+1], 64)
		if err != nil {
			t.Fatal(err)
		}
	}
	found := false
	for _, label := range result.ScreenLabels {
		if label.PartID != "retrieval.vector" {
			continue
		}
		found = true
		b := label.Bounds
		dx := math.Max(0, math.Max(v[0]-b.X-b.Width, b.X-v[0]-v[2]))
		dy := math.Max(0, math.Max(v[1]-b.Y-b.Height, b.Y-v[1]-v[3]))
		if distance := math.Hypot(dx, dy); distance > 20 {
			t.Fatalf("caption lost model association: %.1fpx", distance)
		}
	}
	if !found {
		t.Fatal("model caption lost")
	}
}
