package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStudioStarterPreservesExistingSource(t *testing.T) {
	t.Chdir(t.TempDir())
	file, err := prepareStudio(nil)
	if err != nil {
		t.Fatal(err)
	}
	if file != "architecture.yaml" {
		t.Fatal(file)
	}
	data, err := os.ReadFile(file)
	if err != nil || string(data) != starterSource {
		t.Fatal(err)
	}
	original := "# user comments\nnodes: {}\n"
	if err := os.WriteFile(file, []byte(original), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := prepareStudio(nil); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(file)
	if string(data) != original {
		t.Fatal("overwrote user source")
	}
	explicit := filepath.Join(t.TempDir(), "missing.yaml")
	got, err := prepareStudio([]string{explicit})
	if err != nil || got != explicit {
		t.Fatal(got, err)
	}
	if _, err := os.Stat(explicit); !os.IsNotExist(err) {
		t.Fatal("explicit path must not create a sample")
	}
	if _, err := prepareStudio([]string{"a", "b"}); err == nil {
		t.Fatal("accepted extra arguments")
	}
}

func TestStudioBlankExclusive(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, args := range [][]string{{"x.yaml", "y.yml"}, {"demo.d2"}, {"example.isotopo.json"}} {
		if _, err := prepareBlankStudio(args); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
	for _, name := range []string{"cloud.yaml", "my.yml"} {
		var args []string
		if name != "cloud.yaml" {
			args = []string{name}
		}
		file, err := prepareBlankStudio(args)
		if err != nil || file != name {
			t.Fatalf("%s %v", file, err)
		}
		data, err := os.ReadFile(name)
		if err != nil || string(data) != blankSource {
			t.Fatal(err)
		}
		if _, err := studioHandler(name); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte("reserved"), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := prepareBlankStudio(args); !os.IsExist(err) {
			t.Fatalf("must reject existing %s: %v", name, err)
		}
		if b, err := os.ReadFile(name); err != nil || string(b) != "reserved" {
			t.Fatal("overwrote existing source")
		}
	}
}
