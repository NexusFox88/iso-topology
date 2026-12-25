package review

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	iso "github.com/NexusFox88/iso-topology"
)

func savedProject(t *testing.T, asset string) []byte {
	t.Helper()
	data, err := os.ReadFile("../../../docs/assets/" + asset + ".isotopo.json")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func reviseSource(t *testing.T, data []byte, edits ...string) []byte {
	t.Helper()
	p, err := iso.ParseDesignProject(data)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(edits); i += 2 {
		if strings.Count(p.Source, edits[i]) != 1 {
			t.Fatalf("expected one occurrence of %q", edits[i])
		}
		p.Source = strings.Replace(p.Source, edits[i], edits[i+1], 1)
	}
	return encode(t, p)
}

type scenario struct {
	name          string
	before, after []byte
	nodes         Nodes
	connections   Connections
	rules         string
	status        string
}

func scenarios(t *testing.T) []scenario {
	t.Helper()
	store := savedProject(t, "solutions/store-current")
	primary := savedProject(t, "read-routing/primary")
	replica := savedProject(t, "read-routing/replica")
	sql := savedProject(t, "field-notes/langchain-sql-agent")
	team := savedProject(t, "field-notes/langchain-multi-agent")
	move := Edge{"new.port-right", "lane2.port-left"}
	unplug := Edge{"old.port-front", "lane2.port-back"}
	reports := Edge{"reports.port-right", "replica.port-front"}
	original := Edge{"reports.port-back", "primary.port-front"}
	const storeRules = `{"version":1,"connections":{"remove":[{"from":"old.port-front","to":"lane2.port-back"}],"add":[{"from":"new.port-right","to":"lane2.port-left"}]}}`
	const replicaRules = `{"version":1,"connections":{"remove":[{"from":"reports.port-back","to":"primary.port-front"}],"add":[{"from":"reports.port-right","to":"replica.port-front"}]}}`
	return []scenario{
		{"store", store, savedProject(t, "solutions/store-pilot"), Nodes{}, Connections{Added: []Edge{move}, Removed: []Edge{unplug}, Preserved: 4}, storeRules, "pass"},
		{"wrong till", store, reviseSource(t, store, "old.port-right", "new.port-right"), Nodes{}, Connections{Added: []Edge{{"new.port-right", "lane1.port-left"}}, Removed: []Edge{{"old.port-right", "lane1.port-left"}}, Preserved: 4}, storeRules, "violation"},
		{"read replica", primary, replica, Nodes{}, Connections{Added: []Edge{reports}, Removed: []Edge{original}, Preserved: 2}, replicaRules, "pass"},
		{"order write", primary, reviseSource(t, replica, "orders.port-right, to: primary.port-left", "orders.port-back, to: replica.port-back"), Nodes{}, Connections{Added: []Edge{{"orders.port-back", "replica.port-back"}, reports}, Removed: []Edge{{"orders.port-right", "primary.port-left"}, original}, Preserved: 1}, replicaRules, "violation"},
		{"queue", queue(t, "before"), queue(t, "after"), Nodes{Added: []string{"queue"}}, Connections{Added: []Edge{{"api.port-front", "queue.port-back"}, {"queue.port-right", "worker.port-left"}}, Removed: []Edge{{"api.port-front", "worker.port-left"}}, Preserved: 4}, `{"version":1,"nodes":{"add":["queue"]},"connections":{"remove":[{"from":"api.port-front","to":"worker.port-left"}],"add":[{"from":"api.port-front","to":"queue.port-back"},{"from":"queue.port-right","to":"worker.port-left"}]}}`, "pass"},
		{"SQL", sql, reviseSource(t, sql, "label: Check", "label: Compile"), Nodes{Changed: []NodeChange{{"check", []string{"label"}}}}, Connections{Preserved: 6}, `{"version":1,"nodes":{"labels":{"check":"Compile"}}}`, "pass"},
		{"assistants", team, reviseSource(t, team, "label: Orders", "label: Delivery", "label: Returns", "label: Policy FAQ"), Nodes{Changed: []NodeChange{{"orders", []string{"label"}}, {"returns", []string{"label"}}}}, Connections{Preserved: 5}, `{"version":1,"nodes":{"labels":{"orders":"Delivery","returns":"Policy FAQ"}}}`, "pass"},
	}
}

func TestReviewScenarios(t *testing.T) {
	for _, tc := range scenarios(t) {
		t.Run(tc.name, func(t *testing.T) {
			before, after := bytes.Clone(tc.before), bytes.Clone(tc.after)
			r := compare(t, before, after)
			if !reflect.DeepEqual(r.Nodes, tc.nodes) || !reflect.DeepEqual(r.Connections, tc.connections) || len(r.ProjectFields) > 0 {
				t.Fatalf("nodes=%+v connections=%+v fields=%v", r.Nodes, r.Connections, r.ProjectFields)
			}
			if len(r.Routes.Unverified) > 0 || r.Routes.Unchanged+len(r.Routes.Changed) != tc.connections.Preserved {
				t.Fatal(r.Routes)
			}
			if tc.name == "wrong till" {
				if len(r.Routes.Changed) != 1 || r.Routes.Changed[0].Edge != (Edge{"old.port-front", "lane2.port-back"}) {
					t.Fatal(r.Routes)
				}
			} else if len(r.Routes.Changed) != 0 {
				t.Fatal(r.Routes)
			}
			a, err := json.Marshal(r)
			if err != nil {
				t.Fatal(err)
			}
			b, err := json.Marshal(compare(t, before, after))
			if err != nil || !bytes.Equal(a, b) || !bytes.Equal(before, tc.before) || !bytes.Equal(after, tc.after) {
				t.Fatal("report changed or input was modified", err)
			}
		})
	}
}
