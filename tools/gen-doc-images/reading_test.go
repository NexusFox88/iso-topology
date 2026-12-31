package main

import (
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"testing"
	"unicode"

	"golang.org/x/image/font/sfnt"
)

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
