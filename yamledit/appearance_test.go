package yamledit

import (
	"strings"
	"testing"
)

func TestAppearanceDoesNotMutateSharedYAML(t *testing.T) {
	for _, src := range []string{
		"nodes:\n  a: &node {shape: rectangle}\n  b: *node\n",
		"nodes:\n  a:\n    shape: rectangle\n    appearance: &look {asset: old}\n  b:\n    shape: rectangle\n    appearance: *look\n",
		"nodes:\n  a: &node {shape: rectangle}\n  b:\n    <<: *node\n",
	} {
		for _, asset := range []string{"new", ""} {
			got, err := SetAppearance(src, "b", asset, `{"format":"glb"}`)
			if err == nil || got != src {
				t.Fatalf("shared YAML was modified: %v %s", err, got)
			}
		}
	}
	src := "nodes:\n  a:\n    shape: rectangle\n    appearance: &look {asset: old}\n  b:\n    shape: rectangle\n    appearance: *look\n"
	if _, err := SetAppearance(src, "a", "new", `{}`); err == nil || !strings.Contains(err.Error(), "anchor") {
		t.Fatal("modified shared definition")
	}
}
