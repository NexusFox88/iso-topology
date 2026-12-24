package review

import (
	"bytes"
	"os"
	"reflect"
	"testing"
)

// Both proposals move one connection and leave four in place. Only the
// endpoints tell us which register moved.
func TestStoreSwitchHandoff(t *testing.T) {
	readProject := func(name string) []byte {
		t.Helper()
		data, err := os.ReadFile("../../../docs/assets/solutions/store-" + name + ".isotopo.json")
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	base := readProject("current")
	pilot := readProject("pilot")
	wrong := bytes.Replace(base, []byte("old.port-right"), []byte("new.port-right"), 1)
	for _, tc := range []struct {
		name           string
		project        []byte
		removed, added Edge
	}{
		{"approved", pilot, Edge{"old.port-front", "lane2.port-back"}, Edge{"new.port-right", "lane2.port-left"}},
		{"wrong till", wrong, Edge{"old.port-right", "lane1.port-left"}, Edge{"new.port-right", "lane1.port-left"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := Compare(t.Context(), base, tc.project)
			if err != nil {
				t.Fatal(err)
			}
			want := Connections{Preserved: 4, Removed: []Edge{tc.removed}, Added: []Edge{tc.added}}
			if !reflect.DeepEqual(r.Connections, want) || !reflect.DeepEqual(r.Nodes, Nodes{}) || len(r.ProjectFields) != 0 {
				t.Fatalf("unexpected handoff: %+v", r)
			}
			if tc.name == "approved" && !reflect.DeepEqual(r.Routes, Routes{Unchanged: 4}) {
				t.Fatalf("expected stable routes: %+v", r.Routes)
			}
		})
	}
}
