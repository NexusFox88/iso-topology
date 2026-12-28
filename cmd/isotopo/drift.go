package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/NexusFox88/iso-topology/cmd/internal/evidence"
)

const driftUsage = "isotopo drift <diagram> <bindings.yaml> [--kubernetes manifest.yaml] [--terraform show.json]"

func driftCommand(args []string, w io.Writer) (int, error) {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(w, driftUsage)
		return 0, nil
	}
	if len(args) < 4 || len(args)%2 != 0 {
		return 2, fmt.Errorf("usage: %s", driftUsage)
	}
	source, err := os.ReadFile(args[0])
	if err != nil {
		return 2, err
	}
	rules, err := os.ReadFile(args[1])
	if err != nil {
		return 2, err
	}
	var inventory evidence.Inventory
	for i := 2; i < len(args); i += 2 {
		var read func([]byte) error
		switch args[i] {
		case "--kubernetes":
			read = inventory.Kubernetes
		case "--terraform":
			read = inventory.Terraform
		default:
			return 2, fmt.Errorf("usage: %s", driftUsage)
		}
		data, err := os.ReadFile(args[i+1])
		if err != nil {
			return 2, err
		}
		if err = read(data); err != nil {
			return 2, fmt.Errorf("%s: %w", args[i+1], err)
		}
	}
	report, err := inventory.Check(rules, source)
	if err != nil {
		return 2, err
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err = enc.Encode(report); err != nil {
		return 2, err
	}
	if report.Status != "pass" {
		return 1, nil
	}
	return 0, nil
}
