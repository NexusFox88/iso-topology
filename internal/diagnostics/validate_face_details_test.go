package diagnostics_test

import (
	"strings"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/diagnostics"
	"github.com/NexusFox88/iso-topology/internal/input"
)

func TestFaceDetailsReportUnsupportedAndInvalid(t *testing.T) {
	for _, tc := range []struct {
		shape, face    string
		rounded, split bool
		want           string
	}{
		{"rectangle", "top", false, false, ""},
		{"rectangle", "left", true, false, "surface details require"},
		{"rectangle", "left", true, true, ""},
		{"hexprism", "side5", false, false, ""},
		{"hexprism", "side6", false, false, "surface details require"},
		{"cylinder", "right", false, false, ""},
		{"person", "top", false, false, "surface details require"},
	} {
		effects := ""
		if tc.rounded {
			effects = "effects: {cornerRadius: 6}"
		}
		if tc.split {
			effects = "effects: {cornerRadius: 6, faceSplit: true}"
		}
		src := "nodes:\n  item:\n    shape: " + tc.shape + "\n    style:\n      " + effects + "\n      faces:\n        " + tc.face + ":\n          details:\n            - {kind: slots, x: 0.1, y: 0.1, w: 0.8, h: 0.8}\n"
		doc, err := input.ParseYAML([]byte(src))
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, i := range diagnostics.Validate(doc) {
			if strings.Contains(i.Message, "surface details require") {
				found = true
			}
		}
		if found != (tc.want != "") {
			t.Fatalf("%s/%s support report incorrect", tc.shape, tc.face)
		}
		doc.Nodes["item"].Style.Faces[tc.face].Details[0].Count = 33
		found = false
		for _, i := range diagnostics.Validate(doc) {
			if strings.Contains(i.Message, "count 0..32") && strings.HasSuffix(i.Path, ".details[0]") {
				found = true
			}
		}
		if !found {
			t.Fatal("invalid component lacks a precise diagnostic path")
		}
	}
}

func TestFaceDetailConstraintDiagnostics(t *testing.T) {
	for _, field := range []string{"radiusLimit: -2", "minSpacing: -1"} {
		src := "nodes:\n  item:\n    shape: rectangle\n    style:\n      faces:\n        right:\n          details:\n            - {kind: slots, w: 1, h: 1, " + field + "}\n"
		doc, err := input.ParseYAML([]byte(src))
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, issue := range diagnostics.Validate(doc) {
			if strings.HasSuffix(issue.Path, ".details[0]") && strings.Contains(issue.Message, "finite and non-negative") {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing constraint diagnostic for %s", field)
		}
	}
}
