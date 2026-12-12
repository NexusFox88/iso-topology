package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/input"
	"regexp"
	"strings"
	"testing"
)

const nativeAssembly = `{"finish":"soft","parts":[{"id":"body","inset":[0,0,4],"bevel":3},{"id":"base","fixed":[0,0,4],"material":"inset","bevel":1},{"id":"cap","fixed":[0,0,4],"align":[0,0,1],"material":"accent","bevel":1}]}`

func TestAssemblyContinuousEditsAndSourceOwnership(t *testing.T) {
	src := []byte(`# preserved comment
nodes:
  scene:
    shape: composite
    layout: {mode: auto}
    parts:
      - {id: a, shape: rectangle, label: "Request intake"}
      - {id: b, shape: cylinder, label: "Durable state"}
      - {id: c, shape: rectangle, label: "Event processing"}
    connectors:
      - {from: a, to: b, arrow: triangle, label: write}
      - {from: b, to: c, arrow: triangle, label: read}
      - {from: c, to: a, arrow: triangle, label: feedback}
`)
	ordinary, err := iso.ParseYAML(src)
	if err != nil {
		t.Fatal(err)
	}
	old := iso.RenderScene(ordinary).SVG
	for _, id := range []string{"a", "b", "c"} {
		src, err = iso.ApplyOpText("yaml", src, iso.EditOp{Kind: "set-appearance", ID: id, Fields: map[string]string{"assembly": nativeAssembly}})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, fields := range []map[string]string{
		{"geom.w": "220", "geom.d": "150", "geom.h": "64"},
		{"appearance.assembly.finish": "matte", "appearance.assembly.accent": "#79709B"},
		{"label": "Request intake and retry"},
		{"appearance.assembly.highlights": "false", "appearance.assembly.shadow": "false"},
		{"appearance.assembly.highlights": "true", "appearance.assembly.shadow": "true"},
	} {
		src, err = iso.ApplyOpText("yaml", src, iso.EditOp{Kind: "set-field", Target: "node", ID: "a", Fields: fields})
		if err != nil {
			t.Fatal(err)
		}
		doc, err := iso.ParseYAML(src)
		if err != nil {
			t.Fatal(err)
		}
		before, _ := json.Marshal(doc)
		draw := iso.RenderScene(doc)
		if len(draw.Errors) > 0 || len(draw.Routes) != 3 {
			t.Fatalf("lost geometry/connections: %v %d", draw.Errors, len(draw.Routes))
		}
		after, _ := json.Marshal(doc)
		if string(before) != string(after) {
			t.Fatal("render mutated source")
		}
		reopened, err := iso.ParseYAML(after)
		if err != nil {
			t.Fatal(err)
		}
		if iso.RenderScene(reopened).SVG != draw.SVG {
			t.Fatal("saved declaration did not replay")
		}
	}
	if !strings.Contains(string(src), "# preserved comment") {
		t.Fatal("lost comment")
	}
	if iso.RenderScene(ordinary).SVG != old {
		t.Fatal("ordinary scene changed")
	}
	before := string(src)
	rejected, err := iso.ApplyOpText("yaml", src, iso.EditOp{Kind: "set-field", Target: "node", ID: "a", Fields: map[string]string{"geom.h": "3"}})
	if err == nil || string(rejected) != before {
		t.Fatal("invalid resize did not roll back")
	}
	for _, id := range []string{"a", "b", "c"} {
		src, err = iso.ApplyOpText("yaml", src, iso.EditOp{Kind: "set-appearance", ID: id})
		if err != nil {
			t.Fatal(err)
		}
	}
	if strings.Contains(string(src), "assembly") {
		t.Fatal("reset retained native appearance")
	}
}

func TestAssemblyD2AndJSONHandoff(t *testing.T) {
	for _, tc := range []struct{ format, source, id string }{
		{"d2", "# keep original\ndirection: right\na: Intake\nb: Storage\na -> b: write\n", "a"},
		{"json", `{"nodes":{"a":{"shape":"rectangle","label":"Intake"}}}`, "a"},
	} {
		t.Run(tc.format, func(t *testing.T) {
			out, e := iso.ApplyOpText(tc.format, []byte(tc.source), iso.EditOp{Kind: "set-appearance", ID: tc.id, Fields: map[string]string{"assembly": nativeAssembly}})
			if e != nil {
				t.Fatal(e)
			}
			d, e := iso.LoadInput(context.Background(), tc.format, out, iso.LayoutDagre)
			if e != nil {
				t.Fatal(e)
			}
			if s := iso.RenderScene(d); len(s.Errors) > 0 || s.SVG == "" {
				t.Fatal("assembly did not render", s.Errors)
			}
			if tc.format == "d2" {
				_, body, e := input.ReadD2Appearances(out)
				if e != nil || !bytes.Equal(body, []byte(tc.source)) {
					t.Fatal("D2 body changed", e)
				}
			}
			reset, e := iso.ApplyOpText(tc.format, out, iso.EditOp{Kind: "set-appearance", ID: tc.id})
			if e != nil {
				t.Fatal(e)
			}
			if strings.Contains(string(reset), `"assembly"`) {
				t.Fatal("reset retained appearance")
			}
		})
	}
}

func TestAssemblyCaptionIconsAndUnsupportedContent(t *testing.T) {
	src := []byte(`nodes:
  item:
    shape: rectangle
    label: Request intake
    icon: iso://brand/postgres
    appearance:
      assembly:
        label: surface
        parts: [{id: body, bevel: 3}]
`)
	doc, e := iso.ParseYAML(src)
	if e != nil {
		t.Fatal(e)
	}
	scene := iso.RenderScene(doc)
	if len(scene.Errors) > 0 || !strings.Contains(scene.SVG, `data-caption-icon="1"`) || !strings.Contains(scene.SVG, ">Request intake</text>") {
		t.Fatal("native icon/title lost", scene.Errors)
	}
	invalid := strings.Replace(string(src), "    icon:", "    content: {header: Keep this data}\n    icon:", 1)
	if _, e := iso.ParseYAML([]byte(invalid)); e == nil || !strings.Contains(e.Error(), "structured face content") {
		t.Fatal("silently accepted content that cannot be painted", e)
	}
}

func TestAssemblyMultilineFallbackPreservesEveryLine(t *testing.T) {
	src := []byte("nodes:\n  item:\n    shape: rectangle\n    label: \"请求入口\\nRequest intake\"\n    appearance:\n      assembly:\n        label: surface\n        parts: [{id: body}]\n")
	doc, e := iso.ParseYAML(src)
	if e != nil {
		t.Fatal(e)
	}
	svg := iso.RenderScene(doc).SVG
	if !strings.Contains(svg, ">请求入口</text>") || !strings.Contains(svg, ">Request intake</text>") {
		t.Fatal("fallback collapsed multilingual lines")
	}
}

func TestAssemblyCaptionKeepsAuthoredInkReadableOnDarkCanvas(t *testing.T) {
	src := []byte(`canvas: {background: "#121916"}
nodes:
  scene:
    shape: composite
    parts:
      - {id: a, shape: rectangle, label: Caption, style: {text: {color: "#24362B"}}, appearance: {assembly: {label: screen, parts: [{id: body}]}}}
`)
	doc, err := iso.ParseYAML(src)
	if err != nil {
		t.Fatal(err)
	}
	r := iso.RenderScene(doc)
	if len(r.Errors) > 0 {
		t.Fatal(r.Errors)
	}
	if !strings.Contains(r.SVG, `fill="#24362B"`) || !regexp.MustCompile(`<rect[^>]*fill="#FCFCFA"`).MatchString(r.SVG) {
		t.Fatalf("native caption lost authored ink or contrasting backplate: %v", regexp.MustCompile(`<(?:rect|text)[^>]*>`).FindAllString(r.SVG, -1))
	}
}
