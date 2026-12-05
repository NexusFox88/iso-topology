package yamledit

import (
	"encoding/json"
	yaml "gopkg.in/yaml.v3"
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

func TestAppearanceRefreshesMetadataWithoutReplacingGeometry(t *testing.T) {
	for name, src := range map[string]string{
		"block": `# architecture note
assets:
  "sha256:abc":
    format: glb # keep geometry
    data: original
    name: old
    recipe:
      code: |
        old code

        second line
      brief: old brief
  # keep sibling
  other: {data: untouched}
nodes:
  api: {shape: rectangle} # keep node
`,
		"flow": `# architecture note
assets:
  "sha256:abc": {format: glb, data: original, name: old, recipe: {code: old, brief: old}}
  # keep sibling
  other: {data: untouched}
nodes:
  api: {shape: rectangle} # keep node
`,
		"flow library": `assets: {"sha256:abc": {format: glb, data: original, name: old}, other: {data: untouched}}
nodes:
  api: {shape: rectangle}
`,
		"upgrade": `assets:
  "sha256:abc": {format: glb, data: original}
nodes:
  api: {shape: rectangle}
`,
		"json": `{"assets":{"sha256:abc":{"format":"glb","data":"original","name":"old"},"other":{"data":"untouched"}},"nodes":{"api":{"shape":"rectangle"}},"metadata":{"number":1234567890123456789}}`,
	} {
		t.Run(name, func(t *testing.T) {
			raw := `{"format":"glb","data":"replacement must not be used","name":"New bridge","recipe":{"code":"new\ncode","brief":"Updated brief"}}`
			got, err := SetAppearance(src, "api", "sha256:abc", raw)
			if err != nil {
				t.Fatal(err)
			}
			var doc map[string]any
			if err := yaml.Unmarshal([]byte(got), &doc); err != nil {
				t.Fatal(err, got)
			}
			asset := doc["assets"].(map[string]any)["sha256:abc"].(map[string]any)
			if asset["data"] != "original" || asset["name"] != "New bridge" || asset["recipe"].(map[string]any)["brief"] != "Updated brief" {
				t.Fatalf("lost authoring data or mutated geometry: %v", asset)
			}
			for _, comment := range []string{"# architecture note", "# keep geometry", "# keep sibling", "# keep node"} {
				if strings.Contains(src, comment) && !strings.Contains(got, comment) {
					t.Fatalf("lost comment %q", comment)
				}
			}
			// Importing the same geometry without authoring metadata must keep edits.
			again, err := SetAppearance(got, "api", "sha256:abc", `{"format":"glb"}`)
			if err != nil {
				t.Fatal(err)
			}
			if err := yaml.Unmarshal([]byte(again), &doc); err != nil {
				t.Fatal(err)
			}
			asset = doc["assets"].(map[string]any)["sha256:abc"].(map[string]any)
			if asset["recipe"].(map[string]any)["brief"] != "Updated brief" {
				t.Fatal("legacy import removed recipe")
			}
			if name == "json" && (!json.Valid([]byte(again)) || !strings.Contains(again, "1234567890123456789")) {
				t.Fatal("JSON values changed")
			}
		})
	}
}

func TestAppearanceMetadataAnchorFailureIsAtomic(t *testing.T) {
	for _, resource := range []string{
		`&model {data: original, name: old}`,
		`{data: original, recipe: &recipe {code: old}}`,
	} {
		src := "assets:\n  \"sha256:abc\": " + resource + "\nnodes:\n  api: {shape: rectangle}\n"
		got, err := SetAppearance(src, "api", "sha256:abc", `{"name":"New name"}`)
		if err == nil || got != src {
			t.Fatalf("partial mutation on metadata rejection: %v", err)
		}
	}
}
