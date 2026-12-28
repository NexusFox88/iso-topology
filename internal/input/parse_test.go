package input_test

import (
	"reflect"
	"testing"

	"github.com/NexusFox88/iso-topology/internal/input"
)

func TestParseKnownYAML(t *testing.T) {
	src := "nodes:\n  scene: { shape: rectangle, geom: { w: 80, d: 60 } }\n"
	want, err := input.ParseYAML([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if got := input.ParseKnownYAML([]byte(src)); !reflect.DeepEqual(got, want) {
		t.Fatal("known fields must resolve like ParseYAML")
	}
	for _, s := range []string{src + "unknown: 1\n", "nodes: {scene: {shape:rectangle}}", "nodes: [", "nodes:\n  scene: {shape: rectangle, extra: 1}"} {
		if input.ParseKnownYAML([]byte(s)) != nil {
			t.Errorf("must fall back to diagnostics for %q", s)
		}
	}
}
