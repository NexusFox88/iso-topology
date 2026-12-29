package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

func TestCopy(t *testing.T) {
	for _, tc := range []struct {
		name         string
		count, edges int
	}{
		{"basic", 2, 1}, {"labels", 2, 1}, {"direction", 2, 1}, {"groups", 4, 1}, {"parallel", 2, 2}, {"chinese", 2, 1},
		{"style", 0, 0}, {"icon", 0, 0}, {"unknown", 0, 0}, {"dangling", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("testdata", tc.name+".d2"))
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			input, output := filepath.Join(dir, "source.d2"), filepath.Join(dir, "copy.isotopo.json")
			if err = os.WriteFile(input, data, 0600); err != nil {
				t.Fatal(err)
			}
			err = run(input, output)
			original, readErr := os.ReadFile(input)
			if readErr != nil || !bytes.Equal(data, original) {
				t.Fatal("input changed")
			}
			if tc.count == 0 {
				if err == nil {
					t.Fatal("accepted unsupported file")
				}
				if _, err = os.Stat(output); !os.IsNotExist(err) {
					t.Fatal("left a misleading copy")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			saved, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			project, err := iso.ParseDesignProject(saved)
			if err != nil {
				t.Fatal(err)
			}
			doc, err := iso.ParseYAML([]byte(project.Source))
			if err != nil {
				t.Fatal(err)
			}
			want, err := readInventory(string(data))
			if err != nil {
				t.Fatal(err)
			}
			if len(want.names) != tc.count || len(want.links) != tc.edges || len(project.State.Positions) != tc.count {
				t.Fatal("wrong inventory")
			}
			if err = want.verify(doc); err != nil {
				t.Fatal(err)
			}
			if tc.name == "basic" {
				if err = run(input, input); err == nil {
					t.Fatal("overwrote source")
				}
				if b, err := os.ReadFile(input); err != nil || !bytes.Equal(data, b) {
					t.Fatal("input changed")
				}
			}
		})
	}
}
