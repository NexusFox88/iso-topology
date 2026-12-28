package main

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/NexusFox88/iso-topology/network"
)

func networkTool() map[string]any {
	str := func(d string) map[string]any {
		return map[string]any{"type": "string", "minLength": 1, "description": d}
	}
	return map[string]any{
		"name": "iso_network", "annotations": map[string]any{"readOnlyHint": true},
		"description": "Inspect inline physical rack inventory YAML (version 1 with root, racks, devices and cables). Trace declared paths after a failure and optionally propose a single port move or check candidate YAML against a trusted move. Does not write files or inspect live network state.",
		"inputSchema": map[string]any{"type": "object", "additionalProperties": false, "required": []string{"inventory"},
			"properties": map[string]any{
				"trace":     str("Cable ID to trace through patch panels"),
				"inventory": str("Original inventory YAML text"),
				"failure":   str("One of device:id, cable:id, domain:id, rack:id"),
				"candidate": str("Optional proposed inventory for strict verification. Requires move."),
				"move": map[string]any{"type": "object", "additionalProperties": false, "required": []string{"cable", "from", "to"}, "properties": map[string]any{
					"cable": str("Trusted cable ID"), "from": str("Existing device:port"), "to": str("Approved device:port"),
				}},
			}},
	}
}

func callNetwork(args json.RawMessage) (string, bool) {
	var a struct {
		Trace     string          `json:"trace"`
		Inventory string          `json:"inventory"`
		Failure   string          `json:"failure"`
		Move      *network.Move   `json:"move"`
		Candidate json.RawMessage `json:"candidate"`
	}
	dec := json.NewDecoder(bytes.NewReader(args))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&a); err != nil {
		return err.Error(), true
	}
	src := []byte(a.Inventory)
	inv, err := network.Parse(src)
	if err != nil {
		return err.Error(), true
	}
	out := map[string]any{"root": inv.Root, "devices": len(inv.Devices), "cables": len(inv.Cables), "status": "valid"}
	if a.Failure != "" {
		report, err := inv.Analyze(a.Failure)
		if err != nil {
			return err.Error(), true
		}
		out["before"] = report
	}
	if a.Candidate != nil && a.Move == nil {
		return "candidate requires a trusted move", true
	}
	if a.Move != nil {
		var data []byte
		if a.Candidate == nil {
			data, err = network.Propose(src, *a.Move)
			if err != nil {
				return err.Error(), true
			}
			out["proposal"] = string(data)
			out["status"] = "proposed"
		} else {
			var text string
			if err = json.Unmarshal(a.Candidate, &text); err != nil || text == "" {
				return "candidate must be nonempty inventory text", true
			}
			data = []byte(text)
			out["status"] = "pass"
		}
		next, err := network.Parse(data)
		if err != nil {
			return err.Error(), true
		}
		if err = inv.Verify(next, *a.Move); err != nil {
			return fmt.Sprintf("violation: %v", err), true
		}
		if a.Failure != "" {
			report, err := next.Analyze(a.Failure)
			if err != nil {
				return err.Error(), true
			}
			out["after"] = report
		}
		inv = next
	}
	if a.Trace != "" {
		hops, err := inv.Trace(a.Trace)
		if err != nil {
			return err.Error(), true
		}
		out["trace"] = hops
	}
	csv, err := inv.Schedule()
	if err != nil {
		return err.Error(), true
	}
	out["schedule"] = string(csv)
	data, err := json.Marshal(out)
	if err != nil {
		return err.Error(), true
	}
	return string(data), false
}
