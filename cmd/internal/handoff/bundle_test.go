package handoff

import (
	"bytes"
	"context"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func sample(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../../../docs/assets/" + name + ".isotopo.json")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestDelivery(t *testing.T) {
	for _, tc := range []struct {
		file, from, to string
		path           []int
	}{
		{"solutions/fabric", "spine_a", "leaf_a", []int{0}},
		{"solutions/store-pilot", "edge", "lane2", []int{1, 4}},
		{"read-routing/replica", "reports", "replica", []int{2}},
		{"field-notes/langchain-sql-agent", "", "", nil},
		{"field-notes/langchain-multi-agent", "user", "rules", []int{0, 2, 4}},
		{"field-notes/langchain-multi-agent", "user", "lookup", []int{0, 1, 3}},
		{"studio-handoff/orders", "client", "primary", []int{0, 1}},
	} {
		t.Run(tc.file, func(t *testing.T) {
			data := sample(t, tc.file)
			opts := Options{Version: "test", Selection: Selection{From: tc.from, To: tc.to}}
			b, err := Build(context.Background(), data, opts)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(b.Manifest.Path, tc.path) {
				t.Fatalf("path %v", b.Manifest.Path)
			}
			if !bytes.Equal(data, b.Files["project.isotopo.json"]) {
				t.Fatal("project changed")
			}
			if !reflect.DeepEqual(b.Manifest.Views["iso"].Inventory, b.Manifest.Views["top"].Inventory) {
				t.Fatal("different projections")
			}
			if tc.path != nil {
				for _, mode := range []string{"iso", "top"} {
					svg := b.Files[mode+"-focus.svg"]
					if !bytes.Contains(svg, []byte(`opacity="0.24"`)) {
						t.Error(mode, "missing muted context")
					}
					d := xml.NewDecoder(bytes.NewReader(svg))
					for {
						_, err := d.Token()
						if err == io.EOF {
							break
						}
						if err != nil {
							t.Fatal(err)
						}
					}
				}
			}
			dir := filepath.Join(t.TempDir(), "out")
			if err = b.Write(dir); err != nil {
				t.Fatal(err)
			}
			if err = b.Write(dir); err == nil {
				t.Fatal("clobbered output")
			}
			next, err := Build(context.Background(), data, opts)
			if err != nil {
				t.Fatal(err)
			}
			if err = next.Check(dir); err != nil {
				t.Fatal(err)
			}
			if tc.file == "solutions/store-pilot" {
				for _, name := range []string{"top.svg", "iso.svg", "manifest.json", "project.isotopo.json"} {
					restore := b.Files[name]
					corrupted := append([]byte{}, restore...)
					corrupted[len(corrupted)/2] ^= 1
					if err = os.WriteFile(filepath.Join(dir, name), corrupted, 0600); err != nil {
						t.Fatal(err)
					}
					if next.Check(dir) == nil {
						t.Error("accepted stale", name)
					}
					if err = os.WriteFile(filepath.Join(dir, name), restore, 0600); err != nil {
						t.Fatal(err)
					}
				}
				other, err := Build(context.Background(), sample(t, "solutions/store-current"), Options{})
				if err != nil {
					t.Fatal(err)
				}
				if err = os.WriteFile(filepath.Join(dir, "top.svg"), other.Files["top.svg"], 0600); err != nil {
					t.Fatal(err)
				}
				if next.Check(dir) == nil {
					t.Fatal("accepted old view")
				}
			}
		})
	}
}

func TestRouteChoice(t *testing.T) {
	a := Inventory{Edges: []Edge{{0, "a.port-right", "b.port-left"}, {1, "b", "c"}, {2, "c", "a"}, {3, "b", "c"}, {4, "d", "e"}}}
	for _, tc := range []struct {
		from, to string
		path     []int
		want     string
	}{
		{"a", "b", nil, ""}, {"a", "c", nil, "multiple"}, {"c", "c", nil, "distinct"}, {"e", "d", nil, "no directed"},
		{"a", "c", []int{0, 3}, ""}, {"a", "a", []int{0, 1, 2}, ""}, {"a", "c", []int{0, 2}, "must start"}, {"a", "c", []int{9}, "unknown"}, {"a", "c", []int{0}, "ends at"},
	} {
		path, err := a.Resolve(Selection{tc.from, tc.to, tc.path})
		if tc.want == "" {
			if err != nil || len(path) == 0 {
				t.Errorf("%+v: %v", tc, err)
			}
		} else if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%+v: %v", tc, err)
		}
	}
}

func TestStagingFailure(t *testing.T) {
	dir := t.TempDir()
	b := Bundle{Files: map[string][]byte{"top.svg": {}, "../escape": {}}}
	if err := b.Write(filepath.Join(dir, "out")); err == nil {
		t.Fatal("failed to reject invalid artifact")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("partial output: %v %v", entries, err)
	}
}

func TestProjectionLocator(t *testing.T) {
	for _, test := range []struct {
		sample string
		turn   bool
	}{{"solutions/store-current", true}, {"solutions/store-pilot", true}, {"studio-handoff/orders", false}} {
		b, err := Build(context.Background(), sample(t, test.sample), Options{})
		if err != nil {
			t.Fatal(err)
		}
		if len(b.Files["views.html"]) == 0 {
			t.Error(test.sample, "missing locator")
		}
		svg, ok := b.Files["turn.svg"]
		if ok != test.turn {
			t.Fatalf("%s: unexpected continuous view: %v", test.sample, ok)
		}
		if ok && (bytes.Count(svg, []byte(`data-part-id="lane2"`)) != 31 || bytes.Count(svg, []byte(`data-connector="4"`)) != 31 || bytes.Contains(svg, []byte("<script"))) {
			t.Fatal("missing frames or script")
		}
	}
}
