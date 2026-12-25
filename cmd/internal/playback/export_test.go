package playback

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/motion"
)

func TestSceneExport(t *testing.T) {
	read := func(path string) []byte {
		t.Helper()
		b, err := os.ReadFile("../../../" + path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	for _, tc := range []struct {
		score, diagram string
		at             int
	}{{"sql", "langchain-sql-agent", 4400}, {"aws", "aws-ingress", 2000}, {"gcp", "gcp-sensors", 4350}} {
		data := read("docs/assets/field-notes/" + tc.diagram + ".isotopo.json")
		score := read("samples/motion/" + tc.score + ".motion.yaml")
		for _, view := range []string{"iso", "top"} {
			t.Run(tc.score+view, func(t *testing.T) {
				ctx := context.Background()
				opts := Options{Projection: view}
				a, err := Prepare(ctx, data, score, opts)
				if err != nil {
					t.Fatal(err)
				}
				if err = a.Export(ctx, []int{tc.at}); err != nil {
					t.Fatal(err)
				}
				b, err := Prepare(ctx, data, score, opts)
				if err != nil {
					t.Fatal(err)
				}
				if err = b.Export(ctx, []int{tc.at}); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(a.Files["manifest.json"], b.Files["manifest.json"]) {
					t.Fatal("non-repeatable export")
				}
				for name, raw := range a.Files {
					if !strings.HasSuffix(name, ".svg") {
						continue
					}
					if bytes.Contains(raw, []byte("<animate")) != (name == "diagram.motion.svg") {
						t.Error("unwanted animation", name)
					}
					d := xml.NewDecoder(bytes.NewReader(raw))
					for {
						tok, err := d.Token()
						if err == io.EOF {
							break
						}
						if err != nil {
							t.Fatal(err)
						}
						if x, ok := tok.(xml.StartElement); ok && x.Name.Local == "script" {
							t.Fatal(name)
						}
					}
				}
				if tc.score != "sql" {
					return
				}
				events := a.Report.Timeline.Events
				if events[3].End != 3850 || events[4].Start != 4850 {
					t.Fatal(events)
				}
				var p map[string]any
				if err := json.Unmarshal(data, &p); err != nil {
					t.Fatal(err)
				}
				p["source"] = strings.Replace(p["source"].(string), "Check", "Compile", 1)
				renamed, _ := json.Marshal(p)
				if _, err := Prepare(ctx, renamed, score, opts); err != nil {
					t.Fatal(err)
				}
				if _, err := Prepare(ctx, data, bytes.ReplaceAll(score, []byte("check"), []byte("lost")), opts); err == nil {
					t.Fatal("missing ref")
				}
			})
		}
	}
}

func TestPlayerPathIdentity(t *testing.T) {
	o := &Output{labels: partNames{"a": "API", "b": "Proxy", "c": "DB", "copy": "Proxy"}}
	first := motion.Event{Effect: "dashes", Caption: "A request", From: "a.port-right", To: "b.port-left", Node: "b", End: 500, Until: 700}
	second := first
	second.From, second.To, second.Node = "b.port-right", "c.port-left", "c"
	for _, tc := range []struct {
		name        string
		change      func(*motion.Event)
		left, right string
	}{
		{"chain", func(e *motion.Event) {}, "API → Proxy → DB", ""},
		{"namesake", func(e *motion.Event) { e.From = "copy.port-right" }, "API → Proxy", "Proxy → DB"},
		{"parallel", func(e *motion.Event) { e.From = "a" }, "API → Proxy", "API → DB"},
		{"arrival", func(e *motion.Event) { e.End++ }, "API → Proxy", "Proxy → DB"},
		{"duration", func(e *motion.Event) { e.Until++ }, "API → Proxy", "Proxy → DB"},
		{"start", func(e *motion.Event) { e.Start++ }, "API → Proxy", "Proxy → DB"},
		{"narration", func(e *motion.Event) { e.Caption = "A different request" }, "API → Proxy", "Proxy → DB"},
		{"effect", func(e *motion.Event) { e.Effect = "cube" }, "API → Proxy", "Proxy → DB"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			next := second
			tc.change(&next)
			v := o.playerScene("", motion.Timeline{Events: []motion.Event{first, next}})
			if v.Steps[0].Label != tc.left || v.Steps[1].Label != tc.right || v.Steps[1].Target != "c" {
				t.Fatalf("unexpected readout: %#v", v.Steps)
			}
		})
	}
}

func TestPlayerEscapesRouteLabel(t *testing.T) {
	o := &Output{labels: partNames{"a": "API", "b": "x\"><img src=x>"}}
	v := o.playerScene("", motion.Timeline{Events: []motion.Event{{From: "a", To: "b", Node: "b"}}})
	var buf bytes.Buffer
	if err := player.Execute(&buf, playlist{sceneView: v}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "<img src=x>") || !strings.Contains(buf.String(), "API → x&#34;&gt;&lt;img src=x&gt;") {
		t.Fatal("unescaped or missing endpoint label")
	}
}
