package delivery

import (
	"encoding/json"
	"encoding/xml"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestReadingSheetsPreserveOccurrences(t *testing.T) {
	g := Graph{Nodes: []Node{{ID: "team", Label: "A & B"}, {ID: "input", Parent: "team", Label: strings.Repeat("评估 WWW/ ", 14)}, {ID: "out", Label: "</text><script>"}, {ID: "off"}}, Edges: []Edge{{From: "input", To: "out", Label: "start"}, {From: "input", To: "out", Label: "stop"}, {From: "out", To: "input", Label: "ack"}, {From: "out", To: "input", Arrow: "none"}}}
	for _, dark := range []bool{true, false} {
		files := map[string][]byte{"requirements.json": []byte("{}")}
		pages, err := pathSheets(g, []byte("frozen"), files, dark)
		if err != nil {
			t.Fatal(err)
		}
		var check coverage
		if err = json.Unmarshal(files["coverage.json"], &check); err != nil || check.Source != hashBytes([]byte("frozen")) {
			t.Fatal(err)
		}
		var nodes []string
		var edges []int
		for _, p := range pages {
			data := files[p.File]
			var svg struct {
				Lines []struct {
					From  string `xml:"data-from,attr"`
					To    string `xml:"data-to,attr"`
					Index int    `xml:"data-connector,attr"`
				} `xml:"g"`
			}
			if err := xml.Unmarshal(data, &svg); err != nil {
				t.Fatal(err)
			}
			if len(p.Edges) != len(svg.Lines) || !strings.Contains(string(files["details.md"]), p.File) || strings.Contains(string(data), "<script>") {
				t.Fatal(p)
			}
			for i, e := range svg.Lines {
				want := g.Edges[p.Edges[i]]
				if e.Index != p.Edges[i] || e.From != want.From || e.To != want.To {
					t.Fatal(e)
				}
			}
			nodes = append(nodes, p.Nodes...)
			edges = append(edges, p.Edges...)
		}
		if len(pages) >= len(g.Edges) || !slices.Equal(edges, []int{0, 1, 2, 3}) || !slices.Contains(nodes, "off") || !slices.Contains(nodes, "team") {
			t.Fatal(pages)
		}
		dir := filepath.Join(t.TempDir(), "a copy")
		tx, err := Begin(dir)
		if err != nil {
			t.Fatal(err)
		}
		rev, err := tx.publish(t.Context(), files, Snapshot{Checked: "requirements-to-source-to-scene"})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = Begin(dir); err != nil {
			t.Fatal(err)
		}
		if err = os.Remove(filepath.Join(dir, rev.Revision, pages[0].File)); err != nil {
			t.Fatal(err)
		}
		if _, err = Begin(dir); err == nil {
			t.Fatal("missing sheet accepted")
		}
	}
	g.Edges[0].To = "absent"
	if _, err := pathSheets(g, nil, map[string][]byte{}, false); err == nil {
		t.Fatal("missing endpoint accepted")
	}
}

func TestPlanCaptionMask(t *testing.T) {
	v := captionBoxes([]byte(`<svg viewBox="-20 -5 200 100"><g data-connector-label="4"><rect x="0" y="5" width="60" height="20"/></g><g><rect x="5" y="9" width="55" height="18"/></g></svg>`))
	if len(v) != 1 || v[0] != (captionBox{.1, .1, .3, .2}) {
		t.Fatal(v)
	}
}

func TestMobileRoutePickerTarget(t *testing.T) {
	// Native WebKit menulists ignore min-height at small font sizes.
	for _, marker := range []string{"appearance:none", "min-height:44px", "overflow-wrap:anywhere"} {
		if !strings.Contains(readerPage, marker) {
			t.Fatal("missing reader control behavior", marker)
		}
	}
}
