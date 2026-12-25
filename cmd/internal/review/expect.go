package review

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	model "github.com/NexusFox88/iso-topology/internal/model"
)

// Expectations describe an exact delta against a trusted baseline. Missing
// sections mean no edits. Preserve flags default to true, even if omitted.
type expectations struct {
	Version int `json:"version"`
	Nodes   struct {
		Add    []string          `json:"add"`
		Remove []string          `json:"remove"`
		Labels map[string]string `json:"labels"`
	} `json:"nodes"`
	Connections struct {
		Add    []Edge `json:"add"`
		Remove []Edge `json:"remove"`
	} `json:"connections"`
	Preserve struct {
		Positions bool `json:"positions"`
		Routes    bool `json:"routes"`
	} `json:"preserve"`
}

func parseExpect(data []byte) (expectations, error) {
	var e expectations
	e.Preserve.Positions, e.Preserve.Routes = true, true
	// The standard JSON decoder accepts duplicate keys and null booleans.
	// Reject both before applying any CI policy.
	d := json.NewDecoder(bytes.NewReader(data))
	if err := checkValue(d, 0, false); err != nil {
		return e, err
	}
	if _, err := d.Token(); err != io.EOF {
		return e, fmt.Errorf("expected one JSON object")
	}
	d = json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&e); err != nil {
		return e, err
	}
	if e.Version != 1 {
		return e, fmt.Errorf("expected version 1")
	}
	return e, nil
}

func checkValue(d *json.Decoder, depth int, labels bool) error {
	if depth > 6 {
		return fmt.Errorf("unexpected nesting")
	}
	t, err := d.Token()
	if err != nil {
		return err
	}
	if t == nil {
		return fmt.Errorf("null is not a rule value")
	}
	if t != json.Delim('{') && t != json.Delim('[') {
		return nil
	}
	keys := map[string]bool{}
	for d.More() {
		var childLabels bool
		if t == json.Delim('{') {
			k, err := d.Token()
			if err != nil {
				return err
			}
			name, ok := k.(string)
			if !ok || keys[name] {
				return fmt.Errorf("invalid or duplicate key %q", name)
			}
			if !labels && strings.ToLower(name) != name {
				return fmt.Errorf("unknown policy key %q", name)
			}
			childLabels = name == "labels" && !labels
			keys[name] = true
		}
		if err := checkValue(d, depth+1, childLabels); err != nil {
			return err
		}
	}
	_, err = d.Token()
	return err
}

func (e expectations) validate(a snapshot) error {
	added, removed := map[string]bool{}, map[string]bool{}
	for _, id := range e.Nodes.Add {
		if strings.TrimSpace(id) == "" || a.parts[id] != nil || added[id] {
			return fmt.Errorf("invalid or duplicate node addition %q", id)
		}
		added[id] = true
	}
	for _, id := range e.Nodes.Remove {
		if a.parts[id] == nil || removed[id] {
			return fmt.Errorf("invalid or duplicate node removal %q", id)
		}
		removed[id] = true
	}
	for _, id := range slices.Sorted(maps.Keys(e.Nodes.Labels)) {
		if a.parts[id] == nil || removed[id] {
			return fmt.Errorf("label requires an existing retained node %q", id)
		}
		if e.Nodes.Labels[id] == a.parts[id].Label {
			return fmt.Errorf("label for %q already has the requested value", id)
		}
	}
	removedEdges := map[Edge]int{}
	for _, edge := range e.Connections.Remove {
		removedEdges[edge]++
		if removedEdges[edge] > len(a.edges[edge]) {
			return fmt.Errorf("cannot remove absent connection %s", edgeName(edge))
		}
	}
	for _, edge := range e.Connections.Add {
		if removedEdges[edge] != 0 {
			return fmt.Errorf("conflicting changes for %s", edgeName(edge))
		}
		for _, ref := range []string{edge.From, edge.To} {
			id, _, _ := model.SplitConnectorRef(ref)
			if a.parts[id] == nil && !added[id] {
				id = model.EdgeEndpointBase(ref)
			}
			if id == "" || removed[id] || (a.parts[id] == nil && !added[id]) {
				return fmt.Errorf("invalid endpoint %q", ref)
			}
		}
	}
	return nil
}
