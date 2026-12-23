package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// External assets are intentionally absent in CI. Run on the output of
// tools/gallery/official.py with the reviewed vendor releases installed.
func TestOfficialFieldNotes(t *testing.T) {
	dir := os.Getenv("ISOTOPO_OFFICIAL_REVIEW")
	if dir == "" {
		t.Skip("set ISOTOPO_OFFICIAL_REVIEW to the absolute local example directory")
	}
	if !filepath.IsAbs(dir) {
		t.Fatal("expected absolute review path")
	}
	t.Chdir("../..")
	args := fontArgs(t.TempDir())
	count := 0
	for _, e := range loadInventory().Examples {
		if !strings.HasPrefix(e.Source, "docs/assets/field-notes/") {
			continue
		}
		count++
		e.Source = filepath.Join(dir, filepath.Base(e.Source))
		// Preserve the exact image bytes, including PNG sources.
		e.Portable = false
		e.PNG = nil // The tracked PNG baseline uses generic glyphs.
		t.Run(filepath.Base(e.Source), func(t *testing.T) {
			svg, routes, err := renderExample(e)
			if err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(dir, "review")
			if err := reviewExample(e, svg, routes, target, args); err != nil {
				t.Fatal(err)
			}
			if err := reviewPlanExample(e, target, args); err != nil {
				t.Fatal(err)
			}
		})
	}
	if count != 8 {
		t.Fatalf("expected eight field notes, got %d", count)
	}
}
