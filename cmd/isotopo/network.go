package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/NexusFox88/iso-topology/network"
)

const networkUsage = `isotopo network schedule <inventory.yaml>
  isotopo network impact <inventory.yaml> <device:id|cable:id|domain:id|rack:id>
  isotopo network move <inventory.yaml> <cable> <from> <to>
  isotopo network verify <base.yaml> <proposed.yaml> <cable> <from> <to>`

func readInventory(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, network.MaxBytes+1))
}

func networkCommand(args []string, w io.Writer) error {
	if len(args) < 2 {
		return fmt.Errorf("usage: %s", networkUsage)
	}
	src, err := readInventory(args[1])
	if err != nil {
		return err
	}
	inv, err := network.Parse(src)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	switch {
	case args[0] == "schedule" && len(args) == 2:
		data, err := inv.Schedule()
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	case args[0] == "impact" && len(args) == 3:
		report, err := inv.Analyze(args[2])
		if err != nil {
			return err
		}
		return enc.Encode(report)
	case args[0] == "move" && len(args) == 5:
		out, err := network.Propose(src, network.Move{Cable: args[2], From: args[3], To: args[4]})
		if err != nil {
			return err
		}
		_, err = w.Write(out)
		return err
	case args[0] == "verify" && len(args) == 6:
		data, err := readInventory(args[2])
		if err != nil {
			return err
		}
		after, err := network.Parse(data)
		if err != nil {
			return err
		}
		move := network.Move{Cable: args[3], From: args[4], To: args[5]}
		if err = inv.Verify(after, move); err != nil {
			return err
		}
		return enc.Encode(map[string]any{"status": "pass", "move": move, "preserved_cables": len(inv.Cables) - 1, "preserved_devices": len(inv.Devices)})
	default:
		return fmt.Errorf("usage: %s", networkUsage)
	}
}
