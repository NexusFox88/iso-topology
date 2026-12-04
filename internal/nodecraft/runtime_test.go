package nodecraft

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/NexusFox88/iso-topology/meshasset"
)

func TestNodeCraftCatalogOffline(t *testing.T) {
	t.Setenv("ISOTOPO_NODE_RUNTIME", "/not-installed")
	seen := map[string]bool{}
	for _, p := range Presets() {
		a, e := Builtin(p.ID)
		if e != nil {
			t.Fatal(e)
		}
		m, e := a.Decode(meshasset.Limits{})
		if e != nil {
			t.Fatalf("%s: %v", p.ID, e)
		}
		if _, e := meshasset.NewVolume(m); e != nil {
			t.Fatalf("preset has no trustworthy closed volume: %s: %v", p.ID, e)
		}
		if seen[a.ID()] || len(m.Triangles) < 12 {
			t.Fatalf("preset is not a distinct real model: %s", p.ID)
		}
		seen[a.ID()] = true
		if _, e = PresetRecipe(p.ID); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := Builtin("../../secret"); e == nil {
		t.Fatal("accepted unknown preset")
	}
	if e := VerifyRuntime([]byte("unverified")); e == nil {
		t.Fatal("accepted unverified runtime")
	}
}

func runtimeFixture(t *testing.T) []byte {
	t.Helper()
	path := os.Getenv("ISOTOPO_NODE_RUNTIME")
	if path == "" {
		t.Skip("real runtime gate: set ISOTOPO_NODE_RUNTIME to the verified bundled program")
	}
	b, e := readRuntime(path)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestNodeCraftActualRuntime(t *testing.T) {
	program := runtimeFixture(t)
	recipe, e := PresetRecipe("gateway")
	if e != nil {
		t.Fatal(e)
	}
	a, e := Build(context.Background(), program, Request{Name: "Gateway", Recipe: recipe, Brief: "A low gateway with three network ports"})
	if e != nil {
		t.Fatal(e)
	}
	if a.Recipe == nil || a.Recipe.Code != recipe || a.Recipe.RuntimeSHA256 != RuntimeSHA256 || a.Recipe.Brief != "A low gateway with three network ports" {
		t.Fatal("generated model lost its editable recipe")
	}
	expected, _ := Builtin("gateway")
	if a.SHA256 != expected.SHA256 {
		t.Fatal("native output diverged from offline asset")
	}
	for _, bad := range []string{"not_a_model()", strings.Repeat("x", MaxRecipeBytes+1), "", "item = import(\"/etc/passwd\")"} {
		if _, e := Build(context.Background(), program, Request{Recipe: bad}); e == nil {
			t.Fatalf("accepted invalid recipe %q", bad[:min(len(bad), 40)])
		}
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = Build(cancelled, program, Request{Recipe: recipe}); !errors.Is(e, context.Canceled) {
		t.Fatalf("lost cancellation: %v", e)
	}
	a, e = Build(context.Background(), program, Request{Name: "After failure", Recipe: recipe})
	if e != nil || a.SHA256 != expected.SHA256 {
		t.Fatalf("failed request contaminated later build: %v", e)
	}
}

func TestNodeCraftLoopIsInterrupted(t *testing.T) {
	// A minimal no-import guest whose session_new loops forever. The same host
	// cancellation policy used by the real program must stop execution.
	wasm := []byte{0, 97, 115, 109, 1, 0, 0, 0, 1, 5, 1, 96, 0, 1, 127, 3, 2, 1, 0}
	name := []byte("forma_session_new")
	export := append([]byte{1, byte(len(name))}, name...)
	export = append(export, 0, 0)
	wasm = append(wasm, 7, byte(len(export)))
	wasm = append(wasm, export...)
	code := []byte{1, 9, 0, 3, 64, 12, 0, 11, 65, 1, 11}
	wasm = append(wasm, 10, byte(len(code)))
	wasm = append(wasm, code...)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := run(ctx, wasm, "x")
	if err == nil || !strings.Contains(err.Error(), "context deadline exceeded") {
		t.Fatalf("guest did not stop on deadline: %v", err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("guest interruption took too long")
	}
}
