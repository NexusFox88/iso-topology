package main

import (
	"reflect"
	"testing"
)

func TestCloudPaletteKeepsTheSameDrawing(t *testing.T) {
	t.Chdir("../..")
	samples := 0
	for _, view := range loadInventory().Examples {
		if !view.dark {
			continue
		}
		samples++
		t.Run(view.SVG, func(t *testing.T) {
			light := view
			light.dark = false
			daytime, original, err := renderExample(light)
			if err != nil {
				t.Fatal(err)
			}
			night, routes, err := renderExample(view)
			if err != nil {
				t.Fatal(err)
			}
			if daytime == night || len(routes) != len(original) {
				t.Fatal("expected a new palette with the same routes")
			}
			for i, r := range routes {
				a, b := original[i].Drawing, r.Drawing
				if !reflect.DeepEqual(a.Points, b.Points) || !reflect.DeepEqual(a.Arrow, b.Arrow) {
					t.Errorf("connector %d moved between themes", i)
				}
			}
		})
	}
	if samples != 3 {
		t.Fatalf("expected three cloud examples, got %d", samples)
	}
}
