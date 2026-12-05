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
