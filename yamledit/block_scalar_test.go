package yamledit

import (
	"gopkg.in/yaml.v3"
	"strings"
	"testing"
)

func TestEditBlockScalarRemovesItsContentAndKeepsNeighbors(t *testing.T) {
	for _, indicator := range []string{"|", "|-", "|+", ">-", "|2-"} {
		for _, value := range []string{"Renamed", "first\nsecond", ""} {
			t.Run(indicator+"/"+value, func(t *testing.T) {
				prefix := "parts:\n  - id: fact\n"
				suffix := "\n    # Keep the next field\n    shape: rectangle\n  - id: next\n    label: untouched\n"
				src := prefix + "    label: " + indicator + " # table note\n      fact_sales\n      date_key FK\n\n      quantity\n" + suffix
				out, ok := SetField(src, FindPartIDLine(src, "fact"), []string{"label"}, value)
				if !ok {
					t.Fatal("edit failed")
				}
				var doc struct {
					Parts []struct{ ID, Label, Shape string }
				}
				if err := yaml.Unmarshal([]byte(out), &doc); err != nil {
					t.Fatal(err, out)
				}
				if doc.Parts[0].Label != value || doc.Parts[1].Label != "untouched" {
					t.Fatal(doc)
				}
				if !strings.HasPrefix(out, prefix) || !strings.HasSuffix(out, suffix) || !strings.Contains(out, "# table note") {
					t.Fatal("changed neighboring source/comments", out)
				}
				if strings.Contains(out, "date_key FK") || strings.Contains(out, "quantity") {
					t.Fatal("stale block content", out)
				}
			})
		}
	}
}
func TestEditAnchorBlockScalar(t *testing.T) {
	src := "parts:\n  - label: |- # keep\n      old\n      text\n    id: x\n"
	out, ok := SetField(src, 1, []string{"label"}, "New")
	if !ok || out != "parts:\n  - label: New # keep\n    id: x\n" {
		t.Fatal(out, ok)
	}
}
