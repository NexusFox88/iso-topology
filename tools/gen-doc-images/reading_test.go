package main

import (
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
	"unicode"

	iso "github.com/NexusFox88/iso-topology"
	"golang.org/x/image/font/sfnt"
)

// The two translations can choose different crossing pairs. Follow the
// actual wires in each download, then perform the edit described in the guide.
func TestReadingOverpassWalkthrough(t *testing.T) {
	t.Chdir("../..")
	bridge := regexp.MustCompile(`data-overpass="([0-9]+):[0-9]+/([0-9]+):`)
	for _, tc := range []struct{ name, lower, upper string }{
		{"telemetry", "orders->metrics", "payments->monitor"},
		{"telemetry-zh", "orders->logs", "catalog->metrics"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := "docs/assets/reading/" + tc.name
			p, err := iso.ParseDesignProject(read(base + ".isotopo.json"))
			if err != nil {
				t.Fatal(err)
			}
			doc, err := iso.ParseYAML([]byte(p.Source))
			if err != nil {
				t.Fatal(err)
			}
			opts := iso.DesignOptions{Previous: &p.State}
			result, err := iso.DesignScene(doc, opts)
			if err != nil {
				t.Fatal(err)
			}
			matches := bridge.FindAllStringSubmatch(result.Scene.SVG, -1)
			edges := doc.Scene().Connectors
			if len(matches) != 1 || len(edges) != 9 {
				t.Fatalf("expected one overpass and nine links, got %d and %d", len(matches), len(edges))
			}
			lower, _ := strconv.Atoi(matches[0][1])
			upper, _ := strconv.Atoi(matches[0][2])
			name := func(c *iso.Connector) string { return c.From + "->" + c.To }
			if lower >= len(edges) || upper >= len(edges) || name(edges[lower]) != tc.lower || name(edges[upper]) != tc.upper {
				t.Fatalf("crossing no longer matches the walkthrough: %v", matches)
			}
			src, _, err := iso.ApplyDesignOpText(p.Format, []byte(p.Source), iso.EditOp{Kind: "delete", Target: "edge", CI: upper}, opts)
			if err != nil {
				t.Fatal(err)
			}
			edited, err := iso.ParseYAML(src)
			if err != nil {
				t.Fatal(err)
			}
			left := edited.Scene().Connectors
			if len(left) != 8 {
				t.Fatalf("%d links after deletion", len(left))
			}
			for i, c := range left {
				prev := i
				if i >= upper {
					prev++
				}
				if name(c) != name(edges[prev]) {
					t.Fatalf("unexpected remaining edge %s", name(c))
				}
			}
		})
	}
}

// The review worker has no system fonts. Check rendered labels, not just the
// source text, so a missing character can't pass as a visible tofu box.
func TestReadingExampleCJKCoverage(t *testing.T) {
	font, err := sfnt.Parse(reviewCJK)
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob("../../docs/assets/reading/*-zh*.svg")
	if err != nil || len(files) == 0 {
		t.Fatal("missing Chinese diagram examples", err)
	}
	for _, path := range files {
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		d := xml.NewDecoder(f)
		for {
			tok, err := d.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			if el, ok := tok.(xml.StartElement); ok && el.Name.Local == "text" {
				var label string
				if err := d.DecodeElement(&label, &el); err != nil {
					t.Fatal(err)
				}
				for _, r := range label {
					if unicode.Is(unicode.Han, r) || r >= 0xff01 && r <= 0xff60 {
						if idx, err := font.GlyphIndex(nil, r); err != nil || idx == 0 {
							t.Errorf("%s: missing glyph %q in Noto Sans SC subset", path, r)
						}
					}
				}
			}
		}
		f.Close()
	}
}
