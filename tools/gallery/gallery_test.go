package gallery

import (
	"context"
	"encoding/json"
	iso "github.com/NexusFox88/iso-topology"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type galleryCase struct {
	ID, Category, Source, Image, SVG, Page, EditNode, Title string
	Featured                                                bool
}

func cases(t *testing.T) []galleryCase {
	t.Helper()
	b, e := os.ReadFile("catalog.json")
	if e != nil {
		t.Fatal(e)
	}
	// Explicit tag for the authored node identity used in each example's first edit.
	var raw []struct {
		ID, Category, Source, Image, SVG, Page, Title string
		EditNode                                      string `json:"edit_node"`
		Featured                                      bool
	}
	if e = json.Unmarshal(b, &raw); e != nil {
		t.Fatal(e)
	}
	out := []galleryCase{}
	for _, r := range raw {
		out = append(out, galleryCase{r.ID, r.Category, r.Source, r.Image, r.SVG, r.Page, r.EditNode, r.Title, r.Featured})
	}
	return out
}
func read(t *testing.T, p string) []byte {
	t.Helper()
	b, e := os.ReadFile(filepath.Join("../..", p))
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func load(t *testing.T, f string, b []byte) *iso.Document {
	t.Helper()
	d, e := iso.LoadInput(context.Background(), f, b, iso.LayoutDagre)
	if e != nil {
		t.Fatal(e)
	}
	return d
}
func label(d *iso.Document, id string) string {
	var found string
	var walk func([]*iso.CompositePart)
	walk = func(ps []*iso.CompositePart) {
		for _, p := range ps {
			if p.ID == id {
				found = p.Label
			}
			walk(p.Parts)
		}
	}
	walk(d.Scene().Parts)
	return found
}
func TestGalleryHasTwelveDistinctWorkingEntries(t *testing.T) {
	cs := cases(t)
	if len(cs) != 12 {
		t.Fatalf("want 12 curated cases, got %d", len(cs))
	}
	seen := map[string]bool{}
	category := map[string]int{}
	featured := map[string]int{}
	gallery := string(read(t, "docs/gallery.mdx"))
	guide := string(read(t, "docs/guides/start-from-gallery.mdx"))
	for _, c := range cs {
		if seen[c.ID] {
			t.Fatal("duplicate case", c.ID)
		}
		seen[c.ID] = true
		category[c.Category]++
		if c.Featured {
			featured[c.Category]++
		}
		if strings.Count(gallery, `data-case="`+c.ID+`"`) != 1 {
			t.Fatal("missing or duplicated card", c.ID)
		}
		for _, f := range []string{c.Source, "docs" + c.Image, "docs" + c.SVG, "docs" + c.Page + ".md"} {
			read(t, f)
		}
		if !strings.Contains(gallery, "/guides/start-from-gallery#"+c.ID) || !(strings.Contains(guide, `id="`+c.ID+`"`) || (strings.ReplaceAll(strings.ToLower(c.Title), " ", "-") == c.ID && strings.Contains(guide, "## "+c.Title))) {
			t.Fatal("missing agent entry", c.ID)
		}
		if !strings.Contains(guide, "https://raw.githubusercontent.com/NexusFox88/iso-topology/main/docs/assets/gallery/"+c.ID+"-agent.txt") {
			t.Fatal("plain-text request must use the published raw source URL", c.ID)
		}
		prompt := string(read(t, "docs/assets/gallery/"+c.ID+"-agent.txt"))
		if !strings.Contains(prompt, "/getting-started/01-install") || !strings.Contains(prompt, "/assets/gallery/"+c.ID) {
			t.Fatal("first-use task missing installation or source", c.ID)
		}
	}
	for _, name := range []string{"cloud", "applications", "data"} {
		if category[name] != 4 || featured[name] != 1 {
			t.Fatal("unbalanced collection", category, featured)
		}
	}
}
func TestGalleryTemplateEditsSurviveSavedSourceRoundTrip(t *testing.T) {
	for _, c := range cases(t) {
		t.Run(c.ID, func(t *testing.T) {
			format := "yaml"
			src := read(t, "docs/assets/gallery/"+c.ID+"."+format)
			canonical, _, err := iso.RenderSource(strings.TrimPrefix(filepath.Ext(c.Source), "."), read(t, c.Source))
			exported, _, exportErr := iso.RenderSource(format, src)
			if err != nil || exportErr != nil || canonical != exported {
				t.Fatal("template changes rendered source", err, exportErr)
			}
			before := load(t, format, src)
			if label(before, c.EditNode) == "" {
				t.Fatal("first-edit node missing", c.EditNode)
			}
			original, _, e := iso.RenderSource(format, src)
			if e != nil || original == "" {
				t.Fatal("original source does not render", e)
			}
			edited, e := iso.ApplyOpText(format, src, iso.EditOp{Kind: "set-field", Target: "node", ID: c.EditNode, Fields: map[string]string{"label": "Review version"}})
			if e != nil {
				t.Fatal(e)
			}
			after := load(t, format, edited)
			if label(after, c.EditNode) != "Review version" {
				t.Fatal("label edit not applied")
			}
			edges := func(d *iso.Document) []string {
				out := []string{}
				for _, c := range d.Scene().Connectors {
					out = append(out, c.From+"→"+c.To+":"+c.Label)
				}
				return out
			}
			if !reflect.DeepEqual(edges(before), edges(after)) {
				t.Fatal("label edit changed graph relationships")
			}
			svg, issues, e := iso.RenderSource(format, edited)
			if e != nil || svg == "" || svg == original {
				t.Fatal("edit did not produce a new SVG", e)
			}
			for _, i := range issues {
				if i.Severity == iso.SeverityError {
					t.Fatal(i)
				}
			}
			p := filepath.Join(t.TempDir(), "edited."+format)
			if e = os.WriteFile(p, edited, 0600); e != nil {
				t.Fatal(e)
			}
			reopened, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			again, _, e := iso.RenderSource(format, reopened)
			if e != nil || again != svg {
				t.Fatal("reopened source produced stale/different image", e)
			}
		})
	}
}
func TestNewCaseSemanticsAndValidation(t *testing.T) {
	names := []string{"saas-tenant-isolation", "webhook-failure-handling", "regional-recovery-normal", "regional-recovery-failover"}
	ds := map[string]*iso.Document{}
	for _, name := range names {
		d := load(t, "json", read(t, "docs/assets/cases/"+name+".json"))
		ds[name] = d
		if issues := iso.Validate(d); len(issues) > 0 {
			t.Fatalf("%s: %+v", name, issues)
		}
	}
	has := func(d *iso.Document, a, b string) bool {
		for _, e := range d.Scene().Connectors {
			if e.From == a && e.To == b {
				return true
			}
		}
		return false
	}
	saas := ds[names[0]]
	if has(saas, "app_a", "data_b") || has(saas, "app_b", "data_a") || !has(saas, "app_a", "data_a") || !has(saas, "app_b", "data_b") {
		t.Fatal("tenant data boundaries drifted")
	}
	hooks := ds[names[1]]
	for _, pair := range [][2]string{{"verify", "inbox"}, {"verify", "rejected"}, {"inbox", "worker"}, {"worker", "parked"}, {"worker", "applied"}} {
		if !has(hooks, pair[0], pair[1]) {
			t.Fatal("receipt/failure path lost", pair)
		}
	}
	normal, recovery := ds[names[2]], ds[names[3]]
	if !has(normal, "db_a", "db_b") || has(recovery, "db_a", "db_b") || has(recovery, "entry", "app_a") || !has(recovery, "entry", "app_b") {
		t.Fatal("recovery state retains stale traffic or replication")
	}
	var compare func([]*iso.CompositePart, []*iso.CompositePart)
	compare = func(a, b []*iso.CompositePart) {
		if len(a) != len(b) {
			t.Fatal("region membership changed")
		}
		for i := range a {
			if a[i].ID != b[i].ID || !reflect.DeepEqual(a[i].Offset, b[i].Offset) || !reflect.DeepEqual(a[i].Geom, b[i].Geom) {
				t.Fatal("state comparison moved a component", a[i].ID)
			}
			compare(a[i].Parts, b[i].Parts)
		}
	}
	compare(normal.Scene().Parts, recovery.Scene().Parts)
}
