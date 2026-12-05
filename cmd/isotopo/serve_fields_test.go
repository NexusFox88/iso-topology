package main

import (
	"encoding/json"
	"reflect"
	"sync"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
	"github.com/NexusFox88/iso-topology/internal/nodecraft"
)

func TestStudioFieldSnapshotRequiresExactDisplayedRevision(t *testing.T) {
	source := []byte("# retain note\nnodes:\n  scene:\n    shape: composite\n    parts:\n      - {id: api, shape: rectangle, label: API}\n      - {id: db, shape: cylinder, label: Database}\n    connectors: [{from: api, to: db}]\n")
	asset, err := nodecraft.Builtin("gateway")
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(asset)
	source, err = iso.ApplyOpText("yaml", source, iso.EditOp{Kind: "set-appearance", ID: "api", Fields: map[string]string{"asset": string(raw)}})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := iso.ParseYAML(source)
	if err != nil {
		t.Fatal(err)
	}
	design, err := iso.DesignScene(doc, iso.DesignOptions{Purpose: "deployment"})
	if err != nil {
		t.Fatal(err)
	}
	options := iso.DesignOptions{Previous: &design.State}
	var snapshot studioFieldSnapshot
	if _, _, hit := snapshot.fields("yaml", source, options, "node", "api", 0); hit {
		t.Fatal("empty snapshot matched")
	}
	snapshot.remember("yaml", source, design)
	if _, hit := snapshot.design("yaml", source, options); !hit {
		t.Fatal("matching edit missed displayed design")
	}
	for _, kind := range []string{"node", "edge", "canvas"} {
		want, err := design.Fields("yaml", source, kind, "api", 0)
		got, e, hit := snapshot.fields("yaml", source, options, kind, "api", 0)
		if err != nil || e != nil || !hit || !reflect.DeepEqual(want, got) {
			t.Fatalf("%s fields differ: %v %v", kind, err, e)
		}
	}
	// Explicitly repeated reading settings describe the same displayed drawing.
	explicit := options
	explicit.Purpose = "deployment"
	explicit.Width = 1600
	if _, err, hit := snapshot.fields("yaml", source, explicit, "node", "api", 0); err != nil || !hit {
		t.Fatal("equivalent options missed", err)
	}
	altered := design.State
	altered.Positions = map[string]iso.LayoutPosition{}
	for id, p := range design.State.Positions {
		altered.Positions[id] = p
	}
	p := altered.Positions["api"]
	p.X += 10
	altered.Positions["api"] = p
	for _, tc := range []struct {
		format  string
		source  []byte
		options iso.DesignOptions
	}{
		{"json", source, options},
		{"yaml", append(append([]byte{}, source...), []byte("# different revision\n")...), options},
		{"yaml", source, iso.DesignOptions{Previous: &altered}},
		{"yaml", source, iso.DesignOptions{Previous: &design.State, Reflow: true}},
		{"yaml", source, iso.DesignOptions{Previous: &design.State, Width: 960}},
		{"yaml", source, iso.DesignOptions{Previous: &design.State, Purpose: "overview"}},
		{"yaml", source, iso.DesignOptions{}},
	} {
		if _, hit := snapshot.design(tc.format, tc.source, tc.options); hit {
			t.Fatal("edit reused another source/state revision")
		}
		if _, _, hit := snapshot.fields(tc.format, tc.source, tc.options, "node", "api", 0); hit {
			t.Fatal("used another source/state revision")
		}
	}
	// Switching tabs/requests never mutates the accepted drawing's state.
	before, _ := json.Marshal(design.State)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			snapshot.remember("yaml", source, design)
			_, _, _ = snapshot.fields("yaml", source, options, "node", "api", 0)
		}()
	}
	wg.Wait()
	after, _ := json.Marshal(design.State)
	if string(before) != string(after) {
		t.Fatal("field reads mutated layout state")
	}
	// Retention is bounded: remembering a different revision evicts the old one.
	other := append(append([]byte{}, source...), []byte("# revision two\n")...)
	snapshot.remember("yaml", other, design)
	if _, _, hit := snapshot.fields("yaml", source, options, "node", "api", 0); hit {
		t.Fatal("old revision remained after eviction")
	}
	if _, err, hit := snapshot.fields("yaml", other, options, "node", "missing", 0); err == nil || !hit {
		t.Fatal("cached missing target was not rejected")
	}
}
