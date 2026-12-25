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
